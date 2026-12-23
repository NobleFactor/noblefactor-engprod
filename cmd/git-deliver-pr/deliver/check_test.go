// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheckAccess reports star's words when the sign-in falls short, and says what to install when star or its command is
// missing.
func TestCheckAccess(t *testing.T) {

	dir, bin := t.TempDir(), t.TempDir()
	t.Setenv("GIT_DELIVER_PR_FAKE_DIR", dir)
	star := &StarClient{dir: dir}
	check := func(want, says string) {
		t.Helper()
		err := star.CheckAccess(context.Background(), "NobleFactor", "git deliver-pr finish --pr 7")
		if got := refusalID(err); got != want {
			t.Fatalf("want refusal %q, got %q: %v", want, got, err)
		}
		if err != nil && (!strings.Contains(err.Error(), says) || strings.Contains(err.Error(), "Traceback")) {
			t.Errorf("want %q and no trace of star's own code, got: %v", says, err)
		}
	}

	t.Setenv("PATH", bin)
	check("StarMissing", "https://github.com/NobleFactor/devlore-cli")

	installFake(t, bin, "star")
	check("", "")

	writeFile(t, dir, "star-refusal", "The token lacks the scope project.\nAdd it.")
	check("AccessMissing", "The token lacks the scope project.\nAdd it.")

	// A star whose extension has no such command answers without star's mark of a command that stopped.
	writeFile(t, dir, "star-unknown", `Error: unknown command "access" for "star github"`)
	check("AccessNotChecked", "writ deploy")
}

// TestInsideWorktree refuses, where the system keeps a running program's folder, to finish from the worktree it removes.
func TestInsideWorktree(t *testing.T) {

	was := keepsOwnFolder
	defer func() { keepsOwnFolder = was }()
	keepsOwnFolder = true

	f := newFinishFixture(t, false)
	pr := PullRequestView{HeadRefName: "fix/7-topic", BaseRefName: "develop", MergeCommitOID: f.merged}
	for dir, want := range map[string]string{f.topic: "InsideWorktree", filepath.Join(f.topic, "deeper"): "InsideWorktree", f.clone: ""} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		_, commit, closing := NewDeliverer(dir, nil).checkClone(context.Background(), pr)
		got := ""
		if len(closing) > 0 {
			got = refusalID(closing[0])
		}
		if len(commit) != 0 || got != want {
			t.Errorf("from %s: want %q, got %v, %v", dir, want, commit, closing)
		}
	}
}

// TestIsWithin tells a folder under a worktree from one beside it whose name begins the same.
func TestIsWithin(t *testing.T) {

	root := filepath.Join(t.TempDir(), "example.7-topic")
	for dir, want := range map[string]bool{
		root:                        true,
		filepath.Join(root, "docs"): true,
		filepath.Dir(root):          false,
		root + "-later":             false,
		filepath.Join(filepath.Dir(root), "other"): false,
	} {
		if got := isWithin(dir, filepath.ToSlash(root)); got != want {
			t.Errorf("isWithin(%q, %q) = %v; want %v", dir, root, got, want)
		}
	}
}
