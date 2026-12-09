// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// --- Harness helpers ---

// readMockFile reads a file from the mock gh's state directory.
//
// Parameters:
//   - name: the file's name in the state directory.
//
// Returns:
//   - string: the file's content, or "" when there is no such file.
func (h *testHarness) readMockFile(name string) string {

	h.t.Helper()
	raw, err := os.ReadFile(filepath.Join(h.mockStateDir, name))
	if err != nil {
		return ""
	}
	return string(raw)
}

// writeManifestDoc writes a delivery manifest for the harness branch: a same-repository delivery that advances #644,
// with the given fields replacing or added to it.
//
// Parameters:
//   - name: the manifest's file name under the harness root.
//   - overrides: the fields that replace or add to the defaults.
//
// Returns:
//   - string: the manifest's path.
func (h *testHarness) writeManifestDoc(name string, overrides map[string]any) string {

	h.t.Helper()
	doc := map[string]any{
		"schema_version":  1,
		"repository":      "NobleFactor/noblefactor-engprod",
		"issue":           644,
		"branch":          h.branch,
		"target":          h.target,
		"assisting_agent": "Claude Code",
		"commit_message":  "docs: update control plane (#644)\n\nDrafted with AI assistance.",
		"pr_title":        "docs: control plane update (#644)",
		"pr_body":         "## Summary\n\nUpdates design for #644.\n\nDrafted with AI assistance.",
		"issues_advanced": []any{644},
		"issues_closed":   []any{},
	}
	for k, v := range overrides {
		doc[k] = v
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		h.t.Fatalf("marshal manifest: %v", err)
	}
	p := filepath.Join(h.root, name)
	if err := os.WriteFile(p, append(raw, '\n'), 0o644); err != nil {
		h.t.Fatalf("write manifest: %v", err)
	}
	return p
}

// writeMockFile writes a file into the mock gh's state directory.
//
// Parameters:
//   - name: the file's name in the state directory.
//   - content: the file's content.
func (h *testHarness) writeMockFile(name, content string) {

	h.t.Helper()
	if err := os.WriteFile(filepath.Join(h.mockStateDir, name), []byte(content), 0o644); err != nil {
		h.t.Fatalf("write mock %s: %v", name, err)
	}
}

// --- Policy workflows ---

func TestParsePolicyWorkflows_ListFormLegacyFormAndRefusals(t *testing.T) {

	policyJSON := func(rest string) []byte {
		return []byte(`{"schema_version": 1, "repository": "NobleFactor/devlore-cli", "default_target": "develop",
			"schedule_project": "Schedule: devlore", "gate": ["make", "check"]` + rest + `}`)
	}

	pol, err := parseDeliveryPolicyBytesForOS(policyJSON(`, "workflows": [
		{"workflow": ".github/workflows/ci.yaml", "required_checks": ["quality-gate", "test (linux-amd64)"]},
		{"workflow": ".github/workflows/installers.yaml", "required_checks": ["install.sh (darwin-arm64)"]}
	]`), "NobleFactor/devlore-cli", "list form", "darwin")
	if err != nil {
		t.Fatalf("workflows form refused: %v", err)
	}

	wantWorkflows := []PolicyWorkflow{
		{Path: ".github/workflows/ci.yaml", RequiredChecks: []string{"quality-gate", "test (linux-amd64)"}},
		{Path: ".github/workflows/installers.yaml", RequiredChecks: []string{"install.sh (darwin-arm64)"}},
	}
	if !reflect.DeepEqual(pol.Workflows, wantWorkflows) || pol.Workflow != ".github/workflows/ci.yaml" ||
		!reflect.DeepEqual(pol.RequiredChecks, []string{"quality-gate", "test (linux-amd64)", "install.sh (darwin-arm64)"}) {
		t.Fatalf("unexpected workflows policy: %+v", pol)
	}

	legacy, err := parseDeliveryPolicyBytesForOS(policyJSON(`, "workflow": ".github/workflows/ci.yaml", "required_checks": ["quality-gate"]`),
		"NobleFactor/devlore-cli", "legacy form", "darwin")
	if err != nil {
		t.Fatalf("legacy form refused: %v", err)
	}
	if !reflect.DeepEqual(legacy.Workflows, []PolicyWorkflow{{Path: ".github/workflows/ci.yaml", RequiredChecks: []string{"quality-gate"}}}) ||
		!reflect.DeepEqual(legacy.RequiredChecks, []string{"quality-gate"}) {
		t.Fatalf("legacy form did not become one workflow: %+v", legacy)
	}

	for name, rest := range map[string]string{
		"both forms": `, "workflow": ".github/workflows/ci.yaml", "required_checks": ["quality-gate"],
			"workflows": [{"workflow": ".github/workflows/installers.yaml", "required_checks": ["install.sh (darwin-arm64)"]}]`,
		"empty workflows list": `, "workflows": []`,
		"no workflow at all":   ``,
		"duplicate workflow": `, "workflows": [{"workflow": ".github/workflows/ci.yaml", "required_checks": ["a"]},
			{"workflow": ".github/workflows/ci.yaml", "required_checks": ["b"]}]`,
		"check named by two workflows": `, "workflows": [{"workflow": ".github/workflows/ci.yaml", "required_checks": ["quality-gate"]},
			{"workflow": ".github/workflows/installers.yaml", "required_checks": ["quality-gate"]}]`,
		"workflow without checks":        `, "workflows": [{"workflow": ".github/workflows/ci.yaml", "required_checks": []}]`,
		"unknown key in a workflow":      `, "workflows": [{"workflow": ".github/workflows/ci.yaml", "required_checks": ["a"], "jobs": 3}]`,
		"workflow outside its folder":    `, "workflows": [{"workflow": "ci.yaml", "required_checks": ["a"]}]`,
		"padded check in a workflow":     `, "workflows": [{"workflow": ".github/workflows/ci.yaml", "required_checks": [" a"]}]`,
		"legacy checks without workflow": `, "required_checks": ["quality-gate"]`,
	} {
		if _, err := parseDeliveryPolicyBytesForOS(policyJSON(rest), "NobleFactor/devlore-cli", name, "darwin"); err == nil ||
			!strings.Contains(err.Error(), "InvalidDeliveryPolicy") {
			t.Fatalf("%s: expected InvalidDeliveryPolicy, got %v", name, err)
		}
	}
}

// --- Manifest issue entries ---

func TestParseIssueList_BothFormsAndRefusals(t *testing.T) {

	const repo = "NobleFactor/noblefactor-engprod"
	raws := func(entries ...string) []json.RawMessage {
		out := make([]json.RawMessage, 0, len(entries))
		for _, e := range entries {
			out = append(out, json.RawMessage(e))
		}
		return out
	}

	nums, refs, err := parseIssueList(raws(`651`, `"NobleFactor/devlore-cli#1247"`, `"noblefactor/NOBLEFACTOR-ENGPROD#644"`,
		`"NobleFactor/devlore-cli#1246"`), repo, "issues_advanced")
	if err != nil {
		t.Fatalf("parseIssueList refused valid entries: %v", err)
	}
	if !reflect.DeepEqual(nums, []int{644, 651}) {
		t.Fatalf("expected the same-repository long form to become a plain number, got %v", nums)
	}
	wantRefs := []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1246}, {Repository: "NobleFactor/devlore-cli", Number: 1247}}
	if !reflect.DeepEqual(refs, wantRefs) {
		t.Fatalf("unexpected foreign issues %v", refs)
	}

	empty, none, err := parseIssueList(nil, repo, "issues_closed")
	if err != nil || empty == nil || len(empty) != 0 || none != nil {
		t.Fatalf("expected an empty, non-nil number list and no foreign issues, got %v %v %v", empty, none, err)
	}

	for name, entries := range map[string][]string{
		"zero":                {`0`},
		"negative":            {`-3`},
		"fraction":            {`1.5`},
		"null":                {`null`},
		"bool":                {`true`},
		"object":              {`{"number": 5}`},
		"bare number string":  {`"644"`},
		"hash only":           {`"#644"`},
		"zero in reference":   {`"NobleFactor/devlore-cli#0"`},
		"missing number":      {`"NobleFactor/devlore-cli#"`},
		"no owner":            {`"devlore-cli#5"`},
		"space":               {`"NobleFactor/devlore-cli #5"`},
		"duplicate number":    {`5`, `"NobleFactor/noblefactor-engprod#5"`},
		"duplicate reference": {`"NobleFactor/devlore-cli#5"`, `"noblefactor/devlore-cli#5"`},
	} {
		if _, _, err := parseIssueList(raws(entries...), repo, "issues_advanced"); err == nil || !strings.Contains(err.Error(), "InvalidManifest") {
			t.Fatalf("%s: expected InvalidManifest, got %v", name, err)
		}
	}
}

func TestLoadManifest_IssuesInAnotherRepository(t *testing.T) {

	tmp := t.TempDir()
	gitConfig := filepath.Join(tmp, "gitconfig")
	if err := os.WriteFile(gitConfig, []byte("[user]\n\tname = Test Owner\n\temail = owner@example.com\n"), 0o644); err != nil {
		t.Fatalf("write git config: %v", err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", gitConfig)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	git := &GitClient{dir: tmp}
	load := func(name string, edit func(doc map[string]any)) (Manifest, error) {
		doc := map[string]any{
			"schema_version":  1,
			"repository":      "NobleFactor/noblefactor-engprod",
			"issue":           644,
			"branch":          "doc/644-design-control-plane",
			"target":          "develop",
			"assisting_agent": "Claude Code",
			"commit_message":  "docs: record plans (#644)",
			"pr_title":        "docs: record plans (#644)",
			"pr_body":         "## Summary\n\nWritten with AI assistance.",
			"issues_advanced": []any{644, "NobleFactor/devlore-cli#1246"},
			"issues_closed":   []any{"NobleFactor/devlore-cli#1247"},
			"files":           []map[string]any{{"path": "docs/design.md", "sha256": strings.Repeat("a", 64)}},
		}
		edit(doc)
		raw, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("marshal manifest: %v", err)
		}
		p := filepath.Join(tmp, name+".json")
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			t.Fatalf("write manifest: %v", err)
		}
		return LoadManifest(context.Background(), git, p, nil)
	}

	m, err := load("mixed", func(map[string]any) {})
	if err != nil {
		t.Fatalf("manifest with issues in another repository refused: %v", err)
	}
	if m.Issue != 644 || m.ForeignIssue != nil ||
		!reflect.DeepEqual(m.ForeignAdvanced, []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1246}}) ||
		!reflect.DeepEqual(m.ForeignClosed, []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}}) {
		t.Fatalf("unexpected manifest issues: %+v", m)
	}
	if body := m.RenderPullRequestBody(); !strings.Contains(body, "Closes NobleFactor/devlore-cli#1247.") {
		t.Fatalf("rendered body lacks the foreign closing line:\n%s", body)
	}

	m, err = load("foreign-primary", func(doc map[string]any) { doc["issue"] = "NobleFactor/devlore-cli#1246" })
	if err != nil {
		t.Fatalf("manifest whose primary issue is in another repository refused: %v", err)
	}
	if m.Issue != 0 || m.ForeignIssue == nil || *m.ForeignIssue != (IssueRef{Repository: "NobleFactor/devlore-cli", Number: 1246}) {
		t.Fatalf("unexpected primary issue: %d %+v", m.Issue, m.ForeignIssue)
	}

	m, err = load("long-form-primary", func(doc map[string]any) { doc["issue"] = "NobleFactor/noblefactor-engprod#644" })
	if err != nil || m.Issue != 644 || m.ForeignIssue != nil {
		t.Fatalf("expected the same-repository long form primary to load as #644, got %d %+v %v", m.Issue, m.ForeignIssue, err)
	}

	m, err = load("foreign-close-in-commit", func(doc map[string]any) {
		doc["commit_message"] = "docs: record plans (#644)\n\nCloses NobleFactor/devlore-cli#1247."
	})
	if err != nil {
		t.Fatalf("declared foreign closing keyword in commit_message refused: %v", err)
	}

	for name, tc := range map[string]struct {
		edit func(doc map[string]any)
		want string
	}{
		"foreign primary in no list": {
			edit: func(doc map[string]any) { doc["issue"] = "NobleFactor/devlore-cli#9" },
			want: "Primary issue NobleFactor/devlore-cli#9 must appear",
		},
		"foreign issue in both lists": {
			edit: func(doc map[string]any) {
				doc["issues_closed"] = []any{"NobleFactor/devlore-cli#1247", "noblefactor/devlore-cli#1246"}
			},
			want: "appears in both issues_advanced and issues_closed",
		},
		"closing an advanced foreign issue": {
			edit: func(doc map[string]any) { doc["pr_title"] = "docs: record plans, fixes NobleFactor/devlore-cli#1246" },
			want: "NobleFactor/devlore-cli#1246, which is declared in issues_advanced",
		},
		"closing an undeclared foreign issue": {
			edit: func(doc map[string]any) {
				doc["commit_message"] = "docs: record plans (#644)\n\nResolves NobleFactor/devlore-cli#9."
			},
			want: "foreign repository issue NobleFactor/devlore-cli#9, which is not declared in issues_closed",
		},
		"null primary": {
			edit: func(doc map[string]any) { doc["issue"] = nil },
			want: "InvalidManifest",
		},
		"missing primary": {
			edit: func(doc map[string]any) { delete(doc, "issue") },
			want: "InvalidManifest",
		},
	} {
		if _, err := load(strings.ReplaceAll(name, " ", "-"), tc.edit); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: expected refusal containing %q, got %v", name, tc.want, err)
		}
	}
}

// --- Closing references ---

func TestCheckIssueDisposition_IssuesInAnotherRepository(t *testing.T) {

	const repo = "NobleFactor/noblefactor-engprod"
	disp := IssueDisposition{
		Advanced:        []int{644},
		ForeignClosed:   []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}},
		ForeignAdvanced: []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1246}},
	}

	if p := CheckIssueDisposition("Closes noblefactor/devlore-cli#1247.", repo, disp, "PR body", true); len(p) != 0 {
		t.Fatalf("declared foreign closing keyword refused: %v", p)
	}

	if p := CheckIssueDisposition("Closes https://github.com/NobleFactor/devlore-cli/issues/1247", repo, disp, "PR body", true); len(p) != 0 {
		t.Fatalf("declared foreign closing issue URL refused: %v", p)
	}

	p := CheckIssueDisposition("Closes NobleFactor/devlore-cli#1247.\nFixes NobleFactor/devlore-cli#1246.", repo, disp, "PR body", false)
	if len(p) != 1 || !strings.Contains(p[0], "NobleFactor/devlore-cli#1246, which is declared in issues_advanced") {
		t.Fatalf("expected one refusal for closing an advanced foreign issue, got %v", p)
	}

	p = CheckIssueDisposition("Resolves NobleFactor/devlore-cli#9999.", repo, disp, "PR body", false)
	if len(p) != 1 || !strings.Contains(p[0], "foreign repository issue NobleFactor/devlore-cli#9999, which is not declared in issues_closed") {
		t.Fatalf("expected one refusal for an undeclared foreign close, got %v", p)
	}

	p = CheckIssueDisposition("No closing keywords here.", repo, disp, "PR body", true)
	if len(p) != 1 || !strings.Contains(p[0], "'Closes NobleFactor/devlore-cli#1247'") {
		t.Fatalf("expected the foreign close to be required, got %v", p)
	}
}

func TestRenderPullRequestBody_ClosesIssuesInAnotherRepositoryOnce(t *testing.T) {

	m := Manifest{
		Repository:     "NobleFactor/noblefactor-engprod",
		AssistingAgent: "Claude Code",
		SignOff:        "Test Owner <owner@example.com>",
		PrBody:         "## Summary\n\nWritten with AI assistance.",
		IssuesClosed:   []int{651},
		ForeignClosed:  []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}},
	}

	body := m.RenderPullRequestBody()
	for _, want := range []string{"Closes #651.", "Closes NobleFactor/devlore-cli#1247.", "Assisted-by: Claude Code"} {
		if !strings.Contains(body, want) {
			t.Fatalf("rendered body lacks %q:\n%s", want, body)
		}
	}

	m.PrBody += "\n\nCloses NobleFactor/devlore-cli#1247."
	if got := strings.Count(m.RenderPullRequestBody(), "NobleFactor/devlore-cli#1247"); got != 1 {
		t.Fatalf("expected the foreign closing line once, got %d", got)
	}
}

func TestCheckEffectiveClosingProblems_IssuesInAnotherRepository(t *testing.T) {

	const repo = "NobleFactor/noblefactor-engprod"
	disp := IssueDisposition{Closed: []int{651}, ForeignClosed: []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}}}

	both := []ClosingIssueRef{{Number: 651, Repository: repo}, {Number: 1247, Repository: "noblefactor/devlore-cli"}}
	if p := checkEffectiveClosingProblems(repo, disp, true, both, "PR #656"); len(p) != 0 {
		t.Fatalf("authorized foreign closing reference refused: %v", p)
	}

	p := checkEffectiveClosingProblems(repo, disp, true, []ClosingIssueRef{{Number: 651, Repository: repo}}, "PR #656")
	if len(p) != 1 || !strings.Contains(p[0], "missing GitHub closingIssuesReferences entry for declared issues_closed NobleFactor/devlore-cli#1247") {
		t.Fatalf("expected the missing foreign closing reference to be reported, got %v", p)
	}

	extra := []ClosingIssueRef{{Number: 651, Repository: repo}, {Number: 1247, Repository: "NobleFactor/devlore-cli"},
		{Number: 5, Repository: "NobleFactor/devlore-cli"}}
	p = checkEffectiveClosingProblems(repo, disp, true, extra, "PR #656")
	if len(p) != 1 || !strings.Contains(p[0], "foreign repo NobleFactor/devlore-cli#5 not authorized") {
		t.Fatalf("expected the unauthorized foreign closing reference to be reported, got %v", p)
	}
}

// --- Schedule rows ---

func TestSelectScheduleRow_PolicyProjectThenOneSchedule(t *testing.T) {

	const policyProject = "Schedule: engprod"
	policyRow := &StepRow{ProjectID: "P1", ProjectTitle: policyProject}
	devlore := &StepRow{ProjectID: "P2", ProjectTitle: "Schedule: devlore"}
	scenario := &StepRow{ProjectID: "P3", ProjectTitle: "Scenario: onboarding"}
	workstation := &StepRow{ProjectID: "P4", ProjectTitle: "Schedule: workstation"}

	for name, tc := range map[string]struct {
		rows []*StepRow
		want *StepRow
	}{
		"policy project first":         {rows: []*StepRow{devlore, policyRow, scenario}, want: policyRow},
		"one other Schedule":           {rows: []*StepRow{scenario, devlore}, want: devlore},
		"no Schedule project":          {rows: []*StepRow{scenario}, want: nil},
		"no project at all":            {rows: nil, want: nil},
		"policy project beats several": {rows: []*StepRow{devlore, workstation, policyRow}, want: policyRow},
	} {
		got, err := selectScheduleRow(tc.rows, policyProject, "NobleFactor/devlore-cli#1246")
		if err != nil || got != tc.want {
			t.Fatalf("%s: expected %+v, got %+v (%v)", name, tc.want, got, err)
		}
	}

	for name, rows := range map[string][]*StepRow{
		"two other Schedules":        {devlore, scenario, workstation},
		"policy project title twice": {policyRow, {ProjectID: "P5", ProjectTitle: policyProject}},
	} {
		if _, err := selectScheduleRow(rows, policyProject, "NobleFactor/devlore-cli#1246"); err == nil ||
			!strings.Contains(err.Error(), "StepRowAmbiguous") || !strings.Contains(err.Error(), "NobleFactor/devlore-cli#1246") {
			t.Fatalf("%s: expected StepRowAmbiguous, got %v", name, err)
		}
	}
}

// --- Receipts ---

func TestReceipts_LegacyFormStillLoadsAndNewFormRecordsEveryRun(t *testing.T) {

	const repo = "NobleFactor/noblefactor-engprod"
	legacy := `{"schema_version": 1, "repository": "NobleFactor/noblefactor-engprod", "pr_number": 678, "issue": 645,
		"issues_advanced": [645], "issues_closed": [644], "schedule_project": "Schedule: engprod", "ci_verified": true,
		"ci_workflow": ".github/workflows/ci.yaml", "ci_run_id": 1802, "ci_run_attempt": 1}`

	var rec DeliveryReceipt
	if err := json.Unmarshal([]byte(legacy), &rec); err != nil {
		t.Fatalf("legacy receipt does not load: %v", err)
	}

	ciOnly := Policy{Workflows: []PolicyWorkflow{{Path: ".github/workflows/ci.yaml", RequiredChecks: []string{"quality-gate"}}}}
	twoWorkflows := Policy{Workflows: append(append([]PolicyWorkflow{}, ciOnly.Workflows...),
		PolicyWorkflow{Path: ".github/workflows/installers.yaml", RequiredChecks: []string{"install.sh (darwin-arm64)"}})}

	runs := receiptCiRuns(rec)
	if !reflect.DeepEqual(runs, []CertifiedWorkflowRun{{RunID: 1802, RunAttempt: 1, Workflow: ".github/workflows/ci.yaml"}}) {
		t.Fatalf("legacy receipt run not recovered: %+v", runs)
	}
	if !ciRunsCoverPolicy(runs, ciOnly) || ciRunsCoverPolicy(runs, twoWorkflows) {
		t.Fatalf("legacy run must cover the one-workflow policy and only it")
	}

	steps, err := finishSteps(repo, rec)
	want := []finishStep{{Repository: repo, Number: 645}, {Repository: repo, Number: 644, Close: true}}
	if err != nil || !reflect.DeepEqual(steps, want) {
		t.Fatalf("legacy receipt steps: expected %+v, got %+v (%v)", want, steps, err)
	}

	certified := []CertifiedWorkflowRun{
		{RunID: 1802, RunAttempt: 1, Workflow: ".github/workflows/ci.yaml"},
		{RunID: 1803, RunAttempt: 2, Workflow: ".github/workflows/installers.yaml"},
	}
	setReceiptCiRuns(&rec, certified)
	rec.ForeignIssuesAdvanced = []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1246}}
	rec.ForeignIssuesClosed = []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}}

	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("marshal receipt: %v", err)
	}
	var back DeliveryReceipt
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("new receipt does not load: %v", err)
	}
	if back.CiWorkflow != ".github/workflows/ci.yaml" || back.CiRunID != 1802 || back.CiRunAttempt != 1 ||
		!ciRunsCoverPolicy(receiptCiRuns(back), twoWorkflows) || ciRunsCoverPolicy(receiptCiRuns(back), ciOnly) {
		t.Fatalf("new receipt runs: %+v", back)
	}

	steps, err = finishSteps(repo, back)
	if err != nil || len(steps) != 4 || steps[2].label() != "NobleFactor/devlore-cli#1246" || steps[2].Close ||
		steps[3].label() != "NobleFactor/devlore-cli#1247" || !steps[3].Close || steps[0].label() != "#645" {
		t.Fatalf("new receipt steps: %+v (%v)", steps, err)
	}

	for name, bad := range map[string]IssueRef{
		"malformed slug":      {Repository: "not a slug", Number: 3},
		"own repository":      {Repository: "noblefactor/NOBLEFACTOR-engprod", Number: 3},
		"non-positive number": {Repository: "NobleFactor/devlore-cli", Number: 0},
	} {
		corrupt := back
		corrupt.ForeignIssuesAdvanced = []IssueRef{bad}
		if _, err := finishSteps(repo, corrupt); err == nil || !strings.Contains(err.Error(), "PublicationRecordCorrupt") {
			t.Fatalf("%s: expected PublicationRecordCorrupt, got %v", name, err)
		}
	}
}

// --- Branch rules ---

func TestParseRequiredStatusChecks_AndMissingRequiredChecks(t *testing.T) {

	raw := `[[{"type": "deletion"}, {"type": "required_status_checks", "parameters": {"required_status_checks": [
			{"context": "quality-gate"}, {"context": "install.sh (darwin-arm64)"}]}}],
		[{"type": "required_status_checks", "parameters": {"required_status_checks": [{"context": "quality-gate", "integration_id": 15368}]}}]]`

	got, err := parseRequiredStatusChecks([]byte(raw), "NobleFactor/devlore-cli", "develop")
	if err != nil || !reflect.DeepEqual(got, []string{"install.sh (darwin-arm64)", "quality-gate"}) {
		t.Fatalf("expected the union of required contexts, got %v (%v)", got, err)
	}

	if none, err := parseRequiredStatusChecks([]byte(`[[]]`), "NobleFactor/devlore-cli", "develop"); err != nil || len(none) != 0 {
		t.Fatalf("expected no required contexts, got %v (%v)", none, err)
	}

	if _, err := parseRequiredStatusChecks([]byte(`{"message": "Not Found"}`), "NobleFactor/devlore-cli", "develop"); err == nil ||
		!strings.Contains(err.Error(), "GitHubInvalidResponse") {
		t.Fatalf("expected GitHubInvalidResponse, got %v", err)
	}

	policy := Policy{RequiredChecks: []string{"quality-gate"}}
	if missing := missingRequiredChecks(policy, got); !reflect.DeepEqual(missing, []string{"install.sh (darwin-arm64)"}) {
		t.Fatalf("expected the installer check to be missing, got %v", missing)
	}

	policy.RequiredChecks = append(policy.RequiredChecks, "install.sh (darwin-arm64)", "test-macos")
	if missing := missingRequiredChecks(policy, got); missing != nil {
		t.Fatalf("expected no missing checks, got %v", missing)
	}
}

// --- End to end ---

func TestDeliver_IssuesInAnotherRepositoryAreRecordedOnTheirOwnSchedule(t *testing.T) {

	h := newTestHarness(t, true)
	branchLink := "https://github.com/NobleFactor/noblefactor-engprod/tree/" + h.branch
	h.seedIssueAndRowOn(1246, "OPEN", "In progress", branchLink, "PROJ_DEVLORE", "Schedule: devlore")
	h.seedIssueAndRowOn(1247, "OPEN", "In progress", branchLink, "PROJ_DEVLORE", "Schedule: devlore")

	designBytes := []byte("plans recorded across repositories\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	manifestPath := h.writeManifestDoc("cross-repository.json", map[string]any{
		"commit_message":  "docs: record plans across repositories (#644)\n\nNo closing keywords on the branch commit.",
		"pr_title":        "docs: record plans across repositories (#644)",
		"pr_body":         "## Summary\n\nAdvances #644 and NobleFactor/devlore-cli#1246.\n\nWritten with AI assistance.",
		"issues_advanced": []any{644, "NobleFactor/devlore-cli#1246"},
		"issues_closed":   []any{"NobleFactor/devlore-cli#1247"},
		"files":           []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)}},
	})

	pub, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Publish with issues in another repository failed: %v", err)
	}

	prRaw, err := os.ReadFile(filepath.Join(h.mockStateDir, "pr_656.json"))
	if err != nil {
		t.Fatalf("read pr_656.json: %v", err)
	}
	var prObj struct {
		Body string `json:"body"`
	}
	_ = json.Unmarshal(prRaw, &prObj)
	if !strings.Contains(prObj.Body, "Closes NobleFactor/devlore-cli#1247.") || strings.Contains(prObj.Body, "Closes NobleFactor/devlore-cli#1246") {
		t.Fatalf("created PR body must close devlore-cli#1247 and only it:\n%s", prObj.Body)
	}

	recRaw, err := os.ReadFile(pub.RecordPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	var rec DeliveryReceipt
	if err := json.Unmarshal(recRaw, &rec); err != nil {
		t.Fatalf("receipt does not load: %v", err)
	}
	if !reflect.DeepEqual(rec.ForeignIssuesAdvanced, []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1246}}) ||
		!reflect.DeepEqual(rec.ForeignIssuesClosed, []IssueRef{{Repository: "NobleFactor/devlore-cli", Number: 1247}}) ||
		!reflect.DeepEqual(rec.IssuesAdvanced, []int{644}) || len(rec.CiRuns) != 1 {
		t.Fatalf("receipt does not record the issues in another repository and the run: %s", recRaw)
	}

	h.simulateOwnerMerge(656, "docs: record plans across repositories (#656)\n\n"+prObj.Body+"\n")
	h.resetCounters()

	fin, err := NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
		PrNumber:               656,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err != nil {
		t.Fatalf("Finish with issues in another repository failed: %v", err)
	}

	prURL := "https://github.com/NobleFactor/noblefactor-engprod/pull/656"
	wantSteps := []StepFinishResult{
		{Repository: "NobleFactor/noblefactor-engprod", Step: 644, Project: "Schedule: engprod", State: "OPEN", Status: "In progress", Worktree: prURL},
		{Repository: "NobleFactor/devlore-cli", Step: 1246, Project: "Schedule: devlore", State: "OPEN", Status: "In progress", Worktree: prURL},
		{Repository: "NobleFactor/devlore-cli", Step: 1247, Project: "Schedule: devlore", State: "CLOSED", Status: "Closed", Worktree: prURL},
	}
	if !reflect.DeepEqual(fin.Steps, wantSteps) {
		t.Fatalf("unexpected finish steps:\n got %+v\nwant %+v", fin.Steps, wantSteps)
	}

	writeLog := h.readMockFile("issue_write_log")
	for _, want := range []string{
		"comment NobleFactor/noblefactor-engprod#644",
		"comment NobleFactor/devlore-cli#1246",
		"comment NobleFactor/devlore-cli#1247",
		"close NobleFactor/devlore-cli#1247",
	} {
		if !strings.Contains(writeLog, want+"\n") {
			t.Fatalf("issue writes lack %q:\n%s", want, writeLog)
		}
	}
	if strings.Contains(writeLog, "close NobleFactor/noblefactor-engprod#") || strings.Contains(writeLog, "close NobleFactor/devlore-cli#1246") {
		t.Fatalf("finish closed an issue it only advances:\n%s", writeLog)
	}

	if !strings.Contains(h.readMockFile("comments_1246.jsonl"), "Merged in NobleFactor/noblefactor-engprod#656 as `") {
		t.Fatalf("devlore-cli#1246 lacks the qualified merge comment:\n%s", h.readMockFile("comments_1246.jsonl"))
	}
	if !strings.Contains(h.readMockFile("comments_644.jsonl"), "Merged in #656 as `") {
		t.Fatalf("#644 lacks the merge comment:\n%s", h.readMockFile("comments_644.jsonl"))
	}
	if !strings.Contains(h.readMockFile("row_query_log"), "NobleFactor/devlore-cli#1246\n") {
		t.Fatalf("devlore-cli#1246's row was not read in its own repository:\n%s", h.readMockFile("row_query_log"))
	}
}

func TestFinish_RefusesBeforeAnyWriteWhenARowIsMissingOrAmbiguous(t *testing.T) {

	h := newTestHarness(t, true)
	branchLink := "https://github.com/NobleFactor/noblefactor-engprod/tree/" + h.branch

	designBytes := []byte("two advanced issues\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), designBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")

	manifestPath := h.writeManifestDoc("two-advanced.json", map[string]any{
		"issues_advanced": []any{644, 651},
		"files":           []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(designBytes)}},
	})

	if _, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	prRaw, err := os.ReadFile(filepath.Join(h.mockStateDir, "pr_656.json"))
	if err != nil {
		t.Fatalf("read pr_656.json: %v", err)
	}
	var prObj struct {
		Body string `json:"body"`
	}
	_ = json.Unmarshal(prRaw, &prObj)
	h.simulateOwnerMerge(656, "docs: control plane update (#656)\n\n"+prObj.Body+"\n")

	finish := func() (FinishSummary, error) {
		return NewDeliverer(h.topicWT, nil).Finish(context.Background(), FinishOptions{
			PrNumber:               656,
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
	}

	rowFile := filepath.Join(h.mockStateDir, "row_651.json")
	twoSchedules := `{"data": {"repository": {"issue": {"projectItems": {"nodes": [
		{"id": "ITEM_651", "project": {"id": "PROJ_2", "title": "Schedule: devlore", "fields": {"nodes": []}}, "fieldValues": {"nodes": []}},
		{"id": "ITEM_651", "project": {"id": "PROJ_3", "title": "Schedule: workstation", "fields": {"nodes": []}}, "fieldValues": {"nodes": []}}
	]}}}}}`

	for name, tc := range map[string]struct {
		row  string
		want string
	}{
		"no row anywhere":       {row: `{"data": {"repository": {"issue": {"projectItems": {"nodes": []}}}}}`, want: "StepHasNoRow"},
		"rows on two Schedules": {row: twoSchedules, want: "StepRowAmbiguous"},
	} {
		if err := os.WriteFile(rowFile, []byte(tc.row), 0o644); err != nil {
			t.Fatalf("%s: write row: %v", name, err)
		}
		h.resetCounters()

		if _, err := finish(); err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "#651") {
			t.Fatalf("%s: expected %s for #651, got %v", name, tc.want, err)
		}
		if h.count("gh_write_count") != 0 || h.count("comment_post_count") != 0 || h.count("issue_comment_count") != 0 ||
			h.count("project_write_count") != 0 || h.count("close_branch_count") != 0 {
			t.Fatalf("%s: expected zero writes before the refusal, got gh=%d time=%d comments=%d rows=%d close-branch=%d", name,
				h.count("gh_write_count"), h.count("comment_post_count"), h.count("issue_comment_count"),
				h.count("project_write_count"), h.count("close_branch_count"))
		}
	}

	h.seedIssueAndRow(651, "OPEN", "In progress", branchLink)
	fin, err := finish()
	if err != nil {
		t.Fatalf("Finish after restoring #651's row failed: %v", err)
	}
	if len(fin.Steps) != 2 || fin.Steps[0].Step != 644 || fin.Steps[1].Step != 651 {
		t.Fatalf("expected #644 and #651 recorded, got %+v", fin.Steps)
	}
}

func TestPublish_RefusesAPolicyBehindTheBranchRules(t *testing.T) {

	h := newTestHarness(t, true)
	h.writeMockFile("branch_rules.json", `[[{"type": "required_status_checks", "parameters": {"required_status_checks": [
		{"context": "quality-gate"}, {"context": "install.sh (darwin-arm64)"}]}}]]`)

	newBytes := []byte("policy behind the rules\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), newBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("delivery.json", []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)}}, nil)
	h.resetCounters()

	_, err := NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
		ManifestPath:           manifestPath,
		StateDirectoryOverride: h.stateDir,
		InitialWorkDir:         h.topicWT,
	})
	if err == nil || !strings.Contains(err.Error(), "PolicyBehindBranchRules") || !strings.Contains(err.Error(), "install.sh (darwin-arm64)") {
		t.Fatalf("expected PolicyBehindBranchRules naming the missing check, got %v", err)
	}
	if h.count("push_count") != 0 || h.count("gh_write_count") != 0 || h.count("gate_count") != 0 {
		t.Fatalf("expected zero pushes, gate runs and GitHub writes, got push=%d gate=%d gh=%d",
			h.count("push_count"), h.count("gate_count"), h.count("gh_write_count"))
	}
}

func TestPublish_ReadyOnlyAfterEveryPolicyWorkflowPasses(t *testing.T) {

	h := newTestHarness(t, true)
	t.Setenv("GIT_DELIVER_PR_BUDGET_SECONDS", "10")

	policyRaw, err := os.ReadFile(filepath.Join(h.repoRoot, ".github", "delivery-policy.json"))
	if err != nil {
		t.Fatalf("read policy: %v", err)
	}
	var policyDoc map[string]any
	if err := json.Unmarshal(policyRaw, &policyDoc); err != nil {
		t.Fatalf("unmarshal policy: %v", err)
	}
	policyDoc["workflows"] = []map[string]any{
		{"workflow": policyDoc["workflow"], "required_checks": policyDoc["required_checks"]},
		{"workflow": ".github/workflows/installers.yaml", "required_checks": []string{"install.sh (darwin-arm64)"}},
	}
	delete(policyDoc, "workflow")
	delete(policyDoc, "required_checks")
	twoWorkflows, err := json.MarshalIndent(policyDoc, "", "  ")
	if err != nil {
		t.Fatalf("marshal policy: %v", err)
	}
	h.advanceOriginTarget(".github/delivery-policy.json", string(twoWorkflows)+"\n")
	h.runGit(h.topicWT, "fetch", "origin", h.target)
	h.runGit(h.topicWT, "merge", "--no-edit", "origin/"+h.target)

	h.writeMockFile("branch_rules.json", `[[{"type": "required_status_checks", "parameters": {"required_status_checks": [
		{"context": "quality-gate"}, {"context": "install.sh (darwin-arm64)"}]}}]]`)
	h.writeMockFile("extra_workflow_runs", ".github/workflows/installers.yaml 1803\n")
	h.writeMockFile("jobs_names_1803", "install.sh (darwin-arm64)\n")
	h.writeMockFile("jobs_fail_1803", "")

	newBytes := []byte("two workflows\n")
	if err := os.WriteFile(filepath.Join(h.topicWT, "docs", "design.md"), newBytes, 0o644); err != nil {
		t.Fatalf("write design.md: %v", err)
	}
	h.runGit(h.topicWT, "add", "--", "docs/design.md")
	manifestPath := h.writeManifest("delivery.json", []map[string]any{{"path": "docs/design.md", "sha256": sha256Bytes(newBytes)}}, nil)
	h.resetCounters()

	publish := func(pinned *int) (PublishSummary, error) {
		return NewDeliverer(h.topicWT, nil).Publish(context.Background(), PublishOptions{
			ManifestPath:           manifestPath,
			ExplicitPrNumber:       pinned,
			StateDirectoryOverride: h.stateDir,
			InitialWorkDir:         h.topicWT,
		})
	}

	// ci.yaml passes and installers.yaml fails: not Ready.
	if pub, err := publish(nil); err == nil || !strings.Contains(err.Error(), "ChecksFailed") {
		t.Fatalf("expected ChecksFailed while installers.yaml fails, got %+v (%v)", pub, err)
	}

	if err := os.Remove(filepath.Join(h.mockStateDir, "jobs_fail_1803")); err != nil {
		t.Fatalf("clear installer failure: %v", err)
	}

	pr656 := 656
	pub, err := publish(&pr656)
	if err != nil {
		t.Fatalf("publish with both workflows passing failed: %v", err)
	}

	wantRuns := []CertifiedWorkflowRun{
		{RunID: 1802, RunAttempt: 1, Workflow: ".github/workflows/ci.yaml"},
		{RunID: 1803, RunAttempt: 1, Workflow: ".github/workflows/installers.yaml"},
	}
	if !reflect.DeepEqual(pub.WorkflowRuns, wantRuns) || pub.WorkflowRunID != 1802 {
		t.Fatalf("expected both workflow runs certified, got %+v", pub)
	}

	recRaw, err := os.ReadFile(pub.RecordPath)
	if err != nil {
		t.Fatalf("read receipt: %v", err)
	}
	var rec DeliveryReceipt
	if err := json.Unmarshal(recRaw, &rec); err != nil {
		t.Fatalf("receipt does not load: %v", err)
	}
	if !reflect.DeepEqual(rec.CiRuns, wantRuns) || rec.CiRunID != 1802 || rec.CiWorkflow != ".github/workflows/ci.yaml" {
		t.Fatalf("receipt does not record every run: %s", recRaw)
	}
}
