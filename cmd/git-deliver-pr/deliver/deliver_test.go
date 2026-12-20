// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain runs the test binary as a fake when a test installs a copy of it as gh, fake-ssh, or git-close-branch, so
// the tests run the same on macOS, Linux, and Windows without shell scripts.
func TestMain(m *testing.M) {

	if dir := os.Getenv("GIT_DELIVER_PR_FAKE_DIR"); dir != "" {
		switch strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe") {
		case "gh":
			os.Exit(fakeGH(dir, os.Args[1:]))
		case "fake-ssh":
			os.Exit(fakeSSH(os.Args[1:]))
		case "git-close-branch":
			os.Exit(fakeCloseBranch(dir, os.Args[1:]))
		}
	}

	os.Exit(m.Run())
}

// region TESTS

// TestFinish runs finish against a real origin, served by fake-ssh under a GitHub address, with gh and
// git close-branch faked. It checks refusal, partial writes and recovery before closing a merged branch.
func TestFinish(t *testing.T) {

	root := t.TempDir()
	answers := filepath.Join(root, "answers")
	bin := filepath.Join(root, "bin")
	origin := filepath.Join(root, "origin.git")
	clone := filepath.Join(root, "example")
	topic := filepath.Join(root, "example.7-topic")
	for _, dir := range []string{answers, bin, clone} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	installFake(t, bin, "gh")
	ssh := installFake(t, bin, "fake-ssh")
	installFake(t, bin, "git-close-branch")

	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GIT_DELIVER_PR_FAKE_DIR", answers)
	t.Setenv("GIT_DELIVER_PR_FAKE_ORIGIN", origin)
	t.Setenv("GIT_SSH_COMMAND", fmt.Sprintf("%q", filepath.ToSlash(ssh)))
	t.Setenv("GIT_SSH_VARIANT", "simple")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, who := range []string{"GIT_AUTHOR", "GIT_COMMITTER"} {
		t.Setenv(who+"_NAME", "Test Owner")
		t.Setenv(who+"_EMAIL", "owner@example.com")
	}

	runGit(t, root, "init", "--quiet", "--bare", "--initial-branch=develop", origin)
	runGit(t, clone, "init", "--quiet", "--initial-branch=develop")
	runGit(t, clone, "remote", "add", "origin", "git@github.com:NobleFactor/example.git")
	writeFile(t, clone, "README.md", "example\n")
	runGit(t, clone, "add", "README.md")
	runGit(t, clone, "commit", "--quiet", "-m", "docs: start")
	runGit(t, clone, "push", "--quiet", "origin", "develop")

	runGit(t, clone, "worktree", "add", "--quiet", "-b", "fix/7-topic", topic)
	writeFile(t, topic, "change.txt", "change\n")
	runGit(t, topic, "add", "change.txt")
	runGit(t, topic, "commit", "--quiet", "-m", "fix: the change")
	runGit(t, topic, "push", "--quiet", "origin", "fix/7-topic")
	head := runGit(t, topic, "rev-parse", "HEAD")

	// The squash merge GitHub makes, with the sign-off lines we add when we complete it.
	runGit(t, clone, "merge", "--quiet", "--squash", "fix/7-topic")
	runGit(t, clone, "commit", "--quiet", "-m", "fix: the change (#7)",
		"-m", "Signed-off-by: Test Owner <owner@example.com>\nAssisted-by: Claude Code (claude-opus-5-5)")
	runGit(t, clone, "push", "--quiet", "origin", "develop")
	merged := runGit(t, clone, "rev-parse", "HEAD")

	pullRequest := func(state string) string {
		return fmt.Sprintf(`{"number":7,"state":%q,"url":"https://github.com/NobleFactor/example/pull/7",`+
			`"headRefName":"fix/7-topic","baseRefName":"develop","headRefOid":%q,`+
			`"mergedAt":"2026-12-10T20:00:00Z","mergeCommit":{"oid":%q}}`, state, head, merged)
	}

	d := NewDeliverer(topic, nil)
	writeFile(t, answers, "pr.json", pullRequest("OPEN"))
	if _, err := d.Finish(context.Background(), FinishOptions{PrNumber: 7}); refusalID(err) != "NotMerged" {
		t.Fatalf("finish on an open pull request: want NotMerged, got %v", err)
	}

	writeFile(t, answers, "pr.json", pullRequest("MERGED"))
	writeFile(t, answers, "times.json", `{"createdAt":"2026-12-10T18:00:00Z","mergedAt":"2026-12-10T20:00:00Z",`+
		`"commits":[{"committedDate":"2026-12-10T17:00:00Z"}]}`)
	const project = `{"id":"PROJECT","title":"Schedule: example"}`
	const noStatus = `{"id":"NO_STATUS","title":"Schedule: other"}`
	writeProjects := func(first, next string) {
		writeFile(t, answers, "projects.json", `{"data":{"repositoryOwner":{"projectsV2":{`+
			`"pageInfo":{"hasNextPage":true,"endCursor":"-next"},"nodes":[`+
			`{"id":"SCENARIO","title":"Scenario: example"},{"id":"BACKLOG","title":"Backlog: example"},`+
			`{"id":"TRIAGE","title":"Triage: example"},{"id":"NO_WORKTREE","title":"Schedule: example archive"},`+
			first+`]}}}}`)
		writeFile(t, answers, "projects-next.json", `{"data":{"repositoryOwner":{"projectsV2":{`+
			`"pageInfo":{"hasNextPage":false},"nodes":[`+next+`]}}}}`)
	}
	writeProjects(noStatus, project)
	writeFile(t, answers, "fields-PROJECT.json", `{"data":{"node":{"fields":{`+
		`"pageInfo":{"hasNextPage":true,"endCursor":"-more"},"nodes":[`+
		`{"id":"STATUS","name":"Status","dataType":"SINGLE_SELECT","options":[`+
		`{"id":"PROGRESS","name":"In progress"},{"id":"CLOSED","name":"Closed"}]}]}}}}`)
	writeFile(t, answers, "fields-PROJECT-more.json", `{"data":{"node":{"fields":{"pageInfo":{"hasNextPage":false},`+
		`"nodes":[{"id":"WORKTREE","name":"Worktree","dataType":"TEXT"}]}}}}`)
	writeFile(t, answers, "fields-NO_WORKTREE.json", `{"data":{"node":{"fields":{"pageInfo":{"hasNextPage":false},`+
		`"nodes":[{"id":"LEGACY_STATUS","name":"Status","dataType":"SINGLE_SELECT","options":[]}]}}}}`)
	writeFile(t, answers, "fields-NO_STATUS.json", `{"data":{"node":{"fields":{"pageInfo":{"hasNextPage":false},`+
		`"nodes":[{"id":"ALT_WORKTREE","name":"Worktree","dataType":"TEXT"}]}}}}`)
	writeFile(t, answers, "items-PROJECT.json", `{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false},`+
		`"nodes":[{"id":"ITEM","content":{"number":6,"state":"CLOSED","repository":{"nameWithOwner":"NobleFactor/example"}},`+
		`"status":{"name":"In progress"},"worktree":{"text":"https://github.com/NobleFactor/example/tree/fix/7-topic"}},`+
		`{"id":"OTHER","content":{"number":8,"state":"OPEN","repository":{"nameWithOwner":"NobleFactor/example"}},`+
		`"status":{"name":"Open"},"worktree":{"text":"https://github.com/NobleFactor/example/tree/fix/8-other"}}]}}}}`)
	writeFile(t, answers, "items-NO_STATUS.json", `{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false},`+
		`"nodes":[{"id":"NO_STATUS_ITEM","content":{"number":9,"state":"OPEN","repository":{"nameWithOwner":"NobleFactor/example"}},`+
		`"worktree":{"text":"https://github.com/NobleFactor/example/tree/fix/9-other"}}]}}}}`)

	ctx := context.Background()
	branchLink := "https://github.com/NobleFactor/example/tree/fix/7-topic"
	rows, err := d.gh.FindStepRows(ctx, "NobleFactor", "Schedule: example", branchLink)
	if err != nil || len(rows) != 1 || rows[0].ProjectID != "PROJECT" {
		t.Fatalf("explicit schedule lookup: got %+v, %v", rows, err)
	}
	calls := readFile(t, answers, "gh.log")
	if strings.Count(calls, `"search":"Schedule: example"`) != 2 ||
		!strings.Contains(calls, "query: $search") {
		t.Fatal("both pages of a named lookup must search for the requested project title")
	}
	if strings.Contains(calls, `"id":"NO_WORKTREE"`) || strings.Contains(calls, `"id":"NO_STATUS"`) {
		t.Fatal("explicit lookup read an unselected schedule")
	}
	otherLink := "https://github.com/NobleFactor/example/tree/fix/9-other"
	rows, err = d.gh.FindStepRows(ctx, "NobleFactor", "Schedule: other", otherLink)
	if err != nil || len(rows) != 1 || rows[0].WorktreeField != "ALT_WORKTREE" || rows[0].StatusFieldID != "" {
		t.Fatalf("lookup without Status: got %+v, %v", rows, err)
	}
	if err := d.gh.SetStepRow(ctx, rows[0], "In progress", otherLink); refusalID(err) != "ScheduleOptionMissing" {
		t.Errorf("set absent Status: want ScheduleOptionMissing, got %v", err)
	}

	// The first page matches issue 6. The second page contains two more linked issues, in processing order.
	writeProjects(project, `{"id":"SECOND","title":"Schedule: second"}`)
	writeFile(t, answers, "items-SECOND.json", `{"data":{"node":{"items":{"pageInfo":{"hasNextPage":false},"nodes":[`+
		`{"id":"REFUSED","content":{"number":9,"state":"OPEN","repository":{"nameWithOwner":"NobleFactor/example"}},`+
		`"worktree":{"text":"`+branchLink+`"}},`+
		`{"id":"LATER","content":{"number":10,"state":"OPEN","repository":{"nameWithOwner":"NobleFactor/example"}},`+
		`"worktree":{"text":"`+branchLink+`"}}]}}}}`)
	failedFinish := func(t *testing.T, want string) string {
		t.Helper()
		writeFile(t, answers, "gh.log", "")
		if _, err := d.Finish(ctx, FinishOptions{PrNumber: 7}); refusalID(err) != want {
			t.Fatalf("finish: want %s, got %v", want, err)
		}
		if got := runGit(t, clone, "ls-remote", "origin", "refs/heads/fix/7-topic"); got != head+"\trefs/heads/fix/7-topic" {
			t.Fatalf("finish changed the remote branch: %q", got)
		}
		if got := runGit(t, topic, "symbolic-ref", "HEAD"); got != "refs/heads/fix/7-topic" {
			t.Fatalf("finish changed the worktree branch: %s", got)
		}
		if got := runGit(t, topic, "rev-parse", "--verify", "HEAD"); got != head {
			t.Fatalf("finish changed the local branch head: %s", got)
		}
		if _, err := os.Stat(filepath.Join(answers, "close-branch.log")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("finish should have kept the local branch and worktree: %v", err)
		}
		return readFile(t, answers, "gh.log")
	}

	// A failed lookup on page two leaves only the timing comment.
	writeFile(t, answers, "fields-SECOND.json", `{"errors":[{"message":"board unavailable"}]}`)
	calls = failedFinish(t, "GitHubGraphQLError")
	if !strings.Contains(calls, `"hasStatus":true,"id":"PROJECT"`) {
		t.Fatal("finish did not load the first board's rows")
	}
	if strings.Count(calls, "api -X ") != 1 || !strings.Contains(calls, "api -X POST repos/NobleFactor/example/issues/7/comments") ||
		!strings.Contains(calls, "| Open to merge | 3 |") || strings.Contains(calls, "issue comment ") ||
		strings.Contains(calls, "updateProjectV2ItemFieldValue") {
		t.Fatalf("a failed lookup should write only the PR timing comment:\n%s", calls)
	}
	// Once the second board can be read, a missing Status stops writes at its first linked issue.
	writeFile(t, answers, "fields-SECOND.json", readFile(t, answers, "fields-NO_STATUS.json"))
	calls = failedFinish(t, "ScheduleOptionMissing")
	if strings.Contains(calls, "api -X ") || strings.Count(calls, "issue comment ") != 2 ||
		!strings.Contains(calls, "issue comment 6 --repo") || !strings.Contains(calls, "issue comment 9 --repo") ||
		strings.Count(calls, "Merged in #7 as `"+merged[:7]+"` on 2026-12-10 (UTC).") != 2 {
		t.Fatalf("expected only the first and refused issues' merge comments:\n%s", calls)
	}
	if strings.Count(calls, "updateProjectV2ItemFieldValue(") != 2 || strings.Count(calls, `"i":"ITEM"`) != 2 ||
		!strings.Contains(calls, `"f":"STATUS"`) || !strings.Contains(calls, `"o":"CLOSED"`) ||
		!strings.Contains(calls, `"f":"WORKTREE"`) || !strings.Contains(calls, `"v":"https://github.com/NobleFactor/example/pull/7"`) {
		t.Fatalf("only the earlier row should have its Status and Worktree updated:\n%s", calls)
	}

	// On retry GitHub returns the earlier row's saved values and the repaired second board's Status option.
	earlierRows := strings.ReplaceAll(readFile(t, answers, "items-PROJECT.json"), branchLink, "https://github.com/NobleFactor/example/pull/7")
	writeFile(t, answers, "items-PROJECT.json", strings.ReplaceAll(earlierRows, `"name":"In progress"`, `"name":"Closed"`))
	writeFile(t, answers, "fields-SECOND.json", readFile(t, answers, "fields-PROJECT.json"))
	writeFile(t, answers, "fields-SECOND-more.json", readFile(t, answers, "fields-PROJECT-more.json"))
	writeFile(t, answers, "gh.log", "")
	summary, err := d.Finish(ctx, FinishOptions{PrNumber: 7})
	if err != nil {
		t.Fatalf("finish: %v", err)
	}

	if summary.MergeCommit != merged || len(summary.Steps) != 3 || summary.Steps[0].Step != 6 ||
		summary.Steps[0].Status != "Closed" || summary.Steps[1].Step != 9 || summary.Steps[2].Step != 10 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	calls = readFile(t, answers, "gh.log")
	for _, want := range []string{
		"issue comment 10 --repo",
		"Merged in #7 as `" + merged[:7] + "` on 2026-12-10 (UTC).",
		`"id":"NO_WORKTREE"`,
		`"after":"-next"`,
		`"after":"-more"`,
		`"f":"STATUS"`,
		`"f":"WORKTREE"`,
		`"o":"PROGRESS"`,
		`"v":"https://github.com/NobleFactor/example/pull/7"`,
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("gh was not asked for %q; its calls:\n%s", want, calls)
		}
	}

	if strings.Contains(calls, "api -X ") || strings.Count(calls, "issue comment ") != 1 ||
		strings.Count(calls, "updateProjectV2ItemFieldValue(") != 4 || strings.Count(calls, `"i":"REFUSED"`) != 2 ||
		strings.Count(calls, `"i":"LATER"`) != 2 {
		t.Errorf("retry should write only the remaining comment and the two pending rows:\n%s", calls)
	}

	if got := readFile(t, answers, "close-branch.log"); !strings.Contains(got, "--local-only --branch fix/7-topic --target develop") {
		t.Errorf("git close-branch ran with %q", got)
	}

	if got := runGit(t, clone, "ls-remote", "origin", "refs/heads/fix/7-topic"); got != "" {
		t.Errorf("origin still has the branch: %s", got)
	}

	if err := (&GitClient{dir: clone}).ConfirmSignOffLines(context.Background(), head); refusalID(err) != "TrailersMissing" {
		t.Errorf("a commit without the sign-off lines: want TrailersMissing, got %v", err)
	}
}

// TestConfirmSignOffLines reads the sign-off lines above the block GitHub adds to a squash merge, and nowhere else.
func TestConfirmSignOffLines(t *testing.T) {

	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, who := range []string{"GIT_AUTHOR", "GIT_COMMITTER"} {
		t.Setenv(who+"_NAME", "Test Owner")
		t.Setenv(who+"_EMAIL", "owner@example.com")
	}

	dir := t.TempDir()
	runGit(t, dir, "init", "--quiet")

	const (
		body     = "Subject (#7)\n\nWhat changes.\n\n---\n\nWritten with AI assistance.\n\n"
		signOff  = "Signed-off-by: Test Owner <owner@example.com>\nAssisted-by: Claude Code (claude-opus-5-5)\n"
		coAuthor = "Co-authored-by: Test Owner <owner@example.org>\n"
	)
	for _, tc := range []struct {
		name, message, want string
	}{
		{"the sign-off lines last", body + signOff, ""},
		{"GitHub's block below them, after a line of dashes", body + signOff + "\n---------\n\n" + coAuthor, ""},
		{"GitHub's block below them, without the dashes", body + signOff + "\n" + coAuthor + coAuthor, ""},
		{"a Co-authored-by line in the sign-off paragraph", body + signOff + coAuthor, ""},
		{"GitHub's block and no sign-off lines", body + "---------\n\n" + coAuthor, "TrailersMissing"},
		{"GitHub's block below Signed-off-by alone",
			body + "Signed-off-by: Test Owner <owner@example.com>\n\n---------\n\n" + coAuthor, "TrailersMissing"},
		{"another paragraph below them", body + signOff + "\nA closing remark.\n", "TrailersMissing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runGit(t, dir, "commit", "--quiet", "--allow-empty", "--cleanup=verbatim", "--message", tc.message)
			err := (&GitClient{dir: dir}).ConfirmSignOffLines(context.Background(), runGit(t, dir, "rev-parse", "HEAD"))
			if got := refusalID(err); got != tc.want {
				t.Errorf("want refusal %q, got %q: %v", tc.want, got, err)
			}
		})
	}
}

// TestParseGitHubRepository reads owner/repo from the remote URLs GitHub hands out, and refuses others.
func TestParseGitHubRepository(t *testing.T) {

	for url, want := range map[string]string{
		"git@github.com:NobleFactor/noblefactor-engprod.git":       "NobleFactor/noblefactor-engprod",
		"https://github.com/NobleFactor/noblefactor-engprod.git":   "NobleFactor/noblefactor-engprod",
		"https://github.com/NobleFactor/noblefactor-engprod":       "NobleFactor/noblefactor-engprod",
		"ssh://git@github.com/NobleFactor/noblefactor-engprod.git": "NobleFactor/noblefactor-engprod",
		"https://gitlab.com/NobleFactor/noblefactor-engprod.git":   "",
	} {
		got, err := parseGitHubRepository(url)
		if got != want || (want == "") != (err != nil) {
			t.Errorf("parseGitHubRepository(%q) = %q, %v; want %q", url, got, err, want)
		}
	}
}

// TestParseCommentEntries reads the pages gh api --paginate --slurp writes and a flat array, and skips null bodies.
func TestParseCommentEntries(t *testing.T) {

	got, err := parseCommentEntries([]byte(`[[{"id":1,"body":"a"}],[{"id":2,"body":"b"},{"id":3,"body":null}]]`))
	if err != nil || len(got) != 2 || got[0] != (CommentEntry{ID: "1", Body: "a"}) || got[1] != (CommentEntry{ID: "2", Body: "b"}) {
		t.Errorf("pages: got %+v, %v", got, err)
	}

	got, err = parseCommentEntries([]byte(`[{"id":"x","body":"c"}]`))
	if err != nil || len(got) != 1 || got[0] != (CommentEntry{ID: "x", Body: "c"}) {
		t.Errorf("flat array: got %+v, %v", got, err)
	}

	if _, err := parseCommentEntries([]byte(`{`)); refusalID(err) != "GitHubInvalidResponse" {
		t.Errorf("malformed: got %v", err)
	}
}

// TestFormatRoundedHours rounds to a tenth of an hour and drops a trailing .0.
func TestFormatRoundedHours(t *testing.T) {

	for hours, want := range map[float64]string{0: "0", -0.01: "0", 1.25: "1.3", 2: "2", 26.04: "26"} {
		if got := formatRoundedHours(hours); got != want {
			t.Errorf("formatRoundedHours(%v) = %q; want %q", hours, got, want)
		}
	}
}

// TestCheckGraphQLErrors refuses a GraphQL response that carries errors or is not JSON.
func TestCheckGraphQLErrors(t *testing.T) {

	for raw, want := range map[string]string{
		`{"data":{}}`:                  "",
		`{"errors":[{"message":"x"}]}`: "GitHubGraphQLError",
		`not json`:                     "GitHubInvalidResponse",
	} {
		if got := refusalID(checkGraphQLErrors([]byte(raw), "testing")); got != want {
			t.Errorf("checkGraphQLErrors(%s) = %q; want %q", raw, got, want)
		}
	}
}

// TestValidateCommandLine accepts finish and version, and refuses the rest with the usage exit code.
func TestValidateCommandLine(t *testing.T) {

	for _, tc := range []struct {
		args []string
		want int
	}{
		{nil, ExitUsage},
		{[]string{"publish"}, ExitUsage},
		{[]string{"finish", "--pr", "1", "--pr", "2"}, ExitUsage},
		{[]string{"finish", "--pr", "7"}, ExitOK},
		{[]string{"version"}, ExitOK},
	} {
		root := NewRootCmd()
		root.SetErr(io.Discard)
		if got := ExitCode(ValidateCommandLine(root, tc.args)); got != tc.want {
			t.Errorf("ValidateCommandLine(%q) exits %d; want %d", tc.args, got, tc.want)
		}
	}
}

// TestParsePositivePrFlag accepts a positive number and refuses anything else with the usage exit code.
func TestParsePositivePrFlag(t *testing.T) {

	if n, err := parsePositivePrFlag("683"); n != 683 || err != nil {
		t.Errorf("parsePositivePrFlag(683) = %d, %v", n, err)
	}

	for _, raw := range []string{"", "0", "-1", "07", "7a"} {
		if _, err := parsePositivePrFlag(raw); ExitCode(err) != ExitUsage {
			t.Errorf("parsePositivePrFlag(%q) = %v; want a usage error", raw, err)
		}
	}
}

// endregion

// region FAKES

// fakeGH serves fixture responses from dir. It saves posted comments by issue or pull request number and returns
// those comments on later reads. It logs each call and the contents of any --input or --body-file file to dir/gh.log.
func fakeGH(dir string, args []string) int {

	var request struct {
		Query     string
		Variables struct {
			ID        string
			After     string
			HasStatus bool
		}
	}
	call := strings.Join(args, " ")
	var payload []byte
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--input" || args[i] == "--body-file" {
			content, err := os.ReadFile(args[i+1])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			payload = content
			if strings.HasPrefix(call, "api graphql ") {
				if err := json.Unmarshal(content, &request); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return 1
				}
			}
			call += "\n" + string(content)
		}
	}

	if err := appendTo(filepath.Join(dir, "gh.log"), call+"\n"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	answer := ""
	switch {
	case strings.HasPrefix(call, "pr view") && strings.Contains(call, "createdAt"):
		answer = "times.json"
	case strings.HasPrefix(call, "pr view"):
		answer = "pr.json"
	case strings.Contains(call, "--slurp"):
		issue := filepath.Base(filepath.Dir(args[1]))
		comments, err := os.ReadFile(filepath.Join(dir, "comments-"+issue))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("[[%s]]\n", strings.ReplaceAll(strings.TrimSpace(string(comments)), "\n", ","))
		return 0
	case strings.HasPrefix(call, "api -X POST "), strings.HasPrefix(call, "issue comment "):
		issue := args[2]
		if args[0] == "api" {
			issue = filepath.Base(filepath.Dir(args[3]))
		} else {
			payload, _ = json.Marshal(map[string]string{"body": string(payload)})
		}
		if err := appendTo(filepath.Join(dir, "comments-"+issue), string(payload)+"\n"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	case (strings.Contains(request.Query, "projectsV2(") || strings.Contains(request.Query, "fields(")) &&
		(!strings.Contains(request.Query, "pageInfo") || !strings.Contains(request.Query, "after: $after")):
		fmt.Fprintln(os.Stderr, "project and field searches must request and consume page cursors")
		return 1
	case strings.Contains(request.Query, "field(name:"):
		fmt.Fprintln(os.Stderr, "could not resolve Worktree on a project without that field")
		return 1
	case strings.Contains(request.Query, "projectsV2("):
		if strings.Contains(request.Query, "fields(") {
			fmt.Fprintln(os.Stderr, "unexpected field lookup during project discovery")
			return 1
		}
		answer = "projects" + request.Variables.After + ".json"
	case strings.Contains(request.Query, "fields("):
		answer = "fields-" + request.Variables.ID + request.Variables.After + ".json"
	case strings.Contains(request.Query, "items("):
		if request.Variables.ID == "NO_STATUS" && (request.Variables.HasStatus ||
			!strings.Contains(request.Query, "@include(if: $hasStatus)")) {
			fmt.Fprintln(os.Stderr, "could not resolve Status on the schedule without that field")
			return 1
		}
		answer = "items-" + request.Variables.ID + request.Variables.After + ".json"
	case strings.Contains(call, "updateProjectV2ItemFieldValue"):
		fmt.Println(`{"data":{"updateProjectV2ItemFieldValue":{"projectV2Item":{"id":"ITEM"}}}}`)
		return 0
	default:
		return 0
	}

	content, err := os.ReadFile(filepath.Join(dir, answer))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	_, _ = os.Stdout.Write(content)
	return 0
}

// fakeSSH stands in for ssh to github.com: it runs the git upload-pack or receive-pack that git asks for against the
// local repository GIT_DELIVER_PR_FAKE_ORIGIN names.
func fakeSSH(args []string) int {

	if len(args) == 0 {
		return 1
	}

	service := ""
	switch remote := args[len(args)-1]; {
	case strings.Contains(remote, "git-upload-pack"):
		service = "upload-pack"
	case strings.Contains(remote, "git-receive-pack"):
		service = "receive-pack"
	default:
		return 1
	}

	cmd := exec.Command("git", service, os.Getenv("GIT_DELIVER_PR_FAKE_ORIGIN"))
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return 1
	}

	return 0
}

// fakeCloseBranch stands in for git close-branch: it appends its arguments to dir/close-branch.log.
func fakeCloseBranch(dir string, args []string) int {

	if err := appendTo(filepath.Join(dir, "close-branch.log"), strings.Join(args, " ")+"\n"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	return 0
}

// endregion

// region HELPERS

// appendTo appends text to the file at path, creating the file.
func appendTo(path, text string) error {

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	if _, err := f.WriteString(text); err != nil {
		_ = f.Close()
		return err
	}

	return f.Close()
}

// installFake puts a copy of the test binary in bin under name, with .exe on Windows, and returns its path.
func installFake(t *testing.T, bin, name string) string {

	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	path := filepath.Join(bin, name)
	if err := os.Link(exe, path); err == nil {
		return path
	}

	content, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("read the test binary: %v", err)
	}

	if err := os.WriteFile(path, content, 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	return path
}

// readFile returns the content of dir/name, failing the test when it cannot be read.
func readFile(t *testing.T, dir, name string) string {

	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}

	return string(content)
}

// refusalID returns the identifier of the refusal err carries, or "" when it carries none.
func refusalID(err error) string {

	var ref *refusalError
	if errors.As(err, &ref) {
		return ref.ID
	}

	return ""
}

// runGit runs git in dir and returns its trimmed output, failing the test when git fails.
func runGit(t *testing.T, dir string, args ...string) string {

	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}

	return strings.TrimSpace(string(out))
}

// writeFile writes content to dir/name, failing the test when it cannot be written.
func writeFile(t *testing.T, dir, name, content string) {

	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// endregion
