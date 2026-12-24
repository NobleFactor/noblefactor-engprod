// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	timeBeginMarker = "<!-- pr-script:time:begin -->"
	timeEndMarker   = "<!-- pr-script:time:end -->"
)

// PullRequestView holds what finish reads of a pull request.
type PullRequestView struct {
	Number                   int    // pull request number
	State                    string // OPEN, MERGED, or CLOSED
	URL                      string // the pull request's link
	HeadRefName              string // its branch
	BaseRefName              string // the branch it merges into
	HeadRefOID               string // its head commit
	CreatedAt                string // when it was opened
	MergedAt                 string // when it merged
	MergeCommitOID           string // the commit the merge put on the base branch
	FirstCommitCommittedDate string // when its first commit was made
}

// StepRow is an issue's row on a Schedule project.
type StepRow struct {
	ProjectID       string            // project node ID
	ProjectTitle    string            // project title
	ProjectWritable bool              // whether GitHub lets the sign-in change the project
	ItemID          string            // the row's node ID
	StatusFieldID   string            // the project's Status field ID
	WorktreeField   string            // the project's Worktree field ID
	StatusOptions   map[string]string // Status option name -> option ID
	Status          string            // the row's Status
	Worktree        string            // the row's Worktree link
	Repository      string            // owner/repo holding the issue
	Issue           int               // issue number
	IssueID         string            // the issue's node ID
	IssueState      string            // OPEN or CLOSED
	IssueWritable   bool              // whether GitHub lets the sign-in change the issue
}

// CommentEntry holds one issue or pull request comment.
type CommentEntry struct {
	ID   string // numeric comment ID
	Body string // comment text
}

// GitHubClient runs gh, without a shell, in one working directory.
type GitHubClient struct {
	dir string // working directory for gh
}

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// CommentOnIssue posts a comment on an issue.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: owner/repo holding the issue.
//   - issue: issue number.
//   - body: comment text.
//
// Returns:
//   - error: non-nil when gh fails.
func (c *GitHubClient) CommentOnIssue(ctx context.Context, repo string, issue int, body string) error {

	path, cleanup, err := writeTempFile("git-deliver-pr-comment", ".md", []byte(body))
	if err != nil {
		return newRefusal("TempFileError", fmt.Sprintf("Cannot write the comment to a temporary file: %v", err))
	}
	defer cleanup()

	_, err = runCommand(ctx, c.dir, fmt.Sprintf("Commenting on %s#%d", repo, issue), false,
		"gh", "issue", "comment", strconv.Itoa(issue), "--repo", repo, "--body-file", path)

	return err
}

// FindStepRows finds the rows on the owner's Schedule projects whose Worktree link is one of links.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - owner: the organization or user that owns the projects.
//   - scheduleProject: the one project title to look on, or empty for every project titled "Schedule: …".
//   - links: the Worktree links to match.
//
// Returns:
//   - []*StepRow: the matching rows that hold issues.
//   - error: non-nil when GitHub cannot be read.
func (c *GitHubClient) FindStepRows(ctx context.Context, owner, scheduleProject string, links ...string) ([]*StepRow, error) {

	search := scheduleProject
	if search == "" {
		search = "Schedule"
	}

	query := `query($owner: String!, $search: String!, $after: String) {
  repositoryOwner(login: $owner) {
    ... on ProjectV2Owner {
      projectsV2(first: 50, query: $search, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes { id title viewerCanUpdate }
      }
    }
  }
}`
	var selected []StepRow
	variables := map[string]any{"owner": owner, "search": search}
	for {
		raw, err := c.graphQL(ctx, fmt.Sprintf("Listing the Schedule projects of %s", owner), query, variables)
		if err != nil {
			return nil, err
		}

		var resp struct {
			Data struct {
				RepositoryOwner struct {
					ProjectsV2 struct {
						PageInfo rawPageInfo `json:"pageInfo"`
						Nodes    []struct {
							ID        string `json:"id"`
							Title     string `json:"title"`
							CanUpdate bool   `json:"viewerCanUpdate"`
						} `json:"nodes"`
					} `json:"projectsV2"`
				} `json:"repositoryOwner"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid projects response for %s: %v", owner, err))
		}

		projects := resp.Data.RepositoryOwner.ProjectsV2
		for _, project := range projects.Nodes {
			wanted := strings.HasPrefix(project.Title, "Schedule: ")
			if scheduleProject != "" {
				wanted = project.Title == scheduleProject
			}
			if !wanted {
				continue
			}
			selected = append(selected, StepRow{ProjectID: project.ID, ProjectTitle: project.Title, ProjectWritable: project.CanUpdate})
		}

		if !projects.PageInfo.HasNextPage {
			break
		}
		variables["after"] = projects.PageInfo.EndCursor
	}

	// Every project at once, each a page at a time: reading them in turn is most of what finish waits for.
	found := make([][]*StepRow, len(selected))
	failed := make([]error, len(selected))
	reads := make([]func(), len(selected))
	for i, project := range selected {
		reads[i] = func() { found[i], failed[i] = c.projectRows(ctx, project, links) }
	}
	atOnce(reads...)

	for _, err := range failed {
		if err != nil {
			return nil, err
		}
	}

	return slices.Concat(found...), nil
}

// GetIssueComments reads every comment on an issue or pull request.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: owner/repo holding it.
//   - number: issue or pull request number.
//
// Returns:
//   - []CommentEntry: its comments.
//   - error: non-nil when gh fails or returns malformed JSON.
func (c *GitHubClient) GetIssueComments(ctx context.Context, repo string, number int) ([]CommentEntry, error) {

	endpoint := fmt.Sprintf("repos/%s/issues/%d/comments", repo, number)
	res, err := runCommand(ctx, c.dir, fmt.Sprintf("Reading the comments on %s#%d", repo, number), false,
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

// ReadIssueAccess asks GitHub whether the sign-in can change each row's issue, and sets the row's IssueWritable. It asks
// about the rows found alone, since GitHub takes as long again to say it of every issue on a project.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - rows: the rows.
//
// Returns:
//   - error: non-nil when GitHub cannot be read.
func (c *GitHubClient) ReadIssueAccess(ctx context.Context, rows []*StepRow) error {

	if len(rows) == 0 {
		return nil
	}

	ids := make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.IssueID
	}

	raw, err := c.graphQL(ctx, "Reading whether the issues can be changed",
		`query($ids: [ID!]!) { nodes(ids: $ids) { ... on Issue { viewerCanUpdate } } }`, map[string]any{"ids": ids})
	if err != nil {
		return err
	}

	var resp struct {
		Data struct {
			Nodes []struct {
				CanUpdate bool `json:"viewerCanUpdate"`
			} `json:"nodes"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || len(resp.Data.Nodes) != len(rows) {
		return newRefusal("GitHubInvalidResponse", "Invalid response for whether the issues can be changed.")
	}

	for i, node := range resp.Data.Nodes {
		rows[i].IssueWritable = node.CanUpdate
	}

	return nil
}

// SetStepRow sets a Schedule row's Status and Worktree link, writing only the values that differ.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - row: the row.
//   - status: the Status option to set.
//   - worktreeLink: the Worktree link to set.
//
// Returns:
//   - error: ScheduleOptionMissing or ScheduleFieldMissing when the project lacks the option or field, or non-nil when
//     GitHub refuses the write.
func (c *GitHubClient) SetStepRow(ctx context.Context, row *StepRow, status, worktreeLink string) error {

	if row.Status != status {
		optID, err := row.statusOption(status)
		if err != nil {
			return err
		}

		mutation := `mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {singleSelectOptionId: $o}}) {
    projectV2Item { id }
  }
}`
		if _, err := c.graphQL(ctx, fmt.Sprintf("Setting %s#%d's Status to %q", row.Repository, row.Issue, status), mutation,
			map[string]any{"p": row.ProjectID, "i": row.ItemID, "f": row.StatusFieldID, "o": optID}); err != nil {
			return err
		}
	}

	if row.Worktree != worktreeLink {
		if row.WorktreeField == "" {
			return newRefusal("ScheduleFieldMissing",
				fmt.Sprintf("Schedule project %q lacks a Worktree field.", row.ProjectTitle))
		}

		mutation := `mutation($p: ID!, $i: ID!, $f: ID!, $v: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {text: $v}}) {
    projectV2Item { id }
  }
}`
		if _, err := c.graphQL(ctx, fmt.Sprintf("Setting %s#%d's Worktree link", row.Repository, row.Issue), mutation,
			map[string]any{"p": row.ProjectID, "i": row.ItemID, "f": row.WorktreeField, "v": worktreeLink}); err != nil {
			return err
		}
	}

	return nil
}

// UpdatePrTimeComment writes the pull request's ## Time section as one marked comment. It posts the comment, edits the
// marked comment already there, or leaves an identical one alone. It never edits the description.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: owner/repo of the pull request.
//   - number: the merged pull request.
//   - section: the ## Time section.
//
// Returns:
//   - error: non-nil when GitHub cannot be read or written.
func (c *GitHubClient) UpdatePrTimeComment(ctx context.Context, repo string, number int, section string) error {

	inner := strings.TrimRight(normalizeNewlines(section), "\n")
	block := fmt.Sprintf("%s\n<!-- pr-script:time:sha256=%s -->\n%s\n%s", timeBeginMarker, sha256Text(inner), inner, timeEndMarker)

	comments, err := c.GetIssueComments(ctx, repo, number)
	if err != nil {
		return err
	}

	method, endpoint := "POST", fmt.Sprintf("repos/%s/issues/%d/comments", repo, number)
	for _, entry := range comments {
		existing := strings.TrimRight(normalizeNewlines(entry.Body), "\n")
		if !strings.Contains(existing, timeBeginMarker) {
			continue
		}

		if existing == block {
			return nil
		}

		method, endpoint = "PATCH", fmt.Sprintf("repos/%s/issues/comments/%s", repo, entry.ID)
		break
	}

	payload, err := json.Marshal(map[string]string{"body": block})
	if err != nil {
		return newRefusal("TimeWriteFailed", fmt.Sprintf("Cannot encode the time comment: %v", err))
	}

	path, cleanup, err := writeTempFile("git-deliver-pr-time", ".json", payload)
	if err != nil {
		return newRefusal("TempFileError", fmt.Sprintf("Cannot write the time comment to a temporary file: %v", err))
	}
	defer cleanup()

	_, err = runCommand(ctx, c.dir, fmt.Sprintf("Writing #%d's time comment", number), false,
		"gh", "api", "-X", method, endpoint, "--input", path)

	return err
}

// ViewPullRequest reads the named fields of a pull request with gh pr view.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - repo: owner/repo of the pull request.
//   - number: pull request number.
//   - fields: comma-separated gh pr view --json field names.
//
// Returns:
//   - PullRequestView: the fields read.
//   - error: non-nil when gh fails or returns malformed JSON.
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

// graphQL runs a GitHub GraphQL request with gh api graphql.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - operation: what the request does, for refusal messages.
//   - query: the GraphQL document.
//   - variables: its variables.
//
// Returns:
//   - []byte: the response.
//   - error: non-nil when gh fails or GitHub reports an error.
func (c *GitHubClient) graphQL(ctx context.Context, operation, query string, variables map[string]any) ([]byte, error) {

	body, err := json.Marshal(map[string]any{"query": query, "variables": variables})
	if err != nil {
		return nil, newRefusal("GraphQLEncodeFailed", fmt.Sprintf("Cannot encode GraphQL payload: %v", err))
	}

	path, cleanup, err := writeTempFile("git-deliver-pr-gql", ".json", body)
	if err != nil {
		return nil, newRefusal("TempFileError", fmt.Sprintf("Cannot write GraphQL payload file: %v", err))
	}
	defer cleanup()

	res, err := runCommand(ctx, c.dir, operation, false, "gh", "api", "graphql", "--input", path)
	if err != nil {
		return nil, err
	}

	if err := checkGraphQLErrors(res.Stdout, operation); err != nil {
		return nil, err
	}

	return res.Stdout, nil
}

// projectFields reads the available field definitions for one selected project.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - project: project identity and destination for its Worktree field, Status field and Status options.
//
// Returns:
//   - error: non-nil when GitHub cannot be read.
func (c *GitHubClient) projectFields(ctx context.Context, project *StepRow) error {

	query := `query($id: ID!, $after: String) {
  node(id: $id) {
    ... on ProjectV2 {
      fields(first: 100, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          ... on ProjectV2FieldCommon { id name dataType }
          ... on ProjectV2SingleSelectField { options { id name } }
        }
      }
    }
  }
}`
	variables := map[string]any{"id": project.ProjectID}
	for {
		raw, err := c.graphQL(ctx, fmt.Sprintf("Reading the fields of %q", project.ProjectTitle), query, variables)
		if err != nil {
			return err
		}
		var resp struct {
			Data struct {
				Node struct {
					Fields struct {
						PageInfo rawPageInfo `json:"pageInfo"`
						Nodes    []struct {
							ID       string `json:"id"`
							Name     string `json:"name"`
							DataType string `json:"dataType"`
							Options  []struct {
								ID   string `json:"id"`
								Name string `json:"name"`
							} `json:"options"`
						} `json:"nodes"`
					} `json:"fields"`
				} `json:"node"`
			} `json:"data"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return newRefusal("GitHubInvalidResponse",
				fmt.Sprintf("Invalid fields response for %q: %v", project.ProjectTitle, err))
		}

		fields := resp.Data.Node.Fields
		for _, field := range fields.Nodes {
			switch {
			case field.Name == "Worktree" && field.DataType == "TEXT":
				project.WorktreeField = field.ID
			case field.Name == "Status" && field.DataType == "SINGLE_SELECT":
				project.StatusFieldID = field.ID
				project.StatusOptions = make(map[string]string, len(field.Options))
				for _, option := range field.Options {
					project.StatusOptions[option.Name] = option.ID
				}
			}
		}
		if !fields.PageInfo.HasNextPage {
			return nil
		}
		variables["after"] = fields.PageInfo.EndCursor
	}
}

// projectRows pages through a project's rows and returns those that hold an issue and whose Worktree link is one of
// links.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - project: the selected project's identity, used to read its fields before matching rows.
//   - links: the Worktree links to match.
//
// Returns:
//   - []*StepRow: the matching rows.
//   - error: non-nil when GitHub cannot be read.
func (c *GitHubClient) projectRows(ctx context.Context, project StepRow, links []string) ([]*StepRow, error) {

	if err := c.projectFields(ctx, &project); err != nil {
		return nil, err
	}
	if project.WorktreeField == "" {
		return nil, nil
	}

	query := `query($id: ID!, $after: String, $hasStatus: Boolean!) {
  node(id: $id) {
    ... on ProjectV2 {
      items(first: 100, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          id
          content { ... on Issue { id number state repository { nameWithOwner } } }
          status: fieldValueByName(name: "Status") @include(if: $hasStatus) {
            ... on ProjectV2ItemFieldSingleSelectValue { name }
          }
          worktree: fieldValueByName(name: "Worktree") { ... on ProjectV2ItemFieldTextValue { text } }
        }
      }
    }
  }
}`

	var rows []*StepRow
	variables := map[string]any{"id": project.ProjectID, "hasStatus": project.StatusFieldID != ""}
	for {
		raw, err := c.graphQL(ctx, fmt.Sprintf("Reading the rows of %q", project.ProjectTitle), query, variables)
		if err != nil {
			return nil, err
		}

		var resp struct {
			Data struct {
				Node struct {
					Items struct {
						PageInfo rawPageInfo `json:"pageInfo"`
						Nodes    []struct {
							ID      string `json:"id"`
							Content struct {
								ID         string `json:"id"`
								Number     int    `json:"number"`
								State      string `json:"state"`
								Repository struct {
									NameWithOwner string `json:"nameWithOwner"`
								} `json:"repository"`
							} `json:"content"`
							Status struct {
								Name string `json:"name"`
							} `json:"status"`
							Worktree struct {
								Text string `json:"text"`
							} `json:"worktree"`
						} `json:"nodes"`
					} `json:"items"`
				} `json:"node"`
			} `json:"data"`
		}

		if err := json.Unmarshal(raw, &resp); err != nil {
			return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid rows response for %q: %v", project.ProjectTitle, err))
		}

		items := resp.Data.Node.Items
		for _, item := range items.Nodes {
			if item.Content.Number == 0 || !slices.Contains(links, item.Worktree.Text) {
				continue
			}

			row := project
			row.ItemID = item.ID
			row.Status = item.Status.Name
			row.Worktree = item.Worktree.Text
			row.Repository = item.Content.Repository.NameWithOwner
			row.Issue = item.Content.Number
			row.IssueState = item.Content.State
			row.IssueID = item.Content.ID
			rows = append(rows, &row)
		}

		if !items.PageInfo.HasNextPage {
			return rows, nil
		}

		variables["after"] = items.PageInfo.EndCursor
	}
}

// endregion

// endregion

// region SUPPORTING TYPES

// recordedStatus returns the Status finish sets on the row, as GitHub reports its issue.
//
// Returns:
//   - string: Closed or In progress.
func (r *StepRow) recordedStatus() string {

	if r.IssueState == "CLOSED" {
		return "Closed"
	}

	return "In progress"
}

// refusals returns what stands in the way of recording the merge on the row: its comment, its Status and its link.
//
// Returns:
//   - []error: ScheduleReadOnly, IssueReadOnly or ScheduleOptionMissing, or none.
func (r *StepRow) refusals() []error {

	var failures []error
	if !r.ProjectWritable {
		failures = append(failures, newRefusal("ScheduleReadOnly",
			fmt.Sprintf("GitHub doesn't let you change the project %q, which %s#%d is on. Ask its owner for the Write role.",
				r.ProjectTitle, r.Repository, r.Issue)))
	}

	if !r.IssueWritable {
		failures = append(failures, newRefusal("IssueReadOnly",
			fmt.Sprintf("GitHub doesn't let you change %s#%d. Ask for write access to %s, unless it is archived.",
				r.Repository, r.Issue, r.Repository)))
	}

	if status := r.recordedStatus(); r.Status != status {
		if _, err := r.statusOption(status); err != nil {
			failures = append(failures, err)
		}
	}

	return failures
}

// statusOption returns the ID of a Status option of the row's project.
//
// Parameters:
//   - status: the option's name.
//
// Returns:
//   - string: its ID.
//   - error: ScheduleOptionMissing when the project has no such option.
func (r *StepRow) statusOption(status string) (string, error) {

	if id, found := r.StatusOptions[status]; found && r.StatusFieldID != "" {
		return id, nil
	}

	return "", newRefusal("ScheduleOptionMissing",
		fmt.Sprintf("Schedule project %q lacks Status option %q. Add it to the project's Status field.", r.ProjectTitle, status))
}

type rawPageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type rawPullRequest struct {
	Number      int           `json:"number"`
	State       string        `json:"state"`
	URL         string        `json:"url"`
	HeadRefName string        `json:"headRefName"`
	BaseRefName string        `json:"baseRefName"`
	HeadRefOID  string        `json:"headRefOid"`
	CreatedAt   string        `json:"createdAt"`
	MergedAt    string        `json:"mergedAt"`
	MergeCommit *rawOIDObject `json:"mergeCommit"`
	Commits     []rawPRCommit `json:"commits"`
}

type rawOIDObject struct {
	OID string `json:"oid"`
}

type rawPRCommit struct {
	CommittedDate string `json:"committedDate"`
}

// toView converts the gh pr view JSON into a PullRequestView.
//
// Returns:
//   - PullRequestView: the pull request's fields.
func (r rawPullRequest) toView() PullRequestView {

	v := PullRequestView{
		Number:      r.Number,
		State:       r.State,
		URL:         r.URL,
		HeadRefName: r.HeadRefName,
		BaseRefName: r.BaseRefName,
		HeadRefOID:  r.HeadRefOID,
		CreatedAt:   r.CreatedAt,
		MergedAt:    r.MergedAt,
	}

	if r.MergeCommit != nil {
		v.MergeCommitOID = r.MergeCommit.OID
	}

	if len(r.Commits) > 0 {
		v.FirstCommitCommittedDate = r.Commits[0].CommittedDate
	}

	return v
}

// endregion

// region HELPER FUNCTIONS

// checkGraphQLErrors refuses a GraphQL response that carries errors.
//
// Parameters:
//   - raw: the response.
//   - action: what the request did.
//
// Returns:
//   - error: GitHubGraphQLError when the response carries errors, or GitHubInvalidResponse when it is not JSON.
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

// formatRoundedHours rounds hours to one decimal place and drops a trailing ".0".
//
// Parameters:
//   - hours: elapsed hours.
//
// Returns:
//   - string: the hours (e.g. "0", "1.5", "2").
func formatRoundedHours(hours float64) string {

	rounded := math.Round(hours*10) / 10
	if rounded == 0 {
		rounded = 0
	}

	return strings.TrimSuffix(strconv.FormatFloat(rounded, 'f', 1, 64), ".0")
}

// parseCommentEntries reads comments from gh api output, a flat array or the array of pages --slurp writes.
//
// Parameters:
//   - raw: the output, trimmed.
//
// Returns:
//   - []CommentEntry: the comments.
//   - error: GitHubInvalidResponse when the JSON is malformed.
func parseCommentEntries(raw []byte) ([]CommentEntry, error) {

	type rawComment struct {
		ID   json.RawMessage `json:"id"`
		Body *string         `json:"body"`
	}

	extractID := func(idRaw json.RawMessage) string {
		s := strings.Trim(strings.TrimSpace(string(idRaw)), `"`)
		if s == "null" {
			return ""
		}
		return s
	}

	var pages [][]rawComment
	if err := json.Unmarshal(raw, &pages); err != nil {
		var flat []rawComment
		if err := json.Unmarshal(raw, &flat); err != nil {
			return nil, newRefusal("GitHubInvalidResponse", fmt.Sprintf("Invalid comments JSON: %v", err))
		}
		pages = [][]rawComment{flat}
	}

	var out []CommentEntry
	for _, page := range pages {
		for _, item := range page {
			if item.Body != nil {
				out = append(out, CommentEntry{ID: extractID(item.ID), Body: *item.Body})
			}
		}
	}

	return out, nil
}

// timeSection computes the noblefactor-ops#188 ## Time table from a merged pull request's timestamps.
//
// Parameters:
//   - pr: the merged pull request.
//
// Returns:
//   - string: the ## Time section.
//   - error: TimestampsMissing when a timestamp is missing or malformed.
func timeSection(pr PullRequestView) (string, error) {

	if pr.FirstCommitCommittedDate == "" || pr.CreatedAt == "" || pr.MergedAt == "" {
		return "", newRefusal("TimestampsMissing",
			fmt.Sprintf("PR #%d is missing commit, creation, or merge timestamps; cannot compute ## Time.", pr.Number))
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
		fmt.Sprintf("| Open to submit | %s |", formatRoundedHours(submitted.Sub(opened).Hours())),
		fmt.Sprintf("| Submit to merge | %s |", formatRoundedHours(merged.Sub(submitted).Hours())),
		fmt.Sprintf("| Open to merge | %s |", formatRoundedHours(merged.Sub(opened).Hours())),
		"",
		"Computed by the algorithm of noblefactor-ops#188 at merge.",
	}

	return strings.Join(lines, "\n"), nil
}

// endregion
