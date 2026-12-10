// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	reIssueRef    = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$`)
	reFenceLine   = regexp.MustCompile("^([ \\t]{0,3})(`{3,}|~{3,})")
	reInlineCode  = regexp.MustCompile("`[^`]+`")
	reClosingRef  = regexp.MustCompile(`(?i)\b(?:close[sd]?|fix(?:e[sd])?|resolve[sd]?)\b[ \t]*:?[ \t]*(?:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)|#([1-9][0-9]*)|https://github\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/issues/([1-9][0-9]*))`)
	reNegatedAI   = regexp.MustCompile(`(?i)\b(?:no|not|without|never|none|zero)\b[^.\n]{0,40}\b(?:ai|llm|agent|assistant|automated|generated|copilot|claude|codex|antigravity)\b`)
	reAffirmAI    = regexp.MustCompile(`(?i)(?:\b(?:ai|llm|agent|assistant|copilot|claude|codex|antigravity)\b[^.\n]{0,60}\b(?:assist(?:ed|ance)?|author(?:ed|ship)?|draft(?:ed)?|generated|generation|help(?:ed)?|wrote|written|co-?author(?:ed)?|produced|prepared)\b|\b(?:assist(?:ed|ance)?|author(?:ed|ship)?|draft(?:ed)?|generated|generation|help(?:ed)?|wrote|written|co-?author(?:ed)?|produced|prepared)\b[^.\n]{0,60}\b(?:ai|llm|agent|assistant|copilot|claude|codex|antigravity)\b)`)
	reAssistedBy  = regexp.MustCompile(`^Assisted-by:[ \t]+\S+`)
	reSignedOffBy = regexp.MustCompile(`^Signed-off-by:[ \t]+\S+`)
)

// ManifestFile declares one repository-relative file included in a delivery manifest.
type ManifestFile struct {
	Path   string // literal repository-relative POSIX path
	Sha256 string // lowercase 64-char hex SHA-256 digest when Delete is false
	Delete bool   // true when the file is explicitly deleted
}

// Manifest represents a validated data-only delivery manifest.
type Manifest struct {
	SchemaVersion   int            // schema version (must be 1)
	Repository      string         // target owner/repo slug
	Issue           int            // primary issue number in Repository, or 0 when ForeignIssue names it
	ForeignIssue    *IssueRef      // primary issue when it is in another repository, or nil
	Branch          string         // topic branch name
	Target          string         // target branch name; empty in the file means the repository's default branch
	PrNumber        *int           // optional pinned PR number
	AssistingAgent  string         // non-empty agent identifier for Assisted-by trailer
	SignOff         string         // Owner sign-off identity ("Name <email>") from git config
	CommitMessage   string         // commit message body
	PrTitle         string         // PR title
	PrBody          string         // PR description body
	IssuesAdvanced  []int          // issues in Repository advanced without closing
	IssuesClosed    []int          // issues in Repository closed by this delivery
	ForeignAdvanced []IssueRef     // issues in other repositories advanced without closing
	ForeignClosed   []IssueRef     // issues in other repositories closed by this delivery
	Files           []ManifestFile // declared file set
	ManifestSha256  string         // raw-byte SHA-256 of the manifest file
	CanonicalPath   string         // canonical path of the loaded manifest
}

// ClosingIssueRef represents a single issue returned in GitHub's closingIssuesReferences field.
type ClosingIssueRef struct {
	Number     int    // GitHub issue number
	Repository string // owner/repo when reported by GitHub (empty implies same repo)
}

// region EXPORTED METHODS

// region Behaviors

// AllowedPaths returns all declared repository-relative paths in the manifest.
//
// Returns:
//   - []string: slice of declared paths.
func (m Manifest) AllowedPaths() []string {

	out := make([]string, len(m.Files))
	for i, f := range m.Files {
		out[i] = f.Path
	}

	return out
}

// Disposition returns the issues this delivery advances and closes, in its own repository and in others.
//
// Returns:
//   - IssueDisposition: the manifest's same-repository and foreign issue lists.
func (m Manifest) Disposition() IssueDisposition {

	return IssueDisposition{
		Closed:          m.IssuesClosed,
		Advanced:        m.IssuesAdvanced,
		ForeignClosed:   m.ForeignClosed,
		ForeignAdvanced: m.ForeignAdvanced,
	}
}

// RenderPullRequestBody returns the PR description body with any missing authorized `Closes #<n>.` and
// `Closes <owner>/<repo>#<n>.` lines and the trailing `Signed-off-by:` and `Assisted-by:` trailer block appended.
//
// Returns:
//   - string: normalized PR body ready for GitHub PR creation.
func (m Manifest) RenderPullRequestBody() string {

	body := strings.TrimRight(normalizeNewlines(m.PrBody), "\n")
	prose := extractMarkdownProse(body)
	foundClosed := extractClosingReferences(prose, m.Repository)

	var closingLines []string
	for _, num := range m.IssuesClosed {
		alreadyClosed := false
		for _, ref := range foundClosed {
			if ref.ForeignRepo == "" && ref.Number == num {
				alreadyClosed = true
				break
			}
		}

		if !alreadyClosed {
			closingLines = append(closingLines, fmt.Sprintf("Closes #%d.", num))
		}
	}

	for _, want := range m.ForeignClosed {
		if !closingRefsInclude(foundClosed, want) {
			closingLines = append(closingLines, fmt.Sprintf("Closes %s.", want))
		}
	}

	if len(closingLines) > 0 {
		if body != "" {
			body += "\n\n"
		}
		body += strings.Join(closingLines, "\n")
	}

	var trailers []string
	if strings.TrimSpace(m.SignOff) != "" {
		trailers = append(trailers, "Signed-off-by: "+strings.TrimSpace(m.SignOff))
	}
	trailers = append(trailers, "Assisted-by: "+strings.TrimSpace(m.AssistingAgent))

	if body == "" {
		return strings.Join(trailers, "\n")
	}

	return body + "\n\n" + strings.Join(trailers, "\n")
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// CheckIssueDisposition verifies that prose text matches the declared issues_closed and issues_advanced disposition.
//
// Parameters:
//   - text: commit message, PR title, or PR description text.
//   - repo: canonical owner/repo slug.
//   - disposition: issues authorized to be closed and issues advanced without closing, here and in other repositories.
//   - contextLabel: label describing the inspected text.
//   - requireAllClosed: when true, every issue to be closed must carry an explicit closing keyword in text.
//
// Returns:
//   - []string: slice of violation messages (empty when valid).
func CheckIssueDisposition(
	text, repo string,
	disposition IssueDisposition,
	contextLabel string,
	requireAllClosed bool,
) []string {

	prose := extractMarkdownProse(text)
	foundClosed := extractClosingReferences(prose, repo)

	var problems []string
	for _, ref := range foundClosed {
		if ref.ForeignRepo != "" {
			foreign := IssueRef{Repository: ref.ForeignRepo, Number: ref.Number}
			switch {
			case hasIssueRef(disposition.ForeignAdvanced, foreign):
				problems = append(problems, fmt.Sprintf("%s uses a closing keyword for %s, which is declared in issues_advanced (must not close).",
					contextLabel, foreign))
			case !hasIssueRef(disposition.ForeignClosed, foreign):
				problems = append(problems, fmt.Sprintf("%s contains closing keyword for foreign repository issue %s, which is not declared in issues_closed.",
					contextLabel, foreign))
			}

			continue
		}

		if hasInt(disposition.Advanced, ref.Number) {
			problems = append(problems, fmt.Sprintf("%s uses a closing keyword for #%d, which is declared in issues_advanced (must not close).",
				contextLabel, ref.Number))
			continue
		}

		if !hasInt(disposition.Closed, ref.Number) {
			problems = append(problems, fmt.Sprintf("%s uses a closing keyword for #%d, which is not declared in issues_closed.",
				contextLabel, ref.Number))
		}
	}

	if requireAllClosed {
		for _, mustClose := range disposition.Closed {
			matched := false
			for _, ref := range foundClosed {
				if ref.ForeignRepo == "" && ref.Number == mustClose {
					matched = true
					break
				}
			}

			if !matched {
				problems = append(problems, fmt.Sprintf("%s lacks an explicit closing keyword (e.g. 'Closes #%d') for declared issues_closed entry #%d.",
					contextLabel, mustClose, mustClose))
			}
		}

		for _, mustClose := range disposition.ForeignClosed {
			if !closingRefsInclude(foundClosed, mustClose) {
				problems = append(problems, fmt.Sprintf("%s lacks an explicit closing keyword (e.g. 'Closes %s') for declared issues_closed entry %s.",
					contextLabel, mustClose, mustClose))
			}
		}
	}

	return problems
}

// LoadManifest reads, strictly parses, and validates a data-only delivery manifest located outside forbiddenDirs.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - git: Git client for trailer parsing and reading Owner sign-off identity.
//   - rawPath: caller-supplied path to delivery.json.
//   - forbiddenDirs: repository/worktree directories that must not contain the manifest.
//
// Returns:
//   - Manifest: validated manifest value.
//   - error: refusal on missing file, invalid schema, or a value the manifest rules refuse.
func LoadManifest(ctx context.Context, git *GitClient, rawPath string, forbiddenDirs []string) (Manifest, error) {

	canon, err := confirmExternalPath(rawPath, forbiddenDirs, "Delivery manifest", true)
	if err != nil {
		return Manifest{}, err
	}

	raw, err := os.ReadFile(canon)
	if err != nil {
		return Manifest{}, newRefusal("ManifestUnreadable", fmt.Sprintf("Cannot read manifest %q: %v", canon, err))
	}

	var doc rawManifest
	if err := decodeStrictJSON(raw, &doc); err != nil {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Delivery manifest %q is invalid JSON or has unrecognized fields: %v", canon, err))
	}

	if doc.SchemaVersion != 1 {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Manifest schema_version must be 1, got %d.", doc.SchemaVersion))
	}

	if !reRepoSlug.MatchString(doc.Repository) {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Manifest repository %q must be owner/repo.", doc.Repository))
	}

	if len(doc.Issue) == 0 {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest issue must be a positive issue number or \"owner/repo#number\".")
	}

	issue, foreignIssue, err := parseIssueEntry(doc.Issue, doc.Repository, "issue")
	if err != nil {
		return Manifest{}, err
	}

	if strings.TrimSpace(doc.Branch) == "" {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest branch must be non-empty.")
	}

	if doc.Target != strings.TrimSpace(doc.Target) {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Manifest target %q must be a branch name, or empty for the repository's default branch.", doc.Target))
	}

	if doc.PrNumber != nil && *doc.PrNumber <= 0 {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest pr_number must be a positive integer when present.")
	}

	if strings.TrimSpace(doc.AssistingAgent) == "" || strings.ContainsAny(doc.AssistingAgent, "\r\n") {
		return Manifest{}, newRefusal("InvalidManifest",
			"Manifest assisting_agent must be a single non-empty line.")
	}

	if strings.TrimSpace(doc.CommitMessage) == "" {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest commit_message must be non-empty.")
	}

	if strings.TrimSpace(doc.PrTitle) == "" || strings.ContainsAny(doc.PrTitle, "\r\n") {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest pr_title must be a single non-empty line.")
	}

	if strings.TrimSpace(doc.PrBody) == "" {
		return Manifest{}, newRefusal("InvalidManifest", "Manifest pr_body must be non-empty.")
	}

	advanced, foreignAdvanced, err := parseIssueList(doc.IssuesAdvanced, doc.Repository, "issues_advanced")
	if err != nil {
		return Manifest{}, err
	}

	closed, foreignClosed, err := parseIssueList(doc.IssuesClosed, doc.Repository, "issues_closed")
	if err != nil {
		return Manifest{}, err
	}

	for _, num := range advanced {
		if hasInt(closed, num) {
			return Manifest{}, newRefusal("InvalidManifest",
				fmt.Sprintf("Issue #%d appears in both issues_advanced and issues_closed.", num))
		}
	}

	for _, ref := range foreignAdvanced {
		if hasIssueRef(foreignClosed, ref) {
			return Manifest{}, newRefusal("InvalidManifest",
				fmt.Sprintf("Issue %s appears in both issues_advanced and issues_closed.", ref))
		}
	}

	if foreignIssue == nil && !hasInt(advanced, issue) && !hasInt(closed, issue) {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Primary issue #%d must appear in either issues_advanced or issues_closed.", issue))
	}

	if foreignIssue != nil && !hasIssueRef(foreignAdvanced, *foreignIssue) && !hasIssueRef(foreignClosed, *foreignIssue) {
		return Manifest{}, newRefusal("InvalidManifest",
			fmt.Sprintf("Primary issue %s must appear in either issues_advanced or issues_closed.", foreignIssue))
	}

	disposition := IssueDisposition{Closed: closed, Advanced: advanced, ForeignClosed: foreignClosed, ForeignAdvanced: foreignAdvanced}

	files, err := validateManifestFiles(doc.Files)
	if err != nil {
		return Manifest{}, err
	}

	commitMsg := normalizeNewlines(doc.CommitMessage)
	if problems := CheckIssueDisposition(commitMsg, doc.Repository, disposition, "Manifest commit_message", false); len(problems) > 0 {
		return Manifest{}, newRefusal("CommitMessageDispositionMismatch", strings.Join(problems, " "))
	}

	if hasDisallowedTrailers(ctx, git, commitMsg) {
		return Manifest{}, newRefusal("InvalidManifest",
			"Manifest commit_message must not contain Signed-off-by: or Assisted-by: trailers; the sign-off lines belong on the PR description and are added to the merged commit when the merge is completed, whatever the merge type.")
	}

	if problems := CheckIssueDisposition(doc.PrTitle, doc.Repository, disposition, "Manifest pr_title", false); len(problems) > 0 {
		return Manifest{}, newRefusal("PullRequestTitleDispositionMismatch", strings.Join(problems, " "))
	}

	rawPrBody := normalizeNewlines(doc.PrBody)
	if hasDisallowedTrailers(ctx, git, rawPrBody) {
		return Manifest{}, newRefusal("InvalidManifest",
			"Manifest pr_body must not hardcode Signed-off-by: or Assisted-by: trailers outside code blocks; git deliver-pr appends them automatically.")
	}

	signOff, err := git.SignOffIdentity(ctx)
	if err != nil {
		return Manifest{}, err
	}

	m := Manifest{
		SchemaVersion:   doc.SchemaVersion,
		Repository:      doc.Repository,
		Issue:           issue,
		ForeignIssue:    foreignIssue,
		Branch:          doc.Branch,
		Target:          doc.Target,
		PrNumber:        doc.PrNumber,
		AssistingAgent:  strings.TrimSpace(doc.AssistingAgent),
		SignOff:         signOff,
		CommitMessage:   commitMsg,
		PrTitle:         strings.TrimSpace(doc.PrTitle),
		PrBody:          rawPrBody,
		IssuesAdvanced:  advanced,
		IssuesClosed:    closed,
		ForeignAdvanced: foreignAdvanced,
		ForeignClosed:   foreignClosed,
		Files:           files,
		ManifestSha256:  sha256Bytes(raw),
		CanonicalPath:   canon,
	}

	bodyProblems, err := ValidatePullRequestDescription(
		ctx, git, m.RenderPullRequestBody(), m.Repository, disposition,
		"Rendered manifest pr_body", false, false, nil,
	)
	if err != nil {
		return Manifest{}, err
	}

	if len(bodyProblems) > 0 {
		return Manifest{}, newRefusal("PullRequestBodyInvalid", strings.Join(bodyProblems, " "))
	}

	return m, nil
}

// ValidatePullRequestDescription checks AI disclosure prose, trailing Signed-off-by and Assisted-by trailers parsed
// via Git, issue disposition keywords, and optional live GitHub closingIssuesReferences.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - git: Git client used to invoke git interpret-trailers.
//   - body: PR description text.
//   - repo: canonical owner/repo slug.
//   - disposition: authorized closing and advancing issues, here and in other repositories.
//   - contextLabel: label describing the inspected body.
//   - checkEffectiveClosing: when true, validate closingRefs against the issues to be closed.
//   - closingRefsPresent: true when GitHub returned a valid closingIssuesReferences array.
//   - closingRefs: parsed GitHub closingIssuesReferences entries.
//
// Returns:
//   - []string: list of validation problems (empty when ready).
//   - error: non-nil if invoking git interpret-trailers fails.
func ValidatePullRequestDescription(
	ctx context.Context,
	git *GitClient,
	body, repo string,
	disposition IssueDisposition,
	contextLabel string,
	checkEffectiveClosing, closingRefsPresent bool,
	closingRefs []ClosingIssueRef,
) ([]string, error) {

	var problems []string
	prose := extractMarkdownProse(body)

	if !hasAffirmativeAIDisclosure(prose) {
		problems = append(problems, fmt.Sprintf("%s lacks an affirmative AI-assistance disclosure in prose (fenced code blocks and bare nouns do not satisfy disclosure).", contextLabel))
	}

	trailers, err := parseGitTrailers(ctx, git, body)
	if err != nil {
		return nil, err
	}

	hasSignedOff := false
	hasAssisted := false
	for _, t := range trailers {
		if reSignedOffBy.MatchString(t) {
			hasSignedOff = true
		}
		if reAssistedBy.MatchString(t) {
			hasAssisted = true
		}
	}

	if !hasSignedOff {
		problems = append(problems, fmt.Sprintf("%s lacks an actual trailing 'Signed-off-by: <name> <<email>>' trailer parsed by Git (fenced or non-trailing trailers are refused).", contextLabel))
	}

	if !hasAssisted {
		problems = append(problems, fmt.Sprintf("%s lacks an actual trailing 'Assisted-by: <agent>' trailer parsed by Git (fenced or non-trailing trailers are refused).", contextLabel))
	}

	problems = append(problems, CheckIssueDisposition(body, repo, disposition, contextLabel, true)...)

	if checkEffectiveClosing {
		problems = append(problems, checkEffectiveClosingProblems(repo, disposition, closingRefsPresent, closingRefs, contextLabel)...)
	}

	return problems, nil
}

// endregion

// region SUPPORTING TYPES

// IssueDisposition groups the issues a delivery closes and advances, in its own repository and in others.
type IssueDisposition struct {
	Closed          []int      // issues in the delivery's repository closed by it
	Advanced        []int      // issues in the delivery's repository advanced without closing
	ForeignClosed   []IssueRef // issues in other repositories closed by it
	ForeignAdvanced []IssueRef // issues in other repositories advanced without closing
}

// IssueRef names an issue in a repository other than the one a delivery targets.
type IssueRef struct {
	Repository string `json:"repository"` // owner/repo slug
	Number     int    `json:"number"`     // issue number
}

// region EXPORTED METHODS

// region Behaviors

// String renders the issue reference as owner/repo#number.
//
// Returns:
//   - string: the reference in GitHub's cross-repository form.
func (r IssueRef) String() string {

	return fmt.Sprintf("%s#%d", r.Repository, r.Number)
}

// endregion

// endregion

type rawManifest struct {
	SchemaVersion  int               `json:"schema_version"`
	Repository     string            `json:"repository"`
	Issue          json.RawMessage   `json:"issue"`
	Branch         string            `json:"branch"`
	Target         string            `json:"target"`
	PrNumber       *int              `json:"pr_number"`
	AssistingAgent string            `json:"assisting_agent"`
	CommitMessage  string            `json:"commit_message"`
	PrTitle        string            `json:"pr_title"`
	PrBody         string            `json:"pr_body"`
	IssuesAdvanced []json.RawMessage `json:"issues_advanced"`
	IssuesClosed   []json.RawMessage `json:"issues_closed"`
	Files          []rawManifestFile `json:"files"`
}

type rawManifestFile struct {
	Path   string `json:"path"`
	Sha256 string `json:"sha256"`
	Delete bool   `json:"delete"`
}

type closingRefMatch struct {
	ForeignRepo string
	Number      int
}

// endregion

// region HELPER FUNCTIONS

// checkEffectiveClosingProblems verifies live GitHub closingIssuesReferences against the issues to be closed.
//
// Parameters:
//   - repo: canonical owner/repo slug.
//   - disposition: authorized closing issues, here and in other repositories.
//   - closingRefsPresent: true when GitHub supplied closingIssuesReferences as an array.
//   - closingRefs: entries returned by GitHub.
//   - contextLabel: label for diagnostics.
//
// Returns:
//   - []string: slice of violation messages.
func checkEffectiveClosingProblems(
	repo string,
	disposition IssueDisposition,
	closingRefsPresent bool,
	closingRefs []ClosingIssueRef,
	contextLabel string,
) []string {

	if !closingRefsPresent {
		return []string{fmt.Sprintf("%s did not expose closingIssuesReferences from GitHub; cannot verify effective linked closures.", contextLabel)}
	}

	var problems []string
	seen := make([]int, 0, len(closingRefs))
	var seenForeign []IssueRef

	for _, ref := range closingRefs {
		if ref.Repository != "" && !strings.EqualFold(ref.Repository, repo) {
			foreign := IssueRef{Repository: ref.Repository, Number: ref.Number}
			if !hasIssueRef(disposition.ForeignClosed, foreign) {
				problems = append(problems, fmt.Sprintf("%s has GitHub closingIssuesReferences entry for foreign repo %s not authorized by manifest issues_closed.",
					contextLabel, foreign))
				continue
			}

			seenForeign = append(seenForeign, foreign)
			continue
		}

		if !hasInt(disposition.Closed, ref.Number) {
			problems = append(problems, fmt.Sprintf("%s has GitHub closingIssuesReferences entry #%d not authorized by manifest issues_closed.",
				contextLabel, ref.Number))
			continue
		}

		seen = append(seen, ref.Number)
	}

	for _, expected := range disposition.Closed {
		if !hasInt(seen, expected) {
			problems = append(problems, fmt.Sprintf("%s is missing GitHub closingIssuesReferences entry for declared issues_closed #%d.",
				contextLabel, expected))
		}
	}

	for _, expected := range disposition.ForeignClosed {
		if !hasIssueRef(seenForeign, expected) {
			problems = append(problems, fmt.Sprintf("%s is missing GitHub closingIssuesReferences entry for declared issues_closed %s.",
				contextLabel, expected))
		}
	}

	return problems
}

// closingRefsInclude reports whether closing references parsed from prose include an issue in another repository.
//
// Parameters:
//   - found: closing references parsed from prose.
//   - want: the issue in another repository.
//
// Returns:
//   - bool: true when a reference names the same repository (case-insensitively) and number as want.
func closingRefsInclude(found []closingRefMatch, want IssueRef) bool {

	for _, ref := range found {
		if ref.ForeignRepo != "" && strings.EqualFold(ref.ForeignRepo, want.Repository) && ref.Number == want.Number {
			return true
		}
	}

	return false
}

// extractClosingReferences parses GitHub issue closing directives from Markdown prose.
//
// Parameters:
//   - prose: Markdown text with fenced code and inline code stripped.
//   - repo: canonical owner/repo slug for same-repo matching.
//
// Returns:
//   - []closingRefMatch: matched closing references.
func extractClosingReferences(prose, repo string) []closingRefMatch {

	matches := reClosingRef.FindAllStringSubmatch(prose, -1)
	out := make([]closingRefMatch, 0, len(matches))

	for _, m := range matches {
		var foundRepo, numStr string
		switch {
		case m[1] != "" && m[2] != "":
			foundRepo, numStr = m[1], m[2]
		case m[3] != "":
			numStr = m[3]
		case m[4] != "" && m[5] != "":
			foundRepo, numStr = m[4], m[5]
		default:
			continue
		}

		num, err := strconv.Atoi(numStr)
		if err != nil || num <= 0 {
			continue
		}

		foreign := ""
		if foundRepo != "" && !strings.EqualFold(foundRepo, repo) {
			foreign = foundRepo
		}

		out = append(out, closingRefMatch{ForeignRepo: foreign, Number: num})
	}

	return out
}

// extractMarkdownProse strips fenced code blocks (backtick or tilde) and inline code spans from Markdown text.
//
// Parameters:
//   - text: raw Markdown text.
//
// Returns:
//   - string: prose lines outside code blocks and inline code.
func extractMarkdownProse(text string) string {

	lines := strings.Split(normalizeNewlines(text), "\n")
	var out []string
	inFence := false
	fenceChar := byte(0)
	fenceLen := 0

	for _, line := range lines {
		if m := reFenceLine.FindStringSubmatch(line); m != nil {
			marker := m[2]
			ch := marker[0]
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = len(marker)
				continue
			}

			rest := strings.TrimSpace(line[len(m[0]):])
			if ch == fenceChar && len(marker) >= fenceLen && rest == "" {
				inFence = false
				fenceChar = 0
				fenceLen = 0
				continue
			}
		}

		if inFence {
			continue
		}

		cleaned := reInlineCode.ReplaceAllString(line, " ")
		out = append(out, cleaned)
	}

	return strings.Join(out, "\n")
}

// hasAffirmativeAIDisclosure reports whether prose contains an affirmative, non-negated AI-assistance disclosure.
//
// Parameters:
//   - prose: Markdown prose with code blocks removed.
//
// Returns:
//   - bool: true when an affirmative disclosure sentence is present.
func hasAffirmativeAIDisclosure(prose string) bool {

	for _, line := range strings.Split(prose, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if reNegatedAI.MatchString(trimmed) {
			continue
		}

		if reAffirmAI.MatchString(trimmed) {
			return true
		}
	}

	return false
}

// hasIssueRef reports whether refs names the issue want, comparing repositories case-insensitively as GitHub does.
//
// Parameters:
//   - refs: issues in other repositories.
//   - want: the issue sought.
//
// Returns:
//   - bool: true when refs contains want.
func hasIssueRef(refs []IssueRef, want IssueRef) bool {

	for _, ref := range refs {
		if ref.Number == want.Number && strings.EqualFold(ref.Repository, want.Repository) {
			return true
		}
	}

	return false
}

// isLastNonEmptyLineInsideFence reports whether the final non-blank line of text sits inside an open or closed fenced
// code block, preventing fenced pseudo-trailers from masquerading as Git trailers.
//
// Parameters:
//   - text: full commit message or PR description text.
//
// Returns:
//   - bool: true when the trailing content is fenced or ends with a closing fence.
func isLastNonEmptyLineInsideFence(text string) bool {

	lines := strings.Split(normalizeNewlines(text), "\n")
	inFence := false
	fenceChar := byte(0)
	fenceLen := 0
	lastWasFenced := false

	for _, line := range lines {
		if m := reFenceLine.FindStringSubmatch(line); m != nil {
			marker := m[2]
			ch := marker[0]
			if !inFence {
				inFence = true
				fenceChar = ch
				fenceLen = len(marker)
				lastWasFenced = true
				continue
			}

			rest := strings.TrimSpace(line[len(m[0]):])
			if ch == fenceChar && len(marker) >= fenceLen && rest == "" {
				inFence = false
				fenceChar = 0
				fenceLen = 0
				lastWasFenced = true
				continue
			}
		}

		if strings.TrimSpace(line) == "" {
			continue
		}

		lastWasFenced = inFence
	}

	return lastWasFenced
}

// parseGitTrailers invokes git interpret-trailers --parse --unfold on text after rejecting fenced trailing blocks.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - git: Git client.
//   - text: commit message or PR description text.
//
// Returns:
//   - []string: parsed trailing trailer lines.
//   - error: non-nil if git interpret-trailers fails.
func parseGitTrailers(ctx context.Context, git *GitClient, text string) ([]string, error) {

	normalized := normalizeNewlines(text)
	if isLastNonEmptyLineInsideFence(normalized) {
		return nil, nil
	}

	tmpPath, cleanup, err := writeTempFile("git-deliver-pr-trailers", ".txt", []byte(normalized))
	if err != nil {
		return nil, newRefusal("TempFileError", fmt.Sprintf("Cannot write temp file for trailer parsing: %v", err))
	}
	defer cleanup()

	res, err := runCommand(ctx, git.WorkDir(), "Parsing Git trailers", false,
		"git", "interpret-trailers", "--parse", "--unfold", tmpPath)
	if err != nil {
		return nil, err
	}

	raw := strings.TrimSpace(normalizeNewlines(string(res.Stdout)))
	if raw == "" {
		return nil, nil
	}

	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}

	return out, nil
}

// parseIssueEntry reads one manifest issue entry: a positive JSON integer naming an issue in repo, or a JSON string
// "owner/repo#number" naming an issue in any repository. A string naming repo itself yields the plain number.
//
// Parameters:
//   - raw: the entry's JSON text.
//   - repo: canonical owner/repo slug of the delivery.
//   - field: manifest field name for refusal text.
//
// Returns:
//   - int: the issue number in repo, or 0 when the entry names another repository.
//   - *IssueRef: the issue in another repository, or nil when the entry names repo.
//   - error: refusal when the entry is neither form or its number is not positive.
func parseIssueEntry(raw json.RawMessage, repo, field string) (int, *IssueRef, error) {

	text := bytes.TrimSpace(raw)
	refuse := func() error {
		return newRefusal("InvalidManifest",
			fmt.Sprintf("Manifest %s entry %s must be a positive issue number or \"owner/repo#number\".", field, text))
	}

	if len(text) > 0 && text[0] == '"' {
		var ref string
		if err := json.Unmarshal(text, &ref); err != nil {
			return 0, nil, refuse()
		}

		m := reIssueRef.FindStringSubmatch(ref)
		if m == nil {
			return 0, nil, refuse()
		}

		num, err := strconv.Atoi(m[2])
		if err != nil {
			return 0, nil, refuse()
		}

		if strings.EqualFold(m[1], repo) {
			return num, nil, nil
		}

		return 0, &IssueRef{Repository: m[1], Number: num}, nil
	}

	var num int
	if err := json.Unmarshal(text, &num); err != nil || len(text) == 0 || text[0] == 'n' {
		return 0, nil, refuse()
	}

	if num <= 0 {
		return 0, nil, newRefusal("InvalidManifest",
			fmt.Sprintf("Manifest %s contains non-positive issue number %d.", field, num))
	}

	return num, nil, nil
}

// parseIssueList reads a manifest issue list whose entries are positive integers or "owner/repo#number" strings.
//
// Parameters:
//   - raws: the list's entries as JSON text.
//   - repo: canonical owner/repo slug of the delivery.
//   - field: manifest field name for refusal text.
//
// Returns:
//   - []int: sorted issue numbers in repo (never nil).
//   - []IssueRef: issues in other repositories, sorted by repository then number.
//   - error: refusal on an invalid or duplicated entry.
func parseIssueList(raws []json.RawMessage, repo, field string) ([]int, []IssueRef, error) {

	nums := make([]int, 0, len(raws))
	var refs []IssueRef

	for _, raw := range raws {
		num, ref, err := parseIssueEntry(raw, repo, field)
		if err != nil {
			return nil, nil, err
		}

		if ref == nil {
			if hasInt(nums, num) {
				return nil, nil, newRefusal("InvalidManifest",
					fmt.Sprintf("Manifest %s duplicates issue #%d.", field, num))
			}

			nums = append(nums, num)
			continue
		}

		if hasIssueRef(refs, *ref) {
			return nil, nil, newRefusal("InvalidManifest",
				fmt.Sprintf("Manifest %s duplicates issue %s.", field, ref))
		}

		refs = append(refs, *ref)
	}

	sort.Ints(nums)
	sort.Slice(refs, func(i, j int) bool {
		left, right := strings.ToLower(refs[i].Repository), strings.ToLower(refs[j].Repository)
		if left != right {
			return left < right
		}

		return refs[i].Number < refs[j].Number
	})

	return nums, refs, nil
}

// validateManifestFiles verifies all declared manifest file paths, digests, and deletion flags.
//
// Parameters:
//   - rawFiles: raw manifest file entries.
//
// Returns:
//   - []ManifestFile: validated file entries.
//   - error: refusal on empty list, duplicate path, unsafe path, or invalid digest/delete combination.
func validateManifestFiles(rawFiles []rawManifestFile) ([]ManifestFile, error) {

	if len(rawFiles) == 0 {
		return nil, newRefusal("InvalidManifest", "Manifest files list must be non-empty.")
	}

	seen := make(map[string]struct{}, len(rawFiles))
	out := make([]ManifestFile, 0, len(rawFiles))

	for _, rf := range rawFiles {
		if err := validateRepoRelativePath(rf.Path); err != nil {
			return nil, err
		}

		if _, dup := seen[rf.Path]; dup {
			return nil, newRefusal("InvalidManifest", fmt.Sprintf("Manifest duplicates file path %q.", rf.Path))
		}
		seen[rf.Path] = struct{}{}

		if rf.Delete {
			if rf.Sha256 != "" {
				return nil, newRefusal("InvalidManifest",
					fmt.Sprintf("Manifest entry %q sets both delete=true and sha256.", rf.Path))
			}
		} else {
			if !reSha256Hex.MatchString(rf.Sha256) {
				return nil, newRefusal("InvalidManifest",
					fmt.Sprintf("Manifest entry %q must specify a 64-char lowercase hex sha256 or delete=true.", rf.Path))
			}
		}

		out = append(out, ManifestFile(rf))
	}

	return out, nil
}

// validateRepoRelativePath enforces safe literal repository-relative POSIX paths (no traversal, .git, or control chars).
//
// Parameters:
//   - relPath: candidate repository-relative path.
//
// Returns:
//   - error: refusal if the path is unsafe or malformed.
func validateRepoRelativePath(relPath string) error {

	if relPath == "" || strings.HasPrefix(relPath, "/") || strings.HasSuffix(relPath, "/") {
		return newRefusal("InvalidManifest", fmt.Sprintf("Manifest path %q must be a relative POSIX file path.", relPath))
	}

	if strings.Contains(relPath, "\\") {
		return newRefusal("InvalidManifest", fmt.Sprintf("Manifest path %q must use '/' separators, not '\\'.", relPath))
	}

	for _, r := range relPath {
		if r < 0x20 || r == 0x7f {
			return newRefusal("InvalidManifest", fmt.Sprintf("Manifest path %q contains control characters.", relPath))
		}
	}

	for _, seg := range strings.Split(relPath, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.EqualFold(seg, ".git") {
			return newRefusal("InvalidManifest", fmt.Sprintf("Manifest path %q contains forbidden segment %q.", relPath, seg))
		}
	}

	return nil
}

// hasDisallowedTrailers reports whether text contains Signed-off-by: or Assisted-by: trailers either as trailing Git
// trailers or as prose lines outside fenced code blocks.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - git: Git client used for git interpret-trailers.
//   - text: commit message or raw PR body text.
//
// Returns:
//   - bool: true when a Signed-off-by: or Assisted-by: trailer is present outside code fences.
func hasDisallowedTrailers(ctx context.Context, git *GitClient, text string) bool {

	prose := extractMarkdownProse(text)
	for _, line := range strings.Split(prose, "\n") {
		trimmed := strings.TrimSpace(line)
		if reSignedOffBy.MatchString(trimmed) || reAssistedBy.MatchString(trimmed) {
			return true
		}
	}

	if trailers, err := parseGitTrailers(ctx, git, text); err == nil {
		for _, t := range trailers {
			if reSignedOffBy.MatchString(t) || reAssistedBy.MatchString(t) {
				return true
			}
		}
	}

	return false
}

// endregion
