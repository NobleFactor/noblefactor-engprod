// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain dispatches self-reexec pure-Go mock binaries (gh, mock-ssh, make, pwsh, git-close-branch, pipe-child)
// so native end-to-end Publish and Finish tests run identically on Windows, macOS, and Linux with zero Bash mocks.
func TestMain(m *testing.M) {

	if os.Getenv("GIT_DELIVER_PR_SELF_MOCK") == "1" {
		base := strings.ToLower(strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe"))
		switch base {
		case "gh":
			os.Exit(runNativeMockGH(os.Args[1:]))
		case "mock-ssh":
			os.Exit(runNativeMockSSH(os.Args[1:]))
		case "make", "pwsh":
			os.Exit(runNativeMockGate(base, os.Args[1:]))
		case "git-close-branch":
			os.Exit(runNativeMockCloseBranch(os.Args[1:]))
		case "pipe-parent":
			os.Exit(runNativePipeParent())
		case "pipe-child":
			time.Sleep(2 * time.Second)
			os.Exit(0)
		}
	}

	os.Exit(m.Run())
}

func runGitNative(t *testing.T, dir string, args ...string) string {

	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL="+os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test Owner",
		"GIT_AUTHOR_EMAIL=owner@example.com",
		"GIT_COMMITTER_NAME=Test Owner",
		"GIT_COMMITTER_EMAIL=owner@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func actualRepoPolicyPath(t *testing.T) string {

	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	p := filepath.Clean(filepath.Join(cwd, "..", "..", "..", ".github", "delivery-policy.json"))
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("expected actual repository policy at %s: %v", p, err)
	}
	return p
}

func installSelfMockBinary(t *testing.T, binDir, name string) string {

	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name += ".exe"
	}
	dst := filepath.Join(binDir, name)
	if err := os.Link(exe, dst); err == nil {
		return dst
	}

	srcFile, err := os.Open(exe)
	if err != nil {
		t.Fatalf("open test executable: %v", err)
	}
	defer func() { _ = srcFile.Close() }()

	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		t.Fatalf("create mock executable %s: %v", dst, err)
	}
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		_ = dstFile.Close()
		t.Fatalf("copy mock executable %s: %v", dst, err)
	}
	if err := dstFile.Close(); err != nil {
		t.Fatalf("close mock executable %s: %v", dst, err)
	}
	return dst
}

// --- Actual Shipped Policy Loading & Unknown-Field Rejection (Cross-Platform) ---

func TestCrossPlatform_ActualShippedPolicyBootstrapAndPostMerge(t *testing.T) {

	policyPath := actualRepoPolicyPath(t)
	raw, err := os.ReadFile(policyPath)
	if err != nil {
		t.Fatalf("read actual policy: %v", err)
	}

	wantChecks := []string{
		"quality-gate",
		"test-macos",
		"test-windows (windows-11-arm)",
		"test-windows (windows-2025)",
	}

	// Verify Unix platform gate selection against actual repo policy.
	unixPol, err := parseDeliveryPolicyBytesForOS(raw, "NobleFactor/noblefactor-engprod", "repo", "darwin")
	if err != nil {
		t.Fatalf("actual policy failed Unix parse: %v", err)
	}
	if unixPol.DefaultTarget != "develop" ||
		unixPol.ScheduleProject != "Schedule: engprod" ||
		unixPol.Workflow != ".github/workflows/ci.yaml" ||
		!reflect.DeepEqual(unixPol.RequiredChecks, wantChecks) ||
		!reflect.DeepEqual(unixPol.GateCommand, []string{"make", "check"}) {
		t.Fatalf("unexpected Unix policy parse: %+v", unixPol)
	}

	// Verify Windows platform gate selection against actual repo policy.
	winPol, err := parseDeliveryPolicyBytesForOS(raw, "NobleFactor/noblefactor-engprod", "repo", "windows")
	if err != nil {
		t.Fatalf("actual policy failed Windows parse: %v", err)
	}
	wantWinGate := []string{"pwsh", "-NoProfile", "-NonInteractive", "-File", "./bin/Test-Here.ps1"}
	if !reflect.DeepEqual(winPol.GateCommand, wantWinGate) || !reflect.DeepEqual(winPol.RequiredChecks, wantChecks) {
		t.Fatalf("unexpected Windows policy parse: %+v", winPol)
	}

	// Strict rejection of unknown top-level fields and unknown nested gate keys must still work!
	for name, badJSON := range map[string]string{
		"unknown top-level field": `{
			"schema_version": 1, "repository": "NobleFactor/noblefactor-engprod",
			"default_target": "develop", "schedule_project": "Schedule: engprod",
			"workflow": ".github/workflows/ci.yaml", "gate": ["make", "check"],
			"required_checks": ["quality-gate"], "unexpected_key": true
		}`,
		"legacy gate_command field": `{
			"schema_version": 1, "repository": "NobleFactor/noblefactor-engprod",
			"schedule_project": "Schedule: engprod", "workflow": ".github/workflows/ci.yaml",
			"gate_command": ["make", "check"], "required_checks": ["quality-gate"]
		}`,
		"unknown nested gate key": `{
			"schema_version": 1, "repository": "NobleFactor/noblefactor-engprod",
			"default_target": "develop", "schedule_project": "Schedule: engprod",
			"workflow": ".github/workflows/ci.yaml",
			"gate": {"unix": ["make", "check"], "windows": ["pwsh", "-File", "./bin/Test-Here.ps1"], "linux": ["make"]},
			"required_checks": ["quality-gate"]
		}`,
	} {
		if _, err := parseDeliveryPolicyBytesForOS([]byte(badJSON), "NobleFactor/noblefactor-engprod", name, "darwin"); err == nil ||
			!strings.Contains(err.Error(), "InvalidDeliveryPolicy") {
			t.Fatalf("%s: expected InvalidDeliveryPolicy refusal, got %v", name, err)
		}
	}

	// Exercise bootstrap (when origin/develop lacks .github/delivery-policy.json) and post-merge loading in a real Git repo.
	root := t.TempDir()
	repoDir := filepath.Join(root, "repo")
	if err := os.MkdirAll(repoDir, 0o750); err != nil {
		t.Fatalf("mkdir repo: %v", err)
	}
	runGitNative(t, repoDir, "init", "-b", "develop")
	runGitNative(t, repoDir, "config", "user.name", "Test Owner")
	runGitNative(t, repoDir, "config", "user.email", "owner@example.com")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("baseline\n"), 0o644); err != nil {
		t.Fatalf("write README: %v", err)
	}
	runGitNative(t, repoDir, "add", "README.md")
	runGitNative(t, repoDir, "commit", "-m", "chore: baseline")
	preTip := runGitNative(t, repoDir, "rev-parse", "HEAD")

	extBootstrap := filepath.Join(root, "external-delivery-policy.json")
	if err := os.WriteFile(extBootstrap, raw, 0o644); err != nil {
		t.Fatalf("write bootstrap copy: %v", err)
	}

	g := &GitClient{dir: repoDir}
	ctx := context.Background()
	forbidden := []string{repoDir, filepath.Join(repoDir, ".git")}

	bootPol, err := LoadApprovedPolicy(ctx, g, "NobleFactor/noblefactor-engprod", "develop", preTip, forbidden, extBootstrap)
	if err != nil {
		t.Fatalf("bootstrap load of actual shipped policy failed: %v", err)
	}
	if !reflect.DeepEqual(bootPol.RequiredChecks, wantChecks) || bootPol.DefaultTarget != "develop" {
		t.Fatalf("unexpected bootstrapped policy: %+v", bootPol)
	}
	if runtime.GOOS == "windows" {
		if !reflect.DeepEqual(bootPol.GateCommand, wantWinGate) {
			t.Fatalf("expected Windows gate on Windows, got %v", bootPol.GateCommand)
		}
	} else {
		if !reflect.DeepEqual(bootPol.GateCommand, []string{"make", "check"}) {
			t.Fatalf("expected Unix gate on Unix, got %v", bootPol.GateCommand)
		}
	}

	// Land actual policy onto develop -> post-merge load succeeds without bootstrap, and refuses --bootstrap-policy.
	ghDir := filepath.Join(repoDir, ".github")
	if err := os.MkdirAll(ghDir, 0o750); err != nil {
		t.Fatalf("mkdir .github: %v", err)
	}
	if err := os.WriteFile(filepath.Join(ghDir, "delivery-policy.json"), raw, 0o644); err != nil {
		t.Fatalf("write repo policy: %v", err)
	}
	runGitNative(t, repoDir, "add", ".github/delivery-policy.json")
	runGitNative(t, repoDir, "commit", "-m", "chore: add delivery policy")
	postTip := runGitNative(t, repoDir, "rev-parse", "HEAD")

	landedPol, err := LoadApprovedPolicy(ctx, g, "NobleFactor/noblefactor-engprod", "develop", postTip, forbidden, "")
	if err != nil {
		t.Fatalf("post-merge load of actual shipped policy failed: %v", err)
	}
	if !reflect.DeepEqual(landedPol.RequiredChecks, wantChecks) || landedPol.PolicySha256 != bootPol.PolicySha256 {
		t.Fatalf("post-merge policy mismatch: %+v", landedPol)
	}

	if _, err := LoadApprovedPolicy(ctx, g, "NobleFactor/noblefactor-engprod", "develop", postTip, forbidden, extBootstrap); err == nil ||
		!strings.Contains(err.Error(), "BootstrapPolicyNotAllowed") {
		t.Fatalf("expected BootstrapPolicyNotAllowed once policy landed, got %v", err)
	}
}

// --- Native Git Rename, Target Inheritance, & Landed Trailers (Cross-Platform) ---

func TestCrossPlatform_GitIndexRenameAndTargetInheritanceAndTrailers(t *testing.T) {

	root := t.TempDir()
	repoDir := filepath.Join(root, "repo")
	if err := os.MkdirAll(filepath.Join(repoDir, "docs"), 0o750); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	runGitNative(t, repoDir, "init", "-b", "develop")
	runGitNative(t, repoDir, "config", "user.name", "Test Owner")
	runGitNative(t, repoDir, "config", "user.email", "owner@example.com")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "design.md"), []byte("baseline design content\n"), 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/design.md")
	runGitNative(t, repoDir, "commit", "-m", "chore: baseline")

	// Branch topic from develop.
	runGitNative(t, repoDir, "checkout", "-b", "doc/644-topic")

	// 1. Staged rename with ONLY destination declared MUST be refused without modifying the index!
	runGitNative(t, repoDir, "mv", "docs/design.md", "docs/renamed.md")
	renamedBytes, err := os.ReadFile(filepath.Join(repoDir, "docs", "renamed.md"))
	if err != nil {
		t.Fatalf("read renamed.md: %v", err)
	}
	g := &GitClient{dir: repoDir}
	ctx := context.Background()
	canonRoot, err := canonicalPath(repoDir)
	if err != nil {
		t.Fatalf("canonicalPath: %v", err)
	}

	partialDestOnly := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		IssuesAdvanced: []int{644},
		Files:          []ManifestFile{{Path: "docs/renamed.md", Sha256: sha256Bytes(renamedBytes)}},
	}
	if _, err := g.ConfirmIndexMatchesManifest(ctx, canonRoot, partialDestOnly, true); err == nil ||
		!strings.Contains(err.Error(), "docs/design.md") {
		t.Fatalf("expected staged rename missing source deletion to be refused naming docs/design.md, got %v", err)
	}

	// Staged rename with ONLY source deletion declared MUST also be refused!
	partialSrcOnly := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		IssuesAdvanced: []int{644},
		Files:          []ManifestFile{{Path: "docs/design.md", Delete: true}},
	}
	if _, err := g.ConfirmIndexMatchesManifest(ctx, canonRoot, partialSrcOnly, true); err == nil ||
		!strings.Contains(err.Error(), "docs/renamed.md") {
		t.Fatalf("expected staged rename missing destination digest to be refused naming docs/renamed.md, got %v", err)
	}

	// Declaring BOTH deletion of source and sha256 of destination MUST pass!
	fullRenameManifest := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		IssuesAdvanced: []int{644},
		Files: []ManifestFile{
			{Path: "docs/design.md", Delete: true},
			{Path: "docs/renamed.md", Sha256: sha256Bytes(renamedBytes)},
		},
	}
	if _, err := g.ConfirmIndexMatchesManifest(ctx, canonRoot, fullRenameManifest, true); err != nil {
		t.Fatalf("expected explicit delete+add rename manifest to pass, got %v", err)
	}
	runGitNative(t, repoDir, "commit", "-m", "docs: rename design")
	prevPRHead := runGitNative(t, repoDir, "rev-parse", "HEAD")

	// 2. Advance develop with unrelated upstream file, merge develop into topic, commit declared topic edit -> accepted!
	runGitNative(t, repoDir, "checkout", "develop")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "upstream-only.md"), []byte("upstream file\n"), 0o644); err != nil {
		t.Fatalf("write upstream-only.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/upstream-only.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: upstream advance")
	newTargetTip := runGitNative(t, repoDir, "rev-parse", "HEAD")

	runGitNative(t, repoDir, "checkout", "doc/644-topic")
	runGitNative(t, repoDir, "merge", "--no-edit", "develop")
	preCommitHead := runGitNative(t, repoDir, "rev-parse", "HEAD")

	updatedTopic := []byte("updated topic edit after merge\n")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "renamed.md"), updatedTopic, 0o644); err != nil {
		t.Fatalf("write updated renamed.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/renamed.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: follow-up topic edit")
	finalHead := runGitNative(t, repoDir, "rev-parse", "HEAD")

	updateManifest := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		IssuesAdvanced: []int{644},
		Files:          []ManifestFile{{Path: "docs/renamed.md", Sha256: sha256Bytes(updatedTopic)}},
	}
	if err := g.ConfirmFinalDeliveryCommit(ctx, canonRoot, updateManifest, finalHead, preCommitHead, prevPRHead, newTargetTip); err != nil {
		t.Fatalf("expected unchanged target-inherited docs/upstream-only.md to be accepted, got %v", err)
	}

	// Undeclared edit to docs/upstream-only.md (simulating conflict edit or topic tampering) MUST be refused!
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "upstream-only.md"), []byte("tampered upstream file\n"), 0o644); err != nil {
		t.Fatalf("tamper upstream-only.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/upstream-only.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: tamper upstream")
	tamperedHead := runGitNative(t, repoDir, "rev-parse", "HEAD")
	if err := g.ConfirmFinalDeliveryCommit(ctx, canonRoot, updateManifest, tamperedHead, "", prevPRHead, newTargetTip); err == nil ||
		!strings.Contains(err.Error(), "docs/upstream-only.md") {
		t.Fatalf("expected tampered upstream-only.md to be refused, got %v", err)
	}

	// Intermediate add+delete of undeclared docs/working-notes.md in newly outgoing history MUST be refused
	// even though docs/working-notes.md disappears from the final tree!
	runGitNative(t, repoDir, "reset", "--hard", finalHead)
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "working-notes.md"), []byte("temporary scratch note\n"), 0o644); err != nil {
		t.Fatalf("write working-notes.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/working-notes.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: temporary working notes")
	runGitNative(t, repoDir, "rm", "--", "docs/working-notes.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: remove working notes")
	scratchFinalHead := runGitNative(t, repoDir, "rev-parse", "HEAD")
	if err := g.ConfirmFinalDeliveryCommit(ctx, canonRoot, updateManifest, scratchFinalHead, "", prevPRHead, newTargetTip); err == nil ||
		!strings.Contains(err.Error(), "UnexpectedDeliveryPath") || !strings.Contains(err.Error(), "docs/working-notes.md") {
		t.Fatalf("expected intermediate add+delete of docs/working-notes.md to be refused with UnexpectedDeliveryPath, got %v", err)
	}

	// Historical add+delete already reachable from pinned PR head (scratchFinalHead) or target (develop) stays outside new delivery!
	runGitNative(t, repoDir, "checkout", "develop")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "local-notes.md"), []byte("historical upstream note\n"), 0o644); err != nil {
		t.Fatalf("write historical target local-notes.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/local-notes.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: add historical target local-notes")
	runGitNative(t, repoDir, "rm", "--", "docs/local-notes.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: remove historical target local-notes")
	targetAfterHistorical := runGitNative(t, repoDir, "rev-parse", "HEAD")

	runGitNative(t, repoDir, "checkout", "doc/644-topic")
	runGitNative(t, repoDir, "merge", "--no-edit", "develop")
	postHistPreCommit := runGitNative(t, repoDir, "rev-parse", "HEAD")
	v3Topic := []byte("v3 clean edit after historical pinned and target add+delete\n")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "renamed.md"), v3Topic, 0o644); err != nil {
		t.Fatalf("write v3 renamed.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/renamed.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: v3 clean edit")
	v3Final := runGitNative(t, repoDir, "rev-parse", "HEAD")
	v3Manifest := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		IssuesAdvanced: []int{644},
		Files:          []ManifestFile{{Path: "docs/renamed.md", Sha256: sha256Bytes(v3Topic)}},
	}
	if err := g.ConfirmFinalDeliveryCommit(ctx, canonRoot, v3Manifest, v3Final, postHistPreCommit, scratchFinalHead, targetAfterHistorical); err != nil {
		t.Fatalf("expected historical add+delete on pinned PR head and target to stay outside new delivery, got %v", err)
	}

	// 3. Landed commit trailer check (valid vs fenced).
	runGitNative(t, repoDir, "checkout", "develop")
	if err := os.WriteFile(filepath.Join(repoDir, "docs", "landed.md"), []byte("landed\n"), 0o644); err != nil {
		t.Fatalf("write landed.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/landed.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: good squash (#656)\n\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity")
	goodSquash := runGitNative(t, repoDir, "rev-parse", "HEAD")
	if err := g.ConfirmLandedCommitTrailers(ctx, goodSquash); err != nil {
		t.Fatalf("expected valid landed trailers to pass, got %v", err)
	}

	if err := os.WriteFile(filepath.Join(repoDir, "docs", "landed2.md"), []byte("landed2\n"), 0o644); err != nil {
		t.Fatalf("write landed2.md: %v", err)
	}
	runGitNative(t, repoDir, "add", "docs/landed2.md")
	runGitNative(t, repoDir, "commit", "-m", "docs: fenced squash\n\n```text\nSigned-off-by: Test Owner <owner@example.com>\nAssisted-by: Antigravity\n```\n\nTrailing prose.")
	badSquash := runGitNative(t, repoDir, "rev-parse", "HEAD")
	if err := g.ConfirmLandedCommitTrailers(ctx, badSquash); err == nil || !strings.Contains(err.Error(), "TrailersMissing") {
		t.Fatalf("expected TrailersMissing on fenced trailers, got %v", err)
	}
}

// --- Hard Deadline & Context-Bounded Receipt Lock (Cross-Platform, Including Windows) ---

func TestCrossPlatform_HardDeadlineAndReceiptLockBounds(t *testing.T) {

	// 1. Subprocess spawning a pipe-holding grandchild must abort tightly near a 100ms deadline on every OS!
	binDir := t.TempDir()
	parentBin := installSelfMockBinary(t, binDir, "pipe-parent")
	childBin := installSelfMockBinary(t, binDir, "pipe-child")
	t.Setenv("GIT_DELIVER_PR_SELF_MOCK", "1")
	t.Setenv("GIT_DELIVER_PR_PIPE_CHILD", childBin)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := runCommand(ctx, "", "Pipe-holding child deadline test", false, parentBin)
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "DeadlineExceeded") {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	if elapsed > 450*time.Millisecond {
		t.Fatalf("deadline overran excessively: elapsed=%v (want <= 450ms)", elapsed)
	}

	// 2. WriteReceiptAtomic must respect ctx deadline immediately when lockfile is held (not wait 10s!).
	stateDir := t.TempDir()
	store, err := NewStateStore(stateDir, nil)
	if err != nil {
		t.Fatalf("NewStateStore: %v", err)
	}
	lockPath := store.ReceiptPath("NobleFactor/noblefactor-engprod", 656) + ".lock"
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o750); err != nil {
		t.Fatalf("mkdir lock parent: %v", err)
	}
	if err := os.WriteFile(lockPath, []byte("held"), 0o600); err != nil {
		t.Fatalf("create lockfile: %v", err)
	}

	lockCtx, lockCancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer lockCancel()

	start = time.Now()
	err = store.WriteReceiptAtomic(lockCtx, DeliveryReceipt{
		SchemaVersion: 1,
		Repository:    "NobleFactor/noblefactor-engprod",
		PrNumber:      656,
		WorktreeRoot:  filepath.Join(stateDir, "wt"),
		Branch:        "doc/644",
		Target:        "develop",
	}, true)
	elapsed = time.Since(start)
	if err == nil || !strings.Contains(err.Error(), "DeadlineExceeded") {
		t.Fatalf("expected DeadlineExceeded when receipt lock is held past ctx deadline, got %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("WriteReceiptAtomic lock wait overran ctx deadline: elapsed=%v", elapsed)
	}
}

// --- Atomic Remote Branch Delete Claim & Stale-Write Monotonic Preservation (Cross-Platform) ---

func TestCrossPlatform_AtomicRemoteDeleteClaimAndStaleWritePreservation(t *testing.T) {

	stateDir := t.TempDir()
	store, err := NewStateStore(stateDir, nil)
	if err != nil {
		t.Fatalf("NewStateStore: %v", err)
	}

	baseRec := DeliveryReceipt{
		SchemaVersion:    1,
		Repository:       "NobleFactor/noblefactor-engprod",
		PrNumber:         656,
		WorktreeRoot:     filepath.Join(stateDir, "wt-656"),
		Branch:           "doc/644-design-control-plane",
		Target:           "develop",
		PublishedHeadSha: strings.Repeat("1", 40),
		GitHubRecorded:   true,
		TrailersVerified: true,
		MergeCommitOID:   strings.Repeat("2", 40),
		MergedAt:         "2026-12-04T12:00:00Z",
	}
	if err := store.WriteReceiptAtomic(context.Background(), baseRec, false); err != nil {
		t.Fatalf("seed receipt: %v", err)
	}

	// 1. Launch 8 overlapping callers simultaneously claiming the first remote branch delete:
	//    EXACTLY ONE must get RemoteDeleteClaimed and the other 7 must get RemoteDeleteAlreadyAttempted.
	const callers = 8
	claims := make([]RemoteDeleteClaim, callers)
	errs := make([]error, callers)
	startCh := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startCh
			c, _, e := store.ClaimRemoteBranchDelete(context.Background(), baseRec)
			claims[idx] = c
			errs[idx] = e
		}(i)
	}
	close(startCh)
	wg.Wait()

	claimedCount := 0
	attemptedCount := 0
	for i := 0; i < callers; i++ {
		if errs[i] != nil {
			t.Fatalf("caller %d ClaimRemoteBranchDelete error: %v", i, errs[i])
		}
		switch claims[i] {
		case RemoteDeleteClaimed:
			claimedCount++
		case RemoteDeleteAlreadyAttempted:
			attemptedCount++
		default:
			t.Fatalf("caller %d unexpected claim outcome: %v", i, claims[i])
		}
	}
	if claimedCount != 1 || attemptedCount != callers-1 {
		t.Fatalf("expected exactly 1 RemoteDeleteClaimed and %d RemoteDeleteAlreadyAttempted, got claimed=%d attempted=%d",
			callers-1, claimedCount, attemptedCount)
	}

	// 2. A stale WriteReceiptAtomic carrying RemoteBranchDeleteAttempted=false MUST preserve RemoteBranchDeleteAttempted=true!
	staleCopy := baseRec
	staleCopy.RemoteBranchDeleteAttempted = false
	staleCopy.RemoteBranchDeleted = false
	if err := store.WriteReceiptAtomic(context.Background(), staleCopy, false); err != nil {
		t.Fatalf("stale WriteReceiptAtomic after attempt failed: %v", err)
	}
	afterStale1, err := store.ReadReceiptLocked(context.Background(), baseRec)
	if err != nil {
		t.Fatalf("ReadReceiptLocked after stale write 1: %v", err)
	}
	if !afterStale1.RemoteBranchDeleteAttempted || afterStale1.RemoteBranchDeleted {
		t.Fatalf("expected remote_branch_delete_attempted=true preserved after stale write, got %+v", afterStale1)
	}

	// 3. Complete remote_branch_deleted=true, then verify another stale write preserves BOTH flags and ClaimRemoteBranchDelete returns RemoteDeleteAlreadyCompleted!
	completedRec := afterStale1
	completedRec.RemoteBranchDeleted = true
	if err := store.WriteReceiptAtomic(context.Background(), completedRec, false); err != nil {
		t.Fatalf("write completed remote delete: %v", err)
	}
	if err := store.WriteReceiptAtomic(context.Background(), staleCopy, false); err != nil {
		t.Fatalf("stale WriteReceiptAtomic after completion failed: %v", err)
	}
	afterStale2, err := store.ReadReceiptLocked(context.Background(), baseRec)
	if err != nil {
		t.Fatalf("ReadReceiptLocked after stale write 2: %v", err)
	}
	if !afterStale2.RemoteBranchDeleteAttempted || !afterStale2.RemoteBranchDeleted {
		t.Fatalf("expected BOTH remote_branch_delete_attempted and remote_branch_deleted preserved after stale write, got %+v", afterStale2)
	}
	claimAfterDone, _, err := store.ClaimRemoteBranchDelete(context.Background(), staleCopy)
	if err != nil || claimAfterDone != RemoteDeleteAlreadyCompleted {
		t.Fatalf("expected RemoteDeleteAlreadyCompleted after checkpoint, got claim=%v err=%v", claimAfterDone, err)
	}
}

// --- Cobra Built-in Completion Subcommands (Cross-Platform: bash, zsh, fish, powershell) ---

func TestCrossPlatform_CompletionSubcommandsExitZero(t *testing.T) {

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		args := []string{"completion", shell}

		// Redirect os.Stdout before NewRootCmd() because Cobra captures stdout when registering completion commands.
		origStdout := os.Stdout
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		os.Stdout = w
		var captured bytes.Buffer
		done := make(chan struct{})
		go func() {
			_, _ = captured.ReadFrom(r)
			close(done)
		}()

		cmd := NewRootCmd()
		var errBuf bytes.Buffer
		cmd.SetErr(&errBuf)
		cmd.SetArgs(args)

		valErr := ValidateCommandLine(cmd, args)
		var execErr error
		if valErr == nil {
			execErr = cmd.Execute()
		}

		_ = w.Close()
		os.Stdout = origStdout
		<-done
		_ = r.Close()

		if valErr != nil {
			t.Fatalf("ValidateCommandLine(%v) failed: %v", args, valErr)
		}
		if execErr != nil {
			t.Fatalf("Execute(%v) failed: %v (stderr=%s)", args, execErr, errBuf.String())
		}
		if captured.Len() == 0 {
			t.Fatalf("expected non-empty %s completion script", shell)
		}
	}
}

// --- Native End-to-End Publish & Finish with Mocked GitHub (Runs Natively on Windows, macOS, and Linux!) ---

func TestCrossPlatform_NativePublishAndFinishWithMockGitHub(t *testing.T) {

	root := t.TempDir()
	originBare := filepath.Join(root, "origin.git")
	mainClone := filepath.Join(root, "noblefactor-engprod")
	topicWT := filepath.Join(root, "noblefactor-engprod.644-native")
	stateDir := filepath.Join(root, "owner-state")
	mockDir := filepath.Join(root, "mock-state")
	binDir := filepath.Join(root, "bin")

	for _, d := range []string{stateDir, mockDir, binDir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}

	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("git not on PATH: %v", err)
	}

	installSelfMockBinary(t, binDir, "gh")
	mockSSH := installSelfMockBinary(t, binDir, "mock-ssh")
	installSelfMockBinary(t, binDir, "make")
	installSelfMockBinary(t, binDir, "pwsh")
	installSelfMockBinary(t, binDir, "git-close-branch")

	t.Setenv("GIT_DELIVER_PR_SELF_MOCK", "1")
	t.Setenv("NATIVE_MOCK_DIR", mockDir)
	t.Setenv("NATIVE_MOCK_GIT", realGit)
	t.Setenv("NATIVE_MOCK_ORIGIN", originBare)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_SSH_COMMAND", fmt.Sprintf("%q", filepath.ToSlash(mockSSH)))
	t.Setenv("GIT_DELIVER_PR_STATE_DIR", stateDir)
	t.Setenv("GIT_DELIVER_PR_BUDGET_SECONDS", "15")
	t.Setenv("GIT_DELIVER_PR_FIRST_NAP_SECONDS", "1")
	t.Setenv("GIT_DELIVER_PR_POLL_NAP_SECONDS", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	const (
		branch = "doc/644-native-delivery"
		target = "develop"
	)

	// Initialize bare origin, main clone with actual repo .github/delivery-policy.json, and topic worktree.
	runGitNative(t, root, "init", "--bare", "-b", target, originBare)
	runGitNative(t, root, "clone", originBare, mainClone)
	runGitNative(t, mainClone, "config", "user.name", "Test Owner")
	runGitNative(t, mainClone, "config", "user.email", "owner@example.com")
	runGitNative(t, mainClone, "remote", "set-url", "origin", "git@github.com:NobleFactor/noblefactor-engprod.git")

	actualPolicy, err := os.ReadFile(actualRepoPolicyPath(t))
	if err != nil {
		t.Fatalf("read actual policy: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(mainClone, ".github"), 0o750); err != nil {
		t.Fatalf("mkdir .github: %v", err)
	}
	if err := os.WriteFile(filepath.Join(mainClone, ".github", "delivery-policy.json"), actualPolicy, 0o644); err != nil {
		t.Fatalf("write policy: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(mainClone, "docs"), 0o750); err != nil {
		t.Fatalf("mkdir docs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(mainClone, "docs", "design.md"), []byte("baseline\n"), 0o644); err != nil {
		t.Fatalf("write design: %v", err)
	}
	runGitNative(t, mainClone, "add", ".")
	runGitNative(t, mainClone, "commit", "-m", "chore: seed baseline")
	runGitNative(t, mainClone, "push", "-u", "origin", target)
	runGitNative(t, mainClone, "worktree", "add", "-b", branch, topicWT, "origin/"+target)

	// Seed mock issues #644 (advanced) and #651 (closed).
	seedNativeMockIssue(t, mockDir, 644, branch)
	seedNativeMockIssue(t, mockDir, 651, branch)

	// Stage delivery edit in topicWT and write external manifest following guide rules.
	newDesign := []byte("native cross-platform delivery content\n")
	if err := os.WriteFile(filepath.Join(topicWT, "docs", "design.md"), newDesign, 0o644); err != nil {
		t.Fatalf("write updated design: %v", err)
	}
	runGitNative(t, topicWT, "add", "--", "docs/design.md")

	manifestDoc := map[string]any{
		"schema_version":  1,
		"repository":      "NobleFactor/noblefactor-engprod",
		"issue":           644,
		"branch":          branch,
		"target":          target,
		"assisting_agent": "Antigravity",
		"commit_message":  "docs: native cross-platform publish (#644)",
		"pr_title":        "docs: native cross-platform publish (#644)",
		"pr_body":         "## Summary\n\nWritten with AI assistance for #644.",
		"issues_advanced": []int{644},
		"issues_closed":   []int{651},
		"files":           []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(newDesign)}},
	}
	manifestBytes, _ := json.MarshalIndent(manifestDoc, "", "  ")
	manifestPath := filepath.Join(root, "native-delivery.json")
	if err := os.WriteFile(manifestPath, append(manifestBytes, '\n'), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}

	// 1. Run native Publish end-to-end!
	pub, err := NewDeliverer(topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: stateDir,
		InitialWorkDir:         topicWT,
	})
	if err != nil {
		t.Fatalf("native Publish failed on %s: %v", runtime.GOOS, err)
	}
	if pub.PullRequest != 656 {
		t.Fatalf("expected PR #656, got %+v", pub)
	}

	// Verify platform gate ran with the expected executable (pwsh on Windows, make on Unix).
	gateLog, err := os.ReadFile(filepath.Join(mockDir, "gate.log"))
	if err != nil {
		t.Fatalf("expected gate.log to be recorded: %v", err)
	}
	expectedGate := "make"
	if runtime.GOOS == "windows" {
		expectedGate = "pwsh"
	}
	if !strings.Contains(string(gateLog), expectedGate) {
		t.Fatalf("expected %q gate on %s, got %q", expectedGate, runtime.GOOS, string(gateLog))
	}

	// Verify rendered PR description carries Closes #651., Signed-off-by:, and Assisted-by:.
	prRaw, err := os.ReadFile(filepath.Join(mockDir, "pr_656.json"))
	if err != nil {
		t.Fatalf("read mock pr_656.json: %v", err)
	}
	var prData nativeMockPR
	if err := json.Unmarshal(prRaw, &prData); err != nil {
		t.Fatalf("unmarshal pr_656: %v", err)
	}
	for _, want := range []string{
		"Closes #651.",
		"Signed-off-by: Test Owner <owner@example.com>",
		"Assisted-by: Antigravity",
	} {
		if !strings.Contains(prData.Body, want) {
			t.Fatalf("expected PR body to contain %q, got:\n%s", want, prData.Body)
		}
	}

	// 2. Simulate Owner squash-merge onto origin/develop (landing PR body trailers on develop).
	mergeClone := filepath.Join(root, "merge-clone")
	runGitNative(t, root, "clone", originBare, mergeClone)
	runGitNative(t, mergeClone, "config", "user.name", "Test Owner")
	runGitNative(t, mergeClone, "config", "user.email", "owner@example.com")
	runGitNative(t, mergeClone, "checkout", target)
	if err := os.WriteFile(filepath.Join(mergeClone, "docs", "design.md"), newDesign, 0o644); err != nil {
		t.Fatalf("write merged design: %v", err)
	}
	runGitNative(t, mergeClone, "add", "--", "docs/design.md")
	runGitNative(t, mergeClone, "commit", "-m", "docs: native cross-platform publish (#656)\n\n"+prData.Body)
	mergeSha := runGitNative(t, mergeClone, "rev-parse", "HEAD")
	runGitNative(t, mergeClone, "push", "origin", target)

	prData.State = "MERGED"
	prData.MergedAt = "2026-12-03T12:30:00Z"
	prData.MergeCommit = &nativeMockOID{OID: mergeSha}
	mergedJSON, _ := json.MarshalIndent(prData, "", "  ")
	if err := os.WriteFile(filepath.Join(mockDir, "pr_656.json"), mergedJSON, 0o644); err != nil {
		t.Fatalf("update merged pr_656: %v", err)
	}

	// 3. Run native Finish end-to-end!
	fin, err := NewDeliverer(topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		StateDirectoryOverride: stateDir,
		InitialWorkDir:         topicWT,
	})
	if err != nil {
		t.Fatalf("native Finish failed on %s: %v", runtime.GOOS, err)
	}
	if fin.MergeCommit != mergeSha || len(fin.Steps) != 2 {
		t.Fatalf("unexpected native Finish summary: %+v", fin)
	}
	for _, st := range fin.Steps {
		if st.Step == 644 && (st.State != "OPEN" || st.Status != "In progress") {
			t.Fatalf("expected #644 OPEN/In progress, got %+v", st)
		}
		if st.Step == 651 && (st.State != "CLOSED" || st.Status != "Closed") {
			t.Fatalf("expected #651 CLOSED/Closed, got %+v", st)
		}
	}

	// Confirm remote branch deleted, topic worktree removed, mainClone synced to mergeSha, and receipt marked finished!
	if runGitNative(t, mainClone, "rev-parse", "HEAD") != mergeSha {
		t.Fatalf("expected mainClone HEAD to sync to %s", mergeSha)
	}
	if _, err := os.Stat(topicWT); !os.IsNotExist(err) {
		t.Fatalf("expected topic worktree %s to be removed", topicWT)
	}
	recRaw, err := os.ReadFile(pub.RecordPath)
	if err != nil {
		t.Fatalf("read final receipt: %v", err)
	}
	var rec DeliveryReceipt
	_ = json.Unmarshal(recRaw, &rec)
	if !rec.RemoteBranchDeleted || rec.FinishedAt == "" {
		t.Fatalf("expected remote_branch_deleted=true and finished_at set, got %+v", rec)
	}
}

// --- Pure-Go Self-Reexec Mock Implementations (Windows + Unix) ---

type nativeMockOID struct {
	OID string `json:"oid"`
}

type nativeMockPR struct {
	Number                  int                 `json:"number"`
	State                   string              `json:"state"`
	URL                     string              `json:"url"`
	HeadRefName             string              `json:"headRefName"`
	BaseRefName             string              `json:"baseRefName"`
	IsCrossRepository       bool                `json:"isCrossRepository"`
	HeadRepository          map[string]string   `json:"headRepository"`
	HeadRepositoryOwner     map[string]string   `json:"headRepositoryOwner"`
	HeadRefOID              string              `json:"headRefOid"`
	Title                   string              `json:"title"`
	Body                    string              `json:"body"`
	Mergeable               string              `json:"mergeable"`
	MergeStateStatus        string              `json:"mergeStateStatus"`
	ReviewDecision          string              `json:"reviewDecision"`
	ClosingIssuesReferences []map[string]any    `json:"closingIssuesReferences"`
	CreatedAt               string              `json:"createdAt"`
	MergedAt                string              `json:"mergedAt"`
	MergeCommit             *nativeMockOID      `json:"mergeCommit"`
	Commits                 []map[string]string `json:"commits"`
}

func seedNativeMockIssue(t *testing.T, mockDir string, num int, branch string) {

	t.Helper()
	if err := os.WriteFile(filepath.Join(mockDir, fmt.Sprintf("issue_%d.json", num)),
		[]byte(fmt.Sprintf(`{"number":%d,"state":"OPEN"}`, num)), 0o644); err != nil {
		t.Fatalf("seed native issue %d: %v", num, err)
	}
	rowJSON := fmt.Sprintf(`{"data":{"repository":{"issue":{"projectItems":{"nodes":[{
		"id":"ITEM_%d",
		"project":{"id":"PROJ_1","title":"Schedule: engprod","fields":{"nodes":[
			{"id":"F_STATUS","name":"Status","options":[{"id":"OPT_INPROG","name":"In progress"},{"id":"OPT_CLOSED","name":"Closed"}]},
			{"id":"F_WORKTREE","name":"Worktree"}
		]}},
		"fieldValues":{"nodes":[
			{"name":"In progress","field":{"name":"Status"}},
			{"text":"https://github.com/NobleFactor/noblefactor-engprod/tree/%s","field":{"name":"Worktree"}}
		]}
	}]}}}}}`, num, branch)
	if err := os.WriteFile(filepath.Join(mockDir, fmt.Sprintf("row_%d.json", num)), []byte(rowJSON), 0o644); err != nil {
		t.Fatalf("seed native row %d: %v", num, err)
	}
}

func runNativePipeParent() int {

	child := os.Getenv("GIT_DELIVER_PR_PIPE_CHILD")
	cmd := exec.Command(child)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Start()
	time.Sleep(2 * time.Second)
	return 0
}

func runNativeMockGate(name string, args []string) int {

	mockDir := os.Getenv("NATIVE_MOCK_DIR")
	f, err := os.OpenFile(filepath.Join(mockDir, "gate.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = fmt.Fprintf(f, "%s %s\n", name, strings.Join(args, " "))
		_ = f.Close()
	}
	return 0
}

func runNativeMockSSH(args []string) int {

	realGit := os.Getenv("NATIVE_MOCK_GIT")
	originBare := os.Getenv("NATIVE_MOCK_ORIGIN")
	remoteCmd := ""
	if len(args) > 0 {
		remoteCmd = args[len(args)-1]
	}

	var gitSub string
	switch {
	case strings.Contains(remoteCmd, "upload-pack"):
		gitSub = "upload-pack"
	case strings.Contains(remoteCmd, "receive-pack"):
		gitSub = "receive-pack"
	default:
		return 1
	}

	cmd := exec.Command(realGit, gitSub, originBare)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return 1
	}
	return 0
}

func runNativeMockCloseBranch(args []string) int {

	realGit := os.Getenv("NATIVE_MOCK_GIT")
	branch := ""
	localOnly := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--local-only":
			localOnly = true
		case "--branch":
			if i+1 < len(args) {
				branch = args[i+1]
				i++
			}
		}
	}
	if !localOnly || branch == "" {
		_, _ = fmt.Fprintln(os.Stderr, "expected --local-only and --branch")
		return 2
	}

	cwd, _ := os.Getwd()
	out, err := exec.Command(realGit, "-C", cwd, "worktree", "list", "--porcelain").Output()
	if err == nil {
		curWT := ""
		for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
			if strings.HasPrefix(line, "worktree ") {
				curWT = strings.TrimPrefix(line, "worktree ")
			} else if line == "branch refs/heads/"+branch && curWT != "" {
				_ = exec.Command(realGit, "-C", cwd, "worktree", "remove", "--force", curWT).Run()
			}
		}
	}
	_ = exec.Command(realGit, "-C", cwd, "branch", "-D", branch).Run()
	return 0
}

func runNativeMockGH(args []string) int {

	mockDir := os.Getenv("NATIVE_MOCK_DIR")
	realGit := os.Getenv("NATIVE_MOCK_GIT")
	originBare := os.Getenv("NATIVE_MOCK_ORIGIN")
	if len(args) == 0 {
		return 1
	}

	switch args[0] {
	case "auth":
		return 0
	case "pr":
		return runNativeMockGHPR(mockDir, realGit, originBare, args[1:])
	case "issue":
		return runNativeMockGHIssue(mockDir, args[1:])
	case "api":
		return runNativeMockGHAPI(mockDir, args[1:])
	}
	return 97
}

var reNativeCloses = regexp.MustCompile(`(?i)\b(?:closes|fixes|resolves)\s+#([0-9]+)`)

func runNativeMockGHPR(mockDir, realGit, originBare string, args []string) int {

	if len(args) == 0 {
		return 1
	}
	switch args[0] {
	case "list":
		matches, _ := filepath.Glob(filepath.Join(mockDir, "pr_*.json"))
		var out []nativeMockPR
		for _, f := range matches {
			raw, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			var pr nativeMockPR
			if json.Unmarshal(raw, &pr) == nil {
				out = append(out, pr)
			}
		}
		if out == nil {
			out = []nativeMockPR{}
		}
		enc, _ := json.Marshal(out)
		_, _ = os.Stdout.Write(enc)
		return 0
	case "create":
		var base, head, title, bodyFile string
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--base":
				base = args[i+1]
				i++
			case "--head":
				head = args[i+1]
				i++
			case "--title":
				title = args[i+1]
				i++
			case "--body-file":
				bodyFile = args[i+1]
				i++
			}
		}
		shaBytes, err := exec.Command(realGit, "--git-dir", originBare, "rev-parse", "refs/heads/"+head).Output()
		if err != nil {
			return 1
		}
		bodyBytes, err := os.ReadFile(bodyFile)
		if err != nil {
			return 1
		}
		bodyStr := string(bodyBytes)
		closing := []map[string]any{}
		seen := map[int]bool{}
		for _, m := range reNativeCloses.FindAllStringSubmatch(bodyStr, -1) {
			n, _ := strconv.Atoi(m[1])
			if n > 0 && !seen[n] {
				seen[n] = true
				closing = append(closing, map[string]any{
					"number":     n,
					"repository": map[string]string{"nameWithOwner": "NobleFactor/noblefactor-engprod"},
				})
			}
		}
		pr := nativeMockPR{
			Number:                  656,
			State:                   "OPEN",
			URL:                     "https://github.com/NobleFactor/noblefactor-engprod/pull/656",
			HeadRefName:             head,
			BaseRefName:             base,
			IsCrossRepository:       false,
			HeadRepository:          map[string]string{"name": "noblefactor-engprod"},
			HeadRepositoryOwner:     map[string]string{"login": "NobleFactor"},
			HeadRefOID:              strings.TrimSpace(string(shaBytes)),
			Title:                   title,
			Body:                    bodyStr,
			Mergeable:               "MERGEABLE",
			MergeStateStatus:        "CLEAN",
			ReviewDecision:          "APPROVED",
			ClosingIssuesReferences: closing,
			CreatedAt:               "2026-12-03T12:00:00Z",
			Commits:                 []map[string]string{{"committedDate": "2026-12-03T10:00:00Z"}},
		}
		raw, _ := json.MarshalIndent(pr, "", "  ")
		_ = os.WriteFile(filepath.Join(mockDir, "pr_656.json"), raw, 0o644)
		_, _ = fmt.Fprintln(os.Stdout, pr.URL)
		return 0
	case "view":
		raw, err := os.ReadFile(filepath.Join(mockDir, "pr_"+args[1]+".json"))
		if err != nil {
			return 1
		}
		_, _ = os.Stdout.Write(raw)
		return 0
	}
	return 97
}

func runNativeMockGHIssue(mockDir string, args []string) int {

	if len(args) < 2 {
		return 1
	}
	num := args[1]
	switch args[0] {
	case "view":
		raw, err := os.ReadFile(filepath.Join(mockDir, "issue_"+num+".json"))
		if err != nil {
			return 1
		}
		_, _ = os.Stdout.Write(raw)
		return 0
	case "comment":
		bodyFile := ""
		for i := 2; i < len(args); i++ {
			if args[i] == "--body-file" && i+1 < len(args) {
				bodyFile = args[i+1]
			}
		}
		bodyBytes, _ := os.ReadFile(bodyFile)
		appendNativeComment(mockDir, num, string(bodyBytes))
		return 0
	case "close":
		p := filepath.Join(mockDir, "issue_"+num+".json")
		_ = os.WriteFile(p, []byte(fmt.Sprintf(`{"number":%s,"state":"CLOSED"}`, num)), 0o644)
		return 0
	}
	return 97
}

func appendNativeComment(mockDir, num, body string) {

	p := filepath.Join(mockDir, "comments_"+num+".json")
	var list []map[string]any
	if raw, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(raw, &list)
	}
	list = append(list, map[string]any{"id": 100 + len(list), "body": body})
	out, _ := json.Marshal(list)
	_ = os.WriteFile(p, out, 0o644)
}

func runNativeMockGHAPI(mockDir string, args []string) int {

	method := "GET"
	inputFile := ""
	endpoint := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-X", "--method":
			method = args[i+1]
			i++
		case "--input":
			inputFile = args[i+1]
			i++
		case "--paginate", "--slurp":
		default:
			if endpoint == "" {
				endpoint = args[i]
			}
		}
	}

	if endpoint == "graphql" {
		rawIn, _ := os.ReadFile(inputFile)
		var req struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		_ = json.Unmarshal(rawIn, &req)
		if strings.Contains(req.Query, "reviewThreads") {
			_, _ = fmt.Fprintln(os.Stdout, `{"data":{"repository":{"pullRequest":{"reviewThreads":{"pageInfo":{"hasNextPage":false},"nodes":[{"isResolved":true}]}}}}}`)
			return 0
		}
		if strings.Contains(req.Query, "projectItems") {
			num := int(req.Variables["number"].(float64))
			raw, _ := os.ReadFile(filepath.Join(mockDir, fmt.Sprintf("row_%d.json", num)))
			_, _ = os.Stdout.Write(raw)
			return 0
		}
		if strings.Contains(req.Query, "updateProjectV2ItemFieldValue") {
			itemID, _ := req.Variables["i"].(string)
			fieldID, _ := req.Variables["f"].(string)
			num := strings.TrimPrefix(itemID, "ITEM_")
			rf := filepath.Join(mockDir, "row_"+num+".json")
			raw, _ := os.ReadFile(rf)
			var doc map[string]any
			_ = json.Unmarshal(raw, &doc)
			nodes := doc["data"].(map[string]any)["repository"].(map[string]any)["issue"].(map[string]any)["projectItems"].(map[string]any)["nodes"].([]any)
			fvs := nodes[0].(map[string]any)["fieldValues"].(map[string]any)["nodes"].([]any)
			for _, item := range fvs {
				m := item.(map[string]any)
				fname := m["field"].(map[string]any)["name"].(string)
				if fieldID == "F_STATUS" && fname == "Status" {
					if req.Variables["o"] == "OPT_CLOSED" {
						m["name"] = "Closed"
					} else {
						m["name"] = "In progress"
					}
				}
				if fieldID == "F_WORKTREE" && fname == "Worktree" {
					m["text"] = req.Variables["v"]
				}
			}
			out, _ := json.Marshal(doc)
			_ = os.WriteFile(rf, out, 0o644)
			_, _ = fmt.Fprintln(os.Stdout, `{"data":{"updateProjectV2ItemFieldValue":{"projectV2Item":{"id":"ok"}}}}`)
			return 0
		}
		return 97
	}

	if strings.Contains(endpoint, "/rules/branches/") {
		_, _ = fmt.Fprintln(os.Stdout, `[[{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"quality-gate"}]}}]]`)
		return 0
	}

	if strings.Contains(endpoint, "/actions/runs?head_sha=") {
		prRaw, _ := os.ReadFile(filepath.Join(mockDir, "pr_656.json"))
		var pr nativeMockPR
		_ = json.Unmarshal(prRaw, &pr)
		out, _ := json.Marshal(map[string]any{
			"total_count": 1,
			"workflow_runs": []map[string]any{{
				"id":              1802,
				"run_attempt":     1,
				"path":            ".github/workflows/ci.yaml",
				"event":           "pull_request",
				"head_branch":     pr.HeadRefName,
				"head_sha":        pr.HeadRefOID,
				"status":          "completed",
				"conclusion":      "success",
				"run_started_at":  "2026-12-03T12:05:00Z",
				"head_repository": map[string]string{"full_name": "NobleFactor/noblefactor-engprod"},
				"pull_requests":   []map[string]any{{"number": pr.Number, "base": map[string]string{"ref": pr.BaseRefName}, "head": map[string]string{"ref": pr.HeadRefName, "sha": pr.HeadRefOID}}},
			}},
		})
		_, _ = os.Stdout.Write(out)
		return 0
	}

	if strings.Contains(endpoint, "/attempts/") && strings.Contains(endpoint, "/jobs") {
		prRaw, _ := os.ReadFile(filepath.Join(mockDir, "pr_656.json"))
		var pr nativeMockPR
		_ = json.Unmarshal(prRaw, &pr)
		out, _ := json.Marshal(map[string]any{
			"total_count": 4,
			"jobs": []map[string]any{
				{"id": 9001, "run_id": 1802, "run_attempt": 1, "head_sha": pr.HeadRefOID, "name": "quality-gate", "status": "completed", "conclusion": "success"},
				{"id": 9002, "run_id": 1802, "run_attempt": 1, "head_sha": pr.HeadRefOID, "name": "test-macos", "status": "completed", "conclusion": "success"},
				{"id": 9003, "run_id": 1802, "run_attempt": 1, "head_sha": pr.HeadRefOID, "name": "test-windows (windows-11-arm)", "status": "completed", "conclusion": "success"},
				{"id": 9004, "run_id": 1802, "run_attempt": 1, "head_sha": pr.HeadRefOID, "name": "test-windows (windows-2025)", "status": "completed", "conclusion": "success"},
			},
		})
		_, _ = os.Stdout.Write(out)
		return 0
	}

	if strings.Contains(endpoint, "/issues/") && strings.Contains(endpoint, "/comments") {
		after := strings.Split(endpoint, "/issues/")[1]
		num := strings.Split(after, "/")[0]
		if method == "POST" {
			rawIn, _ := os.ReadFile(inputFile)
			var bodyObj struct {
				Body string `json:"body"`
			}
			_ = json.Unmarshal(rawIn, &bodyObj)
			appendNativeComment(mockDir, num, bodyObj.Body)
			_, _ = fmt.Fprintln(os.Stdout, `{"id":100}`)
			return 0
		}
		raw, err := os.ReadFile(filepath.Join(mockDir, "comments_"+num+".json"))
		if err != nil {
			_, _ = fmt.Fprintln(os.Stdout, `[[]]`)
			return 0
		}
		_, _ = fmt.Fprintf(os.Stdout, "[%s]\n", string(raw))
		return 0
	}

	return 97
}
