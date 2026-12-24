// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var (
	reSha1Hex     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	reGitHubSSH   = regexp.MustCompile(`^git@github\.com:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?$`)
	reGitHubHTTPS = regexp.MustCompile(`^(?:https|ssh)://(?:[^@/]+@)?github\.com[:/]([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?/?$`)
	rePositiveInt = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// refusalError is a refusal carrying a stable identifier and a BSD sysexits exit code.
type refusalError struct {
	ID       string // stable refusal identifier
	Message  string // human-readable refusal message
	ExitCode int    // process exit code (ExitError=1, ExitUsage=64, etc.)
}

// Error formats the refusal for display.
//
// Returns:
//   - string: the refusal message prefixed with its identifier.
func (e *refusalError) Error() string {

	return fmt.Sprintf("%s: %s", e.ID, e.Message)
}

// cmdResult holds the output and exit status of a subprocess.
type cmdResult struct {
	Stdout   []byte // standard output
	Stderr   []byte // standard error
	ExitCode int    // exit code
}

// formatUTCISO formats a time in UTC ISO-8601 form (YYYY-MM-DDTHH:MM:SSZ).
//
// Parameters:
//   - t: the time to format.
//
// Returns:
//   - string: the formatted time.
func formatUTCISO(t time.Time) string {

	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// newRefusal creates a refusal that exits with ExitError (1).
//
// Parameters:
//   - id: stable refusal identifier.
//   - message: human-readable explanation.
//
// Returns:
//   - error: the refusal.
func newRefusal(id, message string) error {

	return &refusalError{ID: id, Message: message, ExitCode: ExitError}
}

// newUsageError creates a command-line usage refusal that exits with ExitUsage (64).
//
// Parameters:
//   - message: human-readable usage error.
//
// Returns:
//   - error: the refusal.
func newUsageError(message string) error {

	return &refusalError{ID: "UsageError", Message: message, ExitCode: ExitUsage}
}

// normalizeNewlines converts CRLF and CR line endings to LF.
//
// Parameters:
//   - text: input text.
//
// Returns:
//   - string: the text with LF line endings only.
func normalizeNewlines(text string) string {

	s := strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "")
}

// parseGitHubRepository extracts "owner/repo" from a GitHub SSH or HTTPS remote URL.
//
// Parameters:
//   - remoteURL: the remote URL.
//
// Returns:
//   - string: the "owner/repo" slug.
//   - error: UnsupportedOrigin when remoteURL is not a GitHub repository URL.
func parseGitHubRepository(remoteURL string) (string, error) {

	trimmed := strings.TrimSpace(remoteURL)
	if m := reGitHubSSH.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}

	if m := reGitHubHTTPS.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}

	return "", newRefusal("UnsupportedOrigin",
		fmt.Sprintf("Remote URL %q is not a GitHub SSH or HTTPS URL.", trimmed))
}

// runCommand runs a program directly, without a shell, and captures its output.
//
// Parameters:
//   - ctx: context whose cancellation stops the program.
//   - dir: working directory, or empty for the current one.
//   - operation: what the command does, for refusal messages.
//   - allowFailure: when true, a non-zero exit returns its result with a nil error.
//   - name: the program.
//   - args: its arguments.
//
// Returns:
//   - cmdResult: its output and exit code.
//   - error: non-nil when it is interrupted, cannot start, or exits non-zero and allowFailure is false.
func runCommand(ctx context.Context, dir, operation string, allowFailure bool, name string, args ...string) (cmdResult, error) {

	if ctx.Err() != nil {
		return cmdResult{}, newRefusal("Interrupted", fmt.Sprintf("Interrupted before %s.", operation))
	}

	cmd := exec.CommandContext(ctx, name, args...)
	configureCommandCancel(cmd)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	res := cmdResult{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if ctx.Err() != nil {
		res.ExitCode = -1
		return res, newRefusal("Interrupted", fmt.Sprintf("Interrupted during %s.", operation))
	}

	if err == nil {
		return res, nil
	}

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return res, newRefusal("CommandLaunchFailed", fmt.Sprintf("Could not start %s (%s): %v", name, operation, err))
	}

	res.ExitCode = exitErr.ExitCode()
	if allowFailure {
		return res, nil
	}

	detail := strings.TrimSpace(stderr.String())
	if detail == "" {
		detail = strings.TrimSpace(stdout.String())
	}

	return res, newRefusal("CommandFailed", fmt.Sprintf("%s failed (exit %d): %s", operation, res.ExitCode, detail))
}

// sha256Text returns the lowercase hex SHA-256 digest of text.
//
// Parameters:
//   - text: the text to hash.
//
// Returns:
//   - string: the digest.
func sha256Text(text string) string {

	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// splitGitNulRecords splits NUL-delimited git output into its non-empty records.
//
// Parameters:
//   - raw: output of a git command run with -z.
//
// Returns:
//   - []string: the records.
func splitGitNulRecords(raw []byte) []string {

	var records []string
	for _, p := range bytes.Split(raw, []byte{0}) {
		if len(p) > 0 {
			records = append(records, string(p))
		}
	}

	return records
}

// withoutGitHubCoAuthors removes the block GitHub adds to the end of a squash merge's message: a paragraph of
// Co-authored-by lines, with the line of dashes GitHub can put above it. A message that does not end with such a
// paragraph comes back unchanged, so Co-authored-by lines in the sign-off paragraph itself stay where they are.
//
// Parameters:
//   - message: the commit message.
//
// Returns:
//   - string: the message without that block.
func withoutGitHubCoAuthors(message string) string {

	lines := strings.Split(strings.TrimRight(normalizeNewlines(message), "\n"), "\n")
	blank := func(i int) bool { return strings.TrimSpace(lines[i]) == "" }

	// The Co-authored-by lines: a paragraph of their own, at the end.
	start := len(lines)
	for start > 0 && reCoAuthoredBy.MatchString(strings.TrimSpace(lines[start-1])) {
		start--
	}
	if start == len(lines) || start == 0 || !blank(start-1) {
		return message
	}

	// The blank lines above them, then GitHub's line of dashes and the blank lines above it.
	end := start
	for end > 0 && blank(end-1) {
		end--
	}
	if end > 0 && reDashes.MatchString(strings.TrimSpace(lines[end-1])) {
		end--
		for end > 0 && blank(end-1) {
			end--
		}
	}

	return strings.Join(lines[:end], "\n") + "\n"
}

// writeTempFile writes content to a private temporary file and returns its path and a function that removes it.
//
// Parameters:
//   - prefix: file name prefix.
//   - ext: file name extension, with its dot.
//   - content: the bytes to write.
//
// Returns:
//   - string: the file's path.
//   - func(): removes the file.
//   - error: non-nil when the file cannot be created or written.
func writeTempFile(prefix, ext string, content []byte) (string, func(), error) {

	f, err := os.CreateTemp("", prefix+"-*"+ext)
	if err != nil {
		return "", func() {}, err
	}

	name := f.Name()
	cleanup := func() {
		_ = os.Remove(name)
	}

	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		cleanup()
		return "", func() {}, err
	}

	if _, err := f.Write(content); err != nil {
		_ = f.Close()
		cleanup()
		return "", func() {}, err
	}

	if err := f.Close(); err != nil {
		cleanup()
		return "", func() {}, err
	}

	return name, cleanup, nil
}
