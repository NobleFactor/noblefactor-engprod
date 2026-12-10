// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	timeBeginMarker = "<!-- pr-script:time:begin -->"
	timeEndMarker   = "<!-- pr-script:time:end -->"
)

var (
	reTimeShaMarker = regexp.MustCompile(`^<!-- pr-script:time:sha256=([0-9a-f]{64}) -->$`)
	reTimeHeading   = regexp.MustCompile(`(?m)^## Time$`)
)

// PullRequestView represents PR metadata returned by gh pr view / gh pr list.
type PullRequestView struct {
	Number                   int               // pull request number
	State                    string            // OPEN, MERGED, or CLOSED
	URL                      string            // canonical HTML URL
	HeadRefName              string            // topic branch name
	BaseRefName              string            // target branch name
	IsCrossRepository        bool              // true for fork PRs
	HeadRepoOwner            string            // head repository owner login
	HeadRepoName             string            // head repository name
	HeadRefOID               string            // head commit SHA
	Mergeable                string            // MERGEABLE, CONFLICTING, UNKNOWN
	MergeStateStatus         string            // CLEAN, BLOCKED, BEHIND, etc.
	ReviewDecision           string            // APPROVED, REVIEW_REQUIRED, CHANGES_REQUESTED, or empty
	Body                     string            // PR description body
	ClosingReferencesPresent bool              // true when closingIssuesReferences arrived as a JSON array
	ClosingReferences        []ClosingIssueRef // effective GitHub closing issue references
	CreatedAt                string            // PR creation timestamp
	MergedAt                 string            // PR merge timestamp
	MergeCommitOID           string            // landed merge commit SHA
	FirstCommitCommittedDate string            // earliest commit timestamp on PR
}

// ReviewThreadSummary reports review thread resolution state for a PR.
type ReviewThreadSummary struct {
	HasNextPage     bool // true if pagination exceeded 100 threads
	UnresolvedCount int  // count of unresolved review threads
}

// StepRow describes an issue's row on a GitHub Schedule project.
type StepRow struct {
	ProjectID     string            // ProjectV2 node ID
	ProjectTitle  string            // ProjectV2 title the row was found on
	ItemID        string            // ProjectV2Item node ID
	StatusFieldID string            // Status single-select field ID
	WorktreeField string            // Worktree text field ID
	StatusOptions map[string]string // option name -> option ID
	Status        string            // current Status value
	Worktree      string            // current Worktree link value
}

// CommentEntry holds one GitHub issue/PR comment ID and body.
type CommentEntry struct {
	ID   string // numeric comment ID string
	Body string // comment markdown body
}

// GitHubClient wraps GitHub CLI (gh) calls with zero shell interpolation and context deadline enforcement.
type GitHubClient struct {
	dir string // working directory for gh invocations
}

// region EXPORTED METHODS

// region State management

// SetWorkDir updates the working directory used for subsequent gh calls.
//
// Parameters:
//   - dir: working directory path.
func (c *GitHubClient) SetWorkDir(dir string) {

	c.dir = dir
}

// endregion

// region Behaviors

// Fallible actions

// CloseIssue closes an issue on GitHub with reason completed.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - issue: issue number.
//
// Returns:
//   - error: non-nil on gh failure.
func (c *GitHubClient) CloseIssue(ctx context.Context, repo string, issue int) error {

	_, err := runCommand(ctx, c.dir, fmt.Sprintf("Closing #%d", issue), false,
		"gh", "issue", "close", strconv.Itoa(issue), "--repo", repo, "--reason", "completed")
	return err
}

// CommentOnIssue posts a comment on an issue using a temporary --body-file.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - issue: issue number.
//   - body: comment text.
//
// Returns:
//   - error: non-nil on gh failure.
func (c *GitHubClient) CommentOnIssue(ctx context.Context, repo string, issue int, body string) error {

	tmpPath, cleanup, err := writeTempFile("git-deliver-pr-comment", ".md", []byte(body))
	if err != nil {
		return newRefusal("TempFileError", fmt.Sprintf("Cannot create comment temp file: %v", err))
	}
	defer cleanup()

	_, err = runCommand(ctx, c.dir, fmt.Sprintf("Recording merge on #%d", issue), false,
		"gh", "issue", "comment", strconv.Itoa(issue), "--repo", repo, "--body-file", tmpPath)
	return err
}

// ComputeTimeSection computes the noblefactor-ops#188 ## Time markdown table from GitHub PR timestamps.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - number: merged PR number.
//
// Returns:
//   - string: rendered ## Time markdown section.
//   - error: refusal if timestamps are missing or malformed.
func (c *GitHubClient) ComputeTimeSection(ctx context.Context, repo string, number int) (string, error) {

	pr, err := c.ViewPullRequest(ctx, repo, number, "createdAt,mergedAt,commits")
	if err != nil {
		return "", err
	}

	if pr.FirstCommitCommittedDate == "" || pr.CreatedAt == "" || pr.MergedAt == "" {
		return "", newRefusal("TimestampsMissing",
			fmt.Sprintf("PR #%d is missing commit, creation, or merge timestamps; cannot compute ## Time.", number))
	}

	opened, err := time.Parse(time.RFC3339, pr.FirstCommitCommittedDate)
	if err != nil {
		return "", newRefusal("TimestampsMissing", fmt.Sprintf("Invalid committedDate %q: %v", pr.FirstCommitCommittedDate, err))
	}

	submitted, err := time.Parse(time.RFC3339, pr.CreatedAt)
	if err != nil {
		return "", newRefusal("TimestampsMissing", fmt.Sprintf("Invalid createdAt %q: %v", pr.CreatedAt, err))
	}

	merged, err := time.Parse(time.RFC3339, pr.MergedAt)
	if err != nil {
		return "", newRefusal("TimestampsMissing", fmt.Sprintf("Invalid mergedAt %q: %v", pr.MergedAt, err))
	}

	openToSubmit := formatRoundedHours(submitted.Sub(opened).Hours())
	submitToMerge := formatRoundedHours(merged.Sub(submitted).Hours())
	openToMerge := formatRoundedHours(merged.Sub(opened).Hours())

	lines := []string{
		"## Time",
		"",
		"| Milestone | Timestamp (UTC) |",
		"| --- | --- |",
		fmt.Sprintf("| Opened | %s |", formatUTCISO(opened)),
		fmt.Sprintf("| Submitted | %s |", formatUTCISO(submitted)),
		fmt.Sprintf("| Merged | %s |", formatUTCISO(merged)),
		"",
		"| Span | Hours |",
		"| --- | ---: |",
		fmt.Sprintf("| Open to submit | %s |", openToSubmit),
		fmt.Sprintf("| Submit to merge | %s |", submitToMerge),
		fmt.Sprintf("| Open to merge | %s |", openToMerge),
		"",
		"Computed by the algorithm of noblefactor-ops#188 at merge.",
	}

	return strings.Join(lines, "\n"), nil
}

// CreatePullRequest opens a pull request and returns its newly allocated PR number.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - target: base branch name.
//   - branch: head branch name.
//   - title: PR title.
//   - body: rendered PR body.
//
// Returns:
//   - int: created pull request number.
//   - error: refusal if gh pr create fails or returns an unexpected URL.
func (c *GitHubClient) CreatePullRequest(ctx context.Context, repo, target, branch, title, body string) (int, error) {

	tmpPath, cleanup, err := writeTempFile("git-deliver-pr-body", ".md", []byte(body))
	if err != nil {
		return 0, newRefusal("TempFileError", fmt.Sprintf("Cannot create PR body temp file: %v", err))
	}
	defer cleanup()

	res, err := runCommand(ctx, c.dir, "Opening pull request", false,
		"gh", "pr", "create", "--repo", repo, "--base", target, "--head", branch,
		"--title", title, "--body-file", tmpPath)
	if err != nil {
		return 0, err
	}

	createdURL := strings.TrimSpace(string(res.Stdout))
	prefix := fmt.Sprintf("https://github.com/%s/pull/", repo)
	if !strings.HasPrefix(createdURL, prefix) {
		return 0, newRefusal("PullRequestCreateUnexpected",
			fmt.Sprintf("gh pr create returned unexpected URL %q.", createdURL))
	}

	numStr := strings.TrimPrefix(createdURL, prefix)
	if !rePositiveInt.MatchString(numStr) {
		return 0, newRefusal("PullRequestCreateUnexpected",
			fmt.Sprintf("gh pr create returned unexpected PR number in URL %q.", createdURL))
	}

	num, err := strconv.Atoi(numStr)
	if err != nil || num <= 0 {
		return 0, newRefusal("PullRequestCreateUnexpected",
			fmt.Sprintf("gh pr create returned invalid PR number in URL %q.", createdURL))
	}

	return num, nil
}

// GetCommitCheckRuns reads the check runs GitHub reports on a commit, the latest run of each check, every page.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - sha: 40-char commit SHA.
//
// Returns:
//   - []byte: the pages as one JSON array, as `gh api --paginate --slurp` writes them.
//   - error: non-nil on gh api failure.
func (c *GitHubClient) GetCommitCheckRuns(ctx context.Context, repo, sha string) ([]byte, error) {

	endpoint := fmt.Sprintf("repos/%s/commits/%s/check-runs?filter=latest&per_page=100", repo, sha)
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading the check runs on %s@%s", repo, sha), false,
		"gh", "api", "--paginate", "--slurp", endpoint)
	if err != nil {
		return nil, err
	}

	return res.Stdout, nil
}

// GetCommitStatuses reads the commit statuses GitHub reports on a commit, the latest status of each context, every
// page.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - sha: 40-char commit SHA.
//
// Returns:
//   - []byte: the pages as one JSON array, as `gh api --paginate --slurp` writes them.
//   - error: non-nil on gh api failure.
func (c *GitHubClient) GetCommitStatuses(ctx context.Context, repo, sha string) ([]byte, error) {

	endpoint := fmt.Sprintf("repos/%s/commits/%s/status?per_page=100", repo, sha)
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading the commit statuses on %s@%s", repo, sha), false,
		"gh", "api", "--paginate", "--slurp", endpoint)
	if err != nil {
		return nil, err
	}

	return res.Stdout, nil
}

// GetDefaultBranch reads the name of the repository's default branch on GitHub.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//
// Returns:
//   - string: the default branch name.
//   - error: non-nil on gh api failure or a response without a default branch.
func (c *GitHubClient) GetDefaultBranch(ctx context.Context, repo string) (string, error) {

	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading the default branch of %s", repo), false,
		"gh", "api", "repos/"+repo)
	if err != nil {
		return "", err
	}

	var payload struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := json.Unmarshal(res.Stdout, &payload); err != nil || strings.TrimSpace(payload.DefaultBranch) == "" {
		return "", newRefusal("GitHubInvalidResponse", fmt.Sprintf("GitHub did not report a default branch for %s.", repo))
	}

	return payload.DefaultBranch, nil
}

// GetIssueComments reads all comments (ID and body) for an issue or PR from paginated REST output.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - number: issue or PR number.
//
// Returns:
//   - []CommentEntry: all comments on the issue or PR.
//   - error: non-nil on gh api failure or malformed JSON.
func (c *GitHubClient) GetIssueComments(ctx context.Context, repo string, number int) ([]CommentEntry, error) {

	endpoint := fmt.Sprintf("repos/%s/issues/%d/comments", repo, number)
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading #%d comments", number), false,
		"gh", "api", endpoint, "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}

	trimmed := bytes.TrimSpace(res.Stdout)
	if len(trimmed) == 0 {
		return nil, nil
	}

	return parseCommentEntries(trimmed)
}

// GetIssueState returns the current uppercase state (OPEN or CLOSED) of an issue.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - issue: issue number.
//
// Returns:
//   - string: issue state string.
//   - error: non-nil on gh failure.
func (c *GitHubClient) GetIssueState(ctx context.Context, repo string, issue int) (string, error) {

	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading #%d state", issue), false,
		"gh", "issue", "view", strconv.Itoa(issue), "--repo", repo, "--json", "state")
	if err != nil {
		return "", err
	}

	var payload struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(res.Stdout, &payload); err != nil {
		return "", newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid issue view JSON for #%d: %v", issue, err))
	}

	return payload.State, nil
}

// GetRequiredStatusChecks reads the status check contexts that the rulesets active on branch require.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - branch: branch whose active rules are read.
//
// Returns:
//   - []string: sorted unique required check contexts, empty when no active rule requires one.
//   - error: non-nil on gh api failure or an invalid response.
func (c *GitHubClient) GetRequiredStatusChecks(ctx context.Context, repo, branch string) ([]string, error) {

	endpoint := fmt.Sprintf("repos/%s/rules/branches/%s?per_page=100", repo, url.PathEscape(branch))
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading the rules active on %s:%s", repo, branch), false,
		"gh", "api", "--paginate", "--slurp", endpoint)
	if err != nil {
		return nil, err
	}

	return parseRequiredStatusChecks(res.Stdout, repo, branch)
}

// GetReviewThreads queries GitHub GraphQL for review thread resolution state on PR number.
//
// Parameters:
//   - ctx: context carrying the shared readiness deadline.
//   - repo: canonical owner/repo slug.
//   - number: pull request number.
//
// Returns:
//   - ReviewThreadSummary: pagination and unresolved count summary.
//   - error: refusal on GraphQL or transport failure.
func (c *GitHubClient) GetReviewThreads(ctx context.Context, repo string, number int) (ReviewThreadSummary, error) {

	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return ReviewThreadSummary{}, newRefusal("InvalidRepository", fmt.Sprintf("Invalid repository %q.", repo))
	}

	query := `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      reviewThreads(first: 100) {
        pageInfo { hasNextPage }
        nodes { isResolved }
      }
    }
  }
}`
	raw, err := c.graphQL(ctx, fmt.Sprintf("Reading #%d review threads", number), query, map[string]any{
		"owner":  owner,
		"name":   name,
		"number": number,
	})
	if err != nil {
		return ReviewThreadSummary{}, err
	}

	var resp struct {
		Errors []any `json:"errors"`
		Data   struct {
			Repository struct {
				PullRequest struct {
					ReviewThreads *struct {
						PageInfo struct {
							HasNextPage bool `json:"hasNextPage"`
						} `json:"pageInfo"`
						Nodes []struct {
							IsResolved bool `json:"isResolved"`
						} `json:"nodes"`
					} `json:"reviewThreads"`
				} `json:"pullRequest"`
			} `json:"repository"`
		} `json:"data"`
	}

	if err := json.Unmarshal(raw, &resp); err != nil {
		return ReviewThreadSummary{}, newRefusal("ThreadsNotEstablished",
			fmt.Sprintf("Invalid reviewThreads response for #%d: %v", number, err))
	}

	if len(resp.Errors) > 0 || resp.Data.Repository.PullRequest.ReviewThreads == nil {
		return ReviewThreadSummary{}, newRefusal("ThreadsNotEstablished",
			fmt.Sprintf("#%d review threads could not be established from GitHub.", number))
	}

	rt := resp.Data.Repository.PullRequest.ReviewThreads
	unresolved := 0
	for _, node := range rt.Nodes {
		if !node.IsResolved {
			unresolved++
		}
	}

	return ReviewThreadSummary{HasNextPage: rt.PageInfo.HasNextPage, UnresolvedCount: unresolved}, nil
}

// GetStepRow queries GitHub GraphQL for an issue's row on scheduleProject or, when it has none there, its one row on a
// project titled "Schedule: …". The row records the title of the project it was found on.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: owner/repo slug of the repository holding the issue.
//   - scheduleProject: project title to look on first.
//   - issue: issue number.
//
// Returns:
//   - *StepRow: matched row, or nil if the issue has no row on any Schedule project.
//   - error: non-nil on GraphQL error, or a refusal when more than one row could record the issue.
func (c *GitHubClient) GetStepRow(ctx context.Context, repo, scheduleProject string, issue int) (*StepRow, error) {

	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return nil, newRefusal("InvalidRepository", fmt.Sprintf("Invalid repository %q.", repo))
	}

	query := `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      projectItems(first: 20) {
        nodes {
          id
          project {
            id
            title
            fields(first: 50) {
              nodes {
                ... on ProjectV2FieldCommon { id name }
                ... on ProjectV2SingleSelectField {
                  id
                  name
                  options { id name }
                }
              }
            }
          }
          fieldValues(first: 20) {
            nodes {
              ... on ProjectV2ItemFieldSingleSelectValue {
                name
                field { ... on ProjectV2FieldCommon { name } }
              }
              ... on ProjectV2ItemFieldTextValue {
                text
                field { ... on ProjectV2FieldCommon { name } }
              }
            }
          }
        }
      }
    }
  }
}`
	raw, err := c.graphQL(ctx, fmt.Sprintf("Reading %s#%d schedule row", repo, issue), query, map[string]any{
		"owner":  owner,
		"name":   name,
		"number": issue,
	})
	if err != nil {
		return nil, err
	}

	var resp struct {
		Errors []any `json:"errors"`
		Data   struct {
			Repository struct {
				Issue struct {
					ProjectItems struct {
						Nodes []struct {
							ID      string `json:"id"`
							Project struct {
								ID     string `json:"id"`
								Title  string `json:"title"`
								Fields struct {
									Nodes []struct {
										ID      string `json:"id"`
										Name    string `json:"name"`
										Options []struct {
											ID   string `json:"id"`
											Name string `json:"name"`
										} `json:"options"`
									} `json:"nodes"`
								} `json:"fields"`
							} `json:"project"`
							FieldValues struct {
								Nodes []struct {
									Name  string `json:"name"`
									Text  string `json:"text"`
									Field struct {
										Name string `json:"name"`
									} `json:"field"`
								} `json:"nodes"`
							} `json:"fieldValues"`
						} `json:"nodes"`
					} `json:"projectItems"`
				} `json:"issue"`
			} `json:"repository"`
		} `json:"data"`
	}

	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid schedule row GraphQL JSON for #%d: %v", issue, err))
	}

	if len(resp.Errors) > 0 {
		return nil, newRefusal("GitHubGraphQLError", fmt.Sprintf("GraphQL error reading schedule row for #%d.", issue))
	}

	nodes := resp.Data.Repository.Issue.ProjectItems.Nodes
	rows := make([]*StepRow, 0, len(nodes))
	for _, item := range nodes {
		row := &StepRow{
			ProjectID:     item.Project.ID,
			ProjectTitle:  item.Project.Title,
			ItemID:        item.ID,
			StatusOptions: make(map[string]string),
		}

		for _, fld := range item.Project.Fields.Nodes {
			if fld.Name == "Status" {
				row.StatusFieldID = fld.ID
				for _, opt := range fld.Options {
					row.StatusOptions[opt.Name] = opt.ID
				}
			}

			if fld.Name == "Worktree" {
				row.WorktreeField = fld.ID
			}
		}

		for _, fv := range item.FieldValues.Nodes {
			if fv.Field.Name == "Status" {
				row.Status = fv.Name
			}

			if fv.Field.Name == "Worktree" {
				row.Worktree = fv.Text
			}
		}

		rows = append(rows, row)
	}

	return selectScheduleRow(rows, scheduleProject, fmt.Sprintf("%s#%d", repo, issue))
}

// ListPullRequests lists all PRs (any state) for branch in repo.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - branch: head branch name.
//
// Returns:
//   - []PullRequestView: matching pull requests.
//   - error: non-nil on gh failure.
func (c *GitHubClient) ListPullRequests(ctx context.Context, repo, branch string) ([]PullRequestView, error) {

	fields := "number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid"
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Listing PRs for %s", branch), false,
		"gh", "pr", "list", "--repo", repo, "--head", branch, "--state", "all", "--json", fields)
	if err != nil {
		return nil, err
	}

	var rawList []rawPullRequest
	if err := json.Unmarshal(res.Stdout, &rawList); err != nil {
		return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid gh pr list JSON: %v", err))
	}

	out := make([]PullRequestView, 0, len(rawList))
	for _, r := range rawList {
		out = append(out, r.toView())
	}

	return out, nil
}

// SetStepRow updates a Schedule project row's Status and Worktree link when either differs from the desired values.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - scheduleProject: project title for diagnostics.
//   - row: existing step row metadata.
//   - status: desired Status option name.
//   - worktreeLink: desired Worktree URL.
//
// Returns:
//   - error: refusal if fields/options are missing or GraphQL mutation fails.
func (c *GitHubClient) SetStepRow(ctx context.Context, scheduleProject string, row *StepRow, status, worktreeLink string) error {

	if row.Status != status {
		optID, ok := row.StatusOptions[status]
		if !ok || row.StatusFieldID == "" {
			return newRefusal("ScheduleOptionMissing",
				fmt.Sprintf("Schedule project %q lacks Status option %q.", scheduleProject, status))
		}

		mutation := `mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {singleSelectOptionId: $o}}) {
    projectV2Item { id }
  }
}`
		raw, err := c.graphQL(ctx, fmt.Sprintf("Updating schedule Status to %q", status), mutation, map[string]any{
			"p": row.ProjectID,
			"i": row.ItemID,
			"f": row.StatusFieldID,
			"o": optID,
		})
		if err != nil {
			return err
		}

		if err := checkGraphQLErrors(raw, "updating schedule Status"); err != nil {
			return err
		}
	}

	if row.Worktree != worktreeLink {
		if row.WorktreeField == "" {
			return newRefusal("ScheduleFieldMissing",
				fmt.Sprintf("Schedule project %q lacks Worktree field.", scheduleProject))
		}

		mutation := `mutation($p: ID!, $i: ID!, $f: ID!, $v: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {text: $v}}) {
    projectV2Item { id }
  }
}`
		raw, err := c.graphQL(ctx, "Updating schedule Worktree link", mutation, map[string]any{
			"p": row.ProjectID,
			"i": row.ItemID,
			"f": row.WorktreeField,
			"v": worktreeLink,
		})
		if err != nil {
			return err
		}

		if err := checkGraphQLErrors(raw, "updating schedule Worktree"); err != nil {
			return err
		}
	}

	return nil
}

// UpdatePrTimeComment records ## Time in a single command-owned delimited PR comment without ever editing the PR
// description body. Issues zero GitHub writes on an identical retry, refuses tampered or duplicate timing comments,
// and verifies exact readback.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - branch: topic branch name.
//   - target: target branch name.
//   - number: merged PR number.
//   - section: rendered ## Time markdown section.
//   - expectedHeadOID: published 40-char head SHA.
//
// Returns:
//   - error: refusal on duplicate/tampered comment, identity mismatch, API error, or readback mismatch.
func (c *GitHubClient) UpdatePrTimeComment(
	ctx context.Context,
	repo, branch, target string,
	number int,
	section, expectedHeadOID string,
) error {

	normalized := strings.TrimRight(normalizeNewlines(section), "\n")
	innerSha := sha256Text(normalized)
	managedBlock := fmt.Sprintf("%s\n<!-- pr-script:time:sha256=%s -->\n%s\n%s",
		timeBeginMarker, innerSha, normalized, timeEndMarker)
	managedSha := sha256Text(managedBlock)

	comments, err := c.GetIssueComments(ctx, repo, number)
	if err != nil {
		return err
	}

	var matching []CommentEntry
	for _, entry := range comments {
		b := normalizeNewlines(entry.Body)
		if strings.Contains(b, timeBeginMarker) || strings.Contains(b, timeEndMarker) {
			matching = append(matching, entry)
		}
	}

	if len(matching) > 1 {
		return newRefusal("DuplicateTimeComment",
			fmt.Sprintf("PR #%d has %d command-owned timing comments; reconcile duplicates manually.", number, len(matching)))
	}

	targetCommentID := ""
	if len(matching) == 1 {
		existing := strings.TrimRight(normalizeNewlines(matching[0].Body), "\n")
		if err := verifyManagedTimeComment(existing, number); err != nil {
			return err
		}

		if existing == managedBlock {
			return nil
		}

		if !rePositiveInt.MatchString(matching[0].ID) {
			return newRefusal("TimeCommentIdMissing",
				fmt.Sprintf("PR #%d existing timing comment lacks a valid numeric id; cannot update safely.", number))
		}

		targetCommentID = matching[0].ID
	}

	prePR, err := c.ViewPullRequest(ctx, repo, number,
		"number,state,url,headRefName,baseRefName,isCrossRepository,headRepository,headRepositoryOwner,headRefOid")
	if err != nil {
		return err
	}

	if err := VerifyPrIdentity(prePR, repo, branch, target, number, []string{"MERGED"}, expectedHeadOID); err != nil {
		return err
	}

	payloadBytes, err := json.Marshal(map[string]string{"body": managedBlock})
	if err != nil {
		return newRefusal("TimeWriteFailed", fmt.Sprintf("Cannot encode timing comment JSON: %v", err))
	}

	tmpPath, cleanup, err := writeTempFile("git-deliver-pr-time", ".json", payloadBytes)
	if err != nil {
		return newRefusal("TempFileError", fmt.Sprintf("Cannot write timing payload temp file: %v", err))
	}
	defer cleanup()

	if targetCommentID != "" {
		_, err = runCommand(ctx, c.dir, fmt.Sprintf("Updating #%d ## Time comment (%s)", number, targetCommentID), false,
			"gh", "api", "-X", "PATCH", fmt.Sprintf("repos/%s/issues/comments/%s", repo, targetCommentID), "--input", tmpPath)
	} else {
		_, err = runCommand(ctx, c.dir, fmt.Sprintf("Posting #%d ## Time comment", number), false,
			"gh", "api", "-X", "POST", fmt.Sprintf("repos/%s/issues/%d/comments", repo, number), "--input", tmpPath)
	}
	if err != nil {
		return err
	}

	afterComments, err := c.GetIssueComments(ctx, repo, number)
	if err != nil {
		return err
	}

	var afterMatching []CommentEntry
	for _, entry := range afterComments {
		b := normalizeNewlines(entry.Body)
		if strings.Contains(b, timeBeginMarker) || strings.Contains(b, timeEndMarker) {
			afterMatching = append(afterMatching, entry)
		}
	}

	if len(afterMatching) != 1 {
		return newRefusal("TimeReadbackMismatch",
			fmt.Sprintf("PR #%d expected exactly 1 command-owned ## Time comment on readback (found %d).", number, len(afterMatching)))
	}

	readback := strings.TrimRight(normalizeNewlines(afterMatching[0].Body), "\n")
	readbackSha := sha256Text(readback)
	if readbackSha != managedSha || !strings.Contains(readback, timeBeginMarker) || !reTimeHeading.MatchString(readback) {
		return newRefusal("TimeReadbackMismatch",
			fmt.Sprintf("PR #%d ## Time comment did not read back as expected (expected %s, got %s).", number, managedSha, readbackSha))
	}

	return nil
}

// ViewPullRequest invokes gh pr view with the requested JSON field list and parses the response.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: canonical owner/repo slug.
//   - number: pull request number.
//   - fields: comma-separated gh pr view --json field names.
//
// Returns:
//   - PullRequestView: parsed PR metadata.
//   - error: non-nil on gh error or malformed JSON.
func (c *GitHubClient) ViewPullRequest(ctx context.Context, repo string, number int, fields string) (PullRequestView, error) {

	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Viewing PR #%d", number), false,
		"gh", "pr", "view", strconv.Itoa(number), "--repo", repo, "--json", fields)
	if err != nil {
		return PullRequestView{}, err
	}

	var raw rawPullRequest
	if err := json.Unmarshal(res.Stdout, &raw); err != nil {
		return PullRequestView{}, newRefusal("GitHubInvalidResponse",
			fmt.Sprintf("Invalid gh pr view JSON for #%d: %v", number, err))
	}

	return raw.toView(), nil
}

// endregion

// endregion

// region UNEXPORTED METHODS

// region Behaviors

// graphQL executes a GitHub GraphQL request via gh api graphql --input <tempFile>.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - operation: operation description for diagnostics.
//   - query: GraphQL document.
//   - variables: query variables map.
//
// Returns:
//   - []byte: raw JSON response bytes.
//   - error: non-nil on transport or command error.
func (c *GitHubClient) graphQL(ctx context.Context, operation, query string, variables map[string]any) ([]byte, error) {

	body, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
	})
	if err != nil {
		return nil, newRefusal("GraphQLEncodeFailed", fmt.Sprintf("Cannot encode GraphQL payload: %v", err))
	}

	tmpPath, cleanup, err := writeTempFile("git-deliver-pr-gql", ".json", body)
	if err != nil {
		return nil, newRefusal("TempFileError", fmt.Sprintf("Cannot write GraphQL payload file: %v", err))
	}
	defer cleanup()

	res, err := runCommand(ctx, c.dir, operation, false, "gh", "api", "graphql", "--input", tmpPath)
	if err != nil {
		return nil, err
	}

	return res.Stdout, nil
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// VerifyPrIdentity enforces exact same-repository ownership, PR number, branch, target, allowed state, and optional
// head commit SHA.
//
// Parameters:
//   - pr: viewed pull request metadata.
//   - repo: expected owner/repo slug.
//   - branch: expected headRefName.
//   - target: expected baseRefName.
//   - expectedNumber: expected PR number.
//   - allowedStates: permitted PR states (e.g. OPEN or MERGED).
//   - expectedHeadOID: when non-empty, require exact headRefOid match.
//
// Returns:
//   - error: refusal if any identity check fails.
func VerifyPrIdentity(
	pr PullRequestView,
	repo, branch, target string,
	expectedNumber int,
	allowedStates []string,
	expectedHeadOID string,
) error {

	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return newRefusal("InvalidRepository", fmt.Sprintf("Invalid repository %q.", repo))
	}

	if pr.Number != expectedNumber {
		return newRefusal("PullRequestIdentityMismatch",
			fmt.Sprintf("GitHub returned PR #%d, expected #%d.", pr.Number, expectedNumber))
	}

	if pr.IsCrossRepository {
		return newRefusal("PullRequestIdentityMismatch",
			fmt.Sprintf("PR #%d is a cross-repository fork PR; refusing.", expectedNumber))
	}

	if pr.HeadRepoOwner != owner || pr.HeadRepoName != name {
		return newRefusal("PullRequestIdentityMismatch",
			fmt.Sprintf("PR #%d head repository is %s/%s, expected %s.", expectedNumber, pr.HeadRepoOwner, pr.HeadRepoName, repo))
	}

	if pr.HeadRefName != branch || pr.BaseRefName != target {
		return newRefusal("PullRequestIdentityMismatch",
			fmt.Sprintf("PR #%d branches are %s -> %s, expected %s -> %s.",
				expectedNumber, pr.HeadRefName, pr.BaseRefName, branch, target))
	}

	if !hasString(allowedStates, pr.State) {
		return newRefusal("PullRequestStateUnexpected",
			fmt.Sprintf("PR #%d is in state %q, expected one of %s.",
				expectedNumber, pr.State, strings.Join(allowedStates, ", ")))
	}

	if expectedHeadOID != "" && pr.HeadRefOID != expectedHeadOID {
		return newRefusal("PullRequestHeadMismatch",
			fmt.Sprintf("PR #%d headRefOid is %s, expected %s.", expectedNumber, pr.HeadRefOID, expectedHeadOID))
	}

	return nil
}

// endregion

// region SUPPORTING TYPES

type rawPullRequest struct {
	Number            int             `json:"number"`
	State             string          `json:"state"`
	URL               string          `json:"url"`
	HeadRefName       string          `json:"headRefName"`
	BaseRefName       string          `json:"baseRefName"`
	IsCrossRepository *bool           `json:"isCrossRepository"`
	HeadRepository    *rawNamedObject `json:"headRepository"`
	HeadRepoOwner     *rawLoginObject `json:"headRepositoryOwner"`
	HeadRefOID        string          `json:"headRefOid"`
	Mergeable         string          `json:"mergeable"`
	MergeStateStatus  string          `json:"mergeStateStatus"`
	ReviewDecision    string          `json:"reviewDecision"`
	Body              string          `json:"body"`
	ClosingRefsRaw    json.RawMessage `json:"closingIssuesReferences"`
	CreatedAt         string          `json:"createdAt"`
	MergedAt          string          `json:"mergedAt"`
	MergeCommit       *rawOIDObject   `json:"mergeCommit"`
	Commits           []rawPRCommit   `json:"commits"`
}

type rawNamedObject struct {
	Name string `json:"name"`
}

type rawLoginObject struct {
	Login string `json:"login"`
}

type rawOIDObject struct {
	OID string `json:"oid"`
}

type rawPRCommit struct {
	CommittedDate string `json:"committedDate"`
}

type rawClosingRef struct {
	Number     int `json:"number"`
	Repository *struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
}

// toView normalizes rawPullRequest JSON into PullRequestView.
//
// Returns:
//   - PullRequestView: normalized PR view.
func (r rawPullRequest) toView() PullRequestView {

	isCross := true
	if r.IsCrossRepository != nil {
		isCross = *r.IsCrossRepository
	}

	v := PullRequestView{
		Number:            r.Number,
		State:             r.State,
		URL:               r.URL,
		HeadRefName:       r.HeadRefName,
		BaseRefName:       r.BaseRefName,
		IsCrossRepository: isCross,
		HeadRefOID:        r.HeadRefOID,
		Mergeable:         r.Mergeable,
		MergeStateStatus:  r.MergeStateStatus,
		ReviewDecision:    r.ReviewDecision,
		Body:              r.Body,
		CreatedAt:         r.CreatedAt,
		MergedAt:          r.MergedAt,
	}

	if r.HeadRepoOwner != nil {
		v.HeadRepoOwner = r.HeadRepoOwner.Login
	}

	if r.HeadRepository != nil {
		v.HeadRepoName = r.HeadRepository.Name
	}

	if r.MergeCommit != nil {
		v.MergeCommitOID = r.MergeCommit.OID
	}

	if len(r.Commits) > 0 {
		v.FirstCommitCommittedDate = r.Commits[0].CommittedDate
	}

	trimmed := bytes.TrimSpace(r.ClosingRefsRaw)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var parsed []rawClosingRef
		if err := json.Unmarshal(trimmed, &parsed); err == nil {
			v.ClosingReferencesPresent = true
			v.ClosingReferences = make([]ClosingIssueRef, 0, len(parsed))
			for _, item := range parsed {
				if item.Number <= 0 {
					continue
				}
				repoName := ""
				if item.Repository != nil {
					repoName = item.Repository.NameWithOwner
				}
				v.ClosingReferences = append(v.ClosingReferences, ClosingIssueRef{
					Number:     item.Number,
					Repository: repoName,
				})
			}
		}
	}

	return v
}

// endregion

// region HELPER FUNCTIONS

// checkGraphQLErrors inspects raw GraphQL JSON for a non-empty errors array.
//
// Parameters:
//   - raw: raw GraphQL response bytes.
//   - action: description of the mutation.
//
// Returns:
//   - error: refusal if GraphQL returned errors.
func checkGraphQLErrors(raw []byte, action string) error {

	var resp struct {
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid GraphQL response while %s: %v", action, err))
	}

	if len(resp.Errors) > 0 {
		return newRefusal("GitHubGraphQLError", fmt.Sprintf("GitHub GraphQL returned error(s) while %s.", action))
	}

	return nil
}

// formatRoundedHours rounds hours to 1 decimal place away from zero and formats without trailing ".0".
//
// Parameters:
//   - hours: elapsed hours.
//
// Returns:
//   - string: formatted hours text (e.g. "0", "1.5", "2").
func formatRoundedHours(hours float64) string {

	rounded := math.Round(hours*10) / 10
	if rounded == 0 {
		rounded = 0
	}

	s := strconv.FormatFloat(rounded, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

// parseCommentEntries handles both flat JSON arrays and paginated --slurp arrays-of-arrays from gh api.
//
// Parameters:
//   - raw: trimmed JSON bytes.
//
// Returns:
//   - []CommentEntry: flattened comment entries.
//   - error: refusal if JSON is malformed.
func parseCommentEntries(raw []byte) ([]CommentEntry, error) {

	type rawComment struct {
		ID   json.RawMessage `json:"id"`
		Body *string         `json:"body"`
	}

	extractID := func(idRaw json.RawMessage) string {
		s := strings.TrimSpace(string(idRaw))
		s = strings.Trim(s, `"`)
		if s == "null" {
			return ""
		}
		return s
	}

	var nested [][]rawComment
	if err := json.Unmarshal(raw, &nested); err == nil {
		var out []CommentEntry
		for _, page := range nested {
			for _, item := range page {
				if item.Body != nil {
					out = append(out, CommentEntry{ID: extractID(item.ID), Body: *item.Body})
				}
			}
		}
		return out, nil
	}

	var flat []rawComment
	if err := json.Unmarshal(raw, &flat); err != nil {
		return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid comments JSON: %v", err))
	}

	out := make([]CommentEntry, 0, len(flat))
	for _, item := range flat {
		if item.Body != nil {
			out = append(out, CommentEntry{ID: extractID(item.ID), Body: *item.Body})
		}
	}

	return out, nil
}

// parseRequiredStatusChecks reads the required status check contexts from a slurped `rules/branches` response.
//
// Parameters:
//   - raw: `gh api --paginate --slurp` output, an array of pages of rule objects.
//   - repo: owner/repo slug, for refusal text.
//   - branch: branch name, for refusal text.
//
// Returns:
//   - []string: sorted unique contexts from every required_status_checks rule.
//   - error: refusal when the response is not an array of rule pages.
func parseRequiredStatusChecks(raw []byte, repo, branch string) ([]string, error) {

	var pages [][]struct {
		Type       string `json:"type"`
		Parameters struct {
			RequiredStatusChecks []struct {
				Context string `json:"context"`
			} `json:"required_status_checks"`
		} `json:"parameters"`
	}

	if err := json.Unmarshal(raw, &pages); err != nil {
		return nil, newRefusal("GitHubInvalidResponse",
			fmt.Sprintf("Invalid rules JSON for %s:%s: %v", repo, branch, err))
	}

	seen := make(map[string]struct{})
	for _, page := range pages {
		for _, rule := range page {
			if rule.Type != "required_status_checks" {
				continue
			}

			for _, check := range rule.Parameters.RequiredStatusChecks {
				if check.Context != "" {
					seen[check.Context] = struct{}{}
				}
			}
		}
	}

	out := make([]string, 0, len(seen))
	for check := range seen {
		out = append(out, check)
	}

	sort.Strings(out)
	return out, nil
}

// selectScheduleRow picks the row that records an issue: its row on scheduleProject when it has one, else its one row
// on a project titled "Schedule: …".
//
// Parameters:
//   - rows: the issue's rows on every project, each with its ProjectTitle.
//   - scheduleProject: the Schedule project title `finish --schedule-project` names, or empty.
//   - issueLabel: the issue as owner/repo#number, for refusal text.
//
// Returns:
//   - *StepRow: the selected row, or nil when the issue has no row on any Schedule project.
//   - error: refusal when more than one row qualifies.
func selectScheduleRow(rows []*StepRow, scheduleProject, issueLabel string) (*StepRow, error) {

	var exact, fallback []*StepRow
	for _, row := range rows {
		switch {
		case row.ProjectTitle == scheduleProject:
			exact = append(exact, row)
		case strings.HasPrefix(row.ProjectTitle, "Schedule: "):
			fallback = append(fallback, row)
		}
	}

	candidates := exact
	if len(candidates) == 0 {
		candidates = fallback
	}

	switch len(candidates) {
	case 0:
		return nil, nil
	case 1:
		return candidates[0], nil
	}

	titles := make([]string, 0, len(candidates))
	for _, row := range candidates {
		titles = append(titles, fmt.Sprintf("%q", row.ProjectTitle))
	}

	return nil, newRefusal("StepRowAmbiguous",
		fmt.Sprintf("%s has %d rows that could record it (%s), not one; refusing.", issueLabel, len(candidates), strings.Join(titles, ", ")))
}

// verifyManagedTimeComment validates delimiter boundaries and SHA-256 integrity of an existing timing comment.
//
// Parameters:
//   - existing: normalized existing comment body.
//   - number: pull request number for error messages.
//
// Returns:
//   - error: refusal if delimiters are malformed, extra text exists outside delimiters, or content was manually edited.
func verifyManagedTimeComment(existing string, number int) error {

	lines := strings.Split(existing, "\n")
	var starts, ends []int
	for i, line := range lines {
		if line == timeBeginMarker {
			starts = append(starts, i)
		}
		if line == timeEndMarker {
			ends = append(ends, i)
		}
	}

	if len(starts) != 1 || len(ends) != 1 || starts[0] != 0 || ends[0] != len(lines)-1 {
		return newRefusal("MalformedTimeDelimiters",
			fmt.Sprintf("PR #%d command-owned timing comment has malformed delimiters or manual text outside delimiters; reconcile manually.", number))
	}

	if len(lines) < 3 {
		return newRefusal("TimeIntegrityMarkerMissing",
			fmt.Sprintf("PR #%d timing comment lacks its integrity marker; reconcile manually.", number))
	}

	m := reTimeShaMarker.FindStringSubmatch(lines[1])
	if m == nil {
		return newRefusal("TimeIntegrityMarkerMissing",
			fmt.Sprintf("PR #%d timing comment lacks its integrity marker; reconcile manually.", number))
	}

	recordedSha := m[1]
	inner := strings.TrimRight(strings.Join(lines[2:len(lines)-1], "\n"), "\n")
	if sha256Text(inner) != recordedSha {
		return newRefusal("TimeSectionModified",
			fmt.Sprintf("PR #%d timing comment has manual edits inside the timing delimiters; reconcile manually.", number))
	}

	return nil
}

// endregion
