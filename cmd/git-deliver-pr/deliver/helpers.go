// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/NobleFactor/devlore-cli/pkg/iox"
)

const (
	maxBudgetSeconds = 1800
	sha1HexLen       = 40
	sha256HexLen     = 64
)

var (
	reSha1Hex     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	reSha256Hex   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	reRepoSlug    = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	reGitHubSSH   = regexp.MustCompile(`^git@github\.com:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?$`)
	reGitHubHTTPS = regexp.MustCompile(`^(?:https|ssh)://(?:[^@/]+@)?github\.com[:/]([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+?)(?:\.git)?/?$`)
	rePositiveInt = regexp.MustCompile(`^[1-9][0-9]*$`)
)

// refusalError represents a fail-closed refusal carrying a stable identifier and BSD sysexits exit code.
type refusalError struct {
	ID       string // stable refusal identifier
	Message  string // human-readable refusal message
	ExitCode int    // process exit code (ExitError=1, ExitUsage=64, etc.)
}

// Error formats the refusal message for display.
//
// Returns:
//   - string: refusal message prefixed with its identifier.
func (e *refusalError) Error() string {

	return fmt.Sprintf("%s: %s", e.ID, e.Message)
}

// cmdResult holds captured output and exit status from an external subprocess.
type cmdResult struct {
	Stdout   []byte // raw standard output bytes
	Stderr   []byte // raw standard error bytes
	ExitCode int    // process exit code
}

// canonicalPath resolves rawPath to an absolute canonical physical path, evaluating symlinks on the longest existing
// ancestor so non-existent leaf targets resolve through parent symlinks.
//
// Parameters:
//   - rawPath: filesystem path to canonicalize.
//
// Returns:
//   - string: canonical absolute path.
//   - error: non-nil if the path is empty or cannot be resolved.
func canonicalPath(rawPath string) (string, error) {

	if strings.TrimSpace(rawPath) == "" {
		return "", newRefusal("EmptyPath", "Path must not be empty.")
	}

	abs, err := filepath.Abs(rawPath)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path %q: %w", rawPath, err)
	}

	var tail []string
	cur := abs

	for {
		resolved, evalErr := filepath.EvalSymlinks(cur)
		if evalErr == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Clean(filepath.Join(parts...)), nil
		}

		if !errors.Is(evalErr, os.ErrNotExist) {
			return "", fmt.Errorf("resolve symlinks for %q: %w", cur, evalErr)
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(abs), nil
		}

		tail = append([]string{filepath.Base(cur)}, tail...)
		cur = parent
	}
}

// canonicalPathsEqual compares two paths for identity, accounting for case-insensitive volumes on macOS and Windows.
//
// Parameters:
//   - left: first filesystem path.
//   - right: second filesystem path.
//
// Returns:
//   - bool: true when both paths resolve to the same canonical location.
func canonicalPathsEqual(left, right string) bool {

	lCanon, err := canonicalPath(left)
	if err != nil {
		return false
	}

	rCanon, err := canonicalPath(right)
	if err != nil {
		return false
	}

	if lCanon == rCanon {
		return true
	}

	if isVolumeCaseInsensitive(lCanon) || isVolumeCaseInsensitive(rCanon) {
		return strings.EqualFold(lCanon, rCanon)
	}

	return false
}

// confirmExternalPath verifies that rawPath resolves strictly outside every directory in forbiddenDirs and optionally
// refuses a symlink leaf.
//
// Parameters:
//   - rawPath: path to verify.
//   - forbiddenDirs: directories that must not contain rawPath.
//   - description: human-readable label for refusal messages.
//   - refuseSymlinkLeaf: when true, refuse if the target leaf itself is a symlink.
//
// Returns:
//   - string: canonicalized external path.
//   - error: refusal when the path lies inside a forbidden directory or violates symlink policy.
func confirmExternalPath(rawPath string, forbiddenDirs []string, description string, refuseSymlinkLeaf bool) (string, error) {

	if strings.TrimSpace(rawPath) == "" {
		return "", newRefusal("InvalidExternalPath", fmt.Sprintf("%s path must not be empty.", description))
	}

	abs, err := filepath.Abs(rawPath)
	if err != nil {
		return "", newRefusal("InvalidExternalPath", fmt.Sprintf("%s path %q cannot be resolved: %v", description, rawPath, err))
	}

	if refuseSymlinkLeaf {
		info, lstatErr := os.Lstat(abs)
		if lstatErr == nil && (info.Mode()&os.ModeSymlink) != 0 {
			return "", newRefusal("ExternalPathSymlink",
				fmt.Sprintf("%s %q must not be a symlink.", description, rawPath))
		}
	}

	canon, err := canonicalPath(abs)
	if err != nil {
		return "", newRefusal("InvalidExternalPath", fmt.Sprintf("%s path %q cannot be canonicalized: %v", description, rawPath, err))
	}

	for _, dir := range forbiddenDirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}

		if isPathInsideDir(canon, dir) {
			return "", newRefusal("PathInsideForbiddenDirectory",
				fmt.Sprintf("%s %q resolves inside forbidden repository/worktree directory %q; move it outside.",
					description, canon, dir))
		}
	}

	return canon, nil
}

// decodeStrictJSON decodes raw JSON bytes into dst while rejecting unknown fields or trailing tokens.
//
// Parameters:
//   - raw: raw JSON bytes.
//   - dst: pointer to destination struct.
//
// Returns:
//   - error: non-nil if JSON is malformed, contains unknown keys, or has trailing data.
func decodeStrictJSON(raw []byte, dst any) error {

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}

	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON content")
	}

	return nil
}

// flipASCIIFirstLetter flips the case of the first ASCII letter in name, returning empty string if none exists.
//
// Parameters:
//   - name: filename segment to transform.
//
// Returns:
//   - string: transformed segment, or empty string if no ASCII letter is present.
func flipASCIIFirstLetter(name string) string {

	b := []byte(name)
	for i, ch := range b {
		if ch >= 'a' && ch <= 'z' {
			b[i] = ch - ('a' - 'A')
			return string(b)
		}

		if ch >= 'A' && ch <= 'Z' {
			b[i] = ch + ('a' - 'A')
			return string(b)
		}
	}

	return ""
}

// formatUTCISO formats a timestamp in canonical UTC ISO-8601 form (YYYY-MM-DDTHH:MM:SSZ).
//
// Parameters:
//   - t: time value to format.
//
// Returns:
//   - string: formatted UTC timestamp.
func formatUTCISO(t time.Time) string {

	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// hasInt reports whether slice contains target.
//
// Parameters:
//   - slice: candidate integers.
//   - target: integer to look for.
//
// Returns:
//   - bool: true if target is present.
func hasInt(slice []int, target int) bool {

	for _, item := range slice {
		if item == target {
			return true
		}
	}

	return false
}

// hasString reports whether slice contains target by exact case-sensitive equality.
//
// Parameters:
//   - slice: candidate strings.
//   - target: string to look for.
//
// Returns:
//   - bool: true if target is present.
func hasString(slice []string, target string) bool {

	for _, item := range slice {
		if item == target {
			return true
		}
	}

	return false
}

// isPathInsideDir reports whether target equals dir or lies beneath dir after canonicalization.
//
// Parameters:
//   - target: candidate file or directory path.
//   - dir: ancestor directory path.
//
// Returns:
//   - bool: true when target is equal to or inside dir.
func isPathInsideDir(target, dir string) bool {

	tCanon, err := canonicalPath(target)
	if err != nil {
		return false
	}

	dCanon, err := canonicalPath(dir)
	if err != nil {
		return false
	}

	if isVolumeCaseInsensitive(dCanon) || isVolumeCaseInsensitive(tCanon) {
		tCmp := strings.ToLower(tCanon)
		dCmp := strings.ToLower(dCanon)
		if tCmp == dCmp {
			return true
		}

		prefix := dCmp
		if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
			prefix += string(os.PathSeparator)
		}

		return strings.HasPrefix(tCmp, prefix)
	}

	if tCanon == dCanon {
		return true
	}

	prefix := dCanon
	if !strings.HasSuffix(prefix, string(os.PathSeparator)) {
		prefix += string(os.PathSeparator)
	}

	return strings.HasPrefix(tCanon, prefix)
}

// isVolumeCaseInsensitive probes whether the filesystem holding path treats filenames case-insensitively.
//
// Parameters:
//   - path: path on the target volume.
//
// Returns:
//   - bool: true on Windows or when a case-flipped existing path matches os.SameFile.
func isVolumeCaseInsensitive(path string) bool {

	if runtime.GOOS == "windows" {
		return true
	}

	cur := path
	for {
		info, err := os.Stat(cur)
		if err == nil {
			base := filepath.Base(cur)
			flipped := flipASCIIFirstLetter(base)
			if flipped != "" && flipped != base {
				alt := filepath.Join(filepath.Dir(cur), flipped)
				altInfo, altErr := os.Stat(alt)
				if altErr == nil && os.SameFile(info, altInfo) {
					return true
				}
			}

			parent := filepath.Dir(cur)
			if parent == cur {
				return runtime.GOOS == "darwin"
			}

			cur = parent
			continue
		}

		parent := filepath.Dir(cur)
		if parent == cur {
			return runtime.GOOS == "darwin"
		}

		cur = parent
	}
}

// newRefusal creates a fail-closed refusalError with ExitError (1).
//
// Parameters:
//   - id: stable refusal identifier.
//   - message: human-readable explanation.
//
// Returns:
//   - error: populated refusalError.
func newRefusal(id, message string) error {

	return &refusalError{ID: id, Message: message, ExitCode: ExitError}
}

// newUsageError creates a CLI usage refusalError with BSD sysexits EX_USAGE (64).
//
// Parameters:
//   - message: human-readable usage error.
//
// Returns:
//   - error: populated refusalError with ExitUsage (64).
func newUsageError(message string) error {

	return &refusalError{ID: "UsageError", Message: message, ExitCode: ExitUsage}
}

// normalizeNewlines converts CRLF and CR line endings to LF.
//
// Parameters:
//   - text: input string.
//
// Returns:
//   - string: string using LF line endings only.
func normalizeNewlines(text string) string {

	s := strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "")
}

// parseGitHubRepository extracts canonical "owner/repo" from a GitHub SSH or HTTPS remote URL.
//
// Parameters:
//   - remoteURL: remote URL string to parse.
//
// Returns:
//   - string: "owner/repo" slug.
//   - error: non-nil if remoteURL is not a valid GitHub repository URL.
func parseGitHubRepository(remoteURL string) (string, error) {

	trimmed := strings.TrimSpace(remoteURL)
	if m := reGitHubSSH.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}

	if m := reGitHubHTTPS.FindStringSubmatch(trimmed); m != nil {
		return m[1], nil
	}

	return "", newRefusal("UnsupportedOrigin",
		fmt.Sprintf("Remote URL %q is not a supported GitHub SSH or HTTPS URL.", remoteURL))
}

// parsePositiveIntEnv reads an optional positive integer environment override and enforces an optional hard ceiling.
//
// Parameters:
//   - name: environment variable name.
//   - defaultVal: value used when unset or empty.
//   - maxVal: hard upper bound when > 0.
//
// Returns:
//   - int: validated positive integer.
//   - error: refusal if malformed or above maxVal.
func parsePositiveIntEnv(name string, defaultVal, maxVal int) (int, error) {

	raw := os.Getenv(name)
	if raw == "" {
		return defaultVal, nil
	}

	if !rePositiveInt.MatchString(raw) {
		return 0, newRefusal("InvalidTimingOverride",
			fmt.Sprintf("Environment override %s=%q must be a positive integer.", name, raw))
	}

	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, newRefusal("InvalidTimingOverride",
			fmt.Sprintf("Environment override %s=%q is out of range.", name, raw))
	}

	if maxVal > 0 && val > maxVal {
		return 0, newRefusal("InvalidTimingOverride",
			fmt.Sprintf("Environment override %s=%d exceeds the hard maximum of %d seconds (30-minute deadline); overrides may only shorten the deadline.",
				name, val, maxVal))
	}

	return val, nil
}

// resolveCallerPath resolves a CLI or environment path against the caller's original working directory.
//
// Parameters:
//   - rawPath: path supplied by the caller.
//   - baseDir: caller's initial working directory.
//
// Returns:
//   - string: absolute resolved path, or empty string when rawPath is empty.
func resolveCallerPath(rawPath, baseDir string) string {

	if strings.TrimSpace(rawPath) == "" {
		return ""
	}

	if filepath.IsAbs(rawPath) {
		return filepath.Clean(rawPath)
	}

	return filepath.Clean(filepath.Join(baseDir, rawPath))
}

// runCommand executes an external binary directly without a shell, honoring ctx deadline before and during execution.
//
// Parameters:
//   - ctx: context carrying optional monotonic deadline.
//   - dir: working directory for the subprocess (empty inherits current directory).
//   - operation: human-readable operation name for refusal messages.
//   - allowFailure: when true, non-zero exit codes return cmdResult with nil error (except deadline expiry).
//   - name: executable name or path.
//   - args: exact argument vector.
//
// Returns:
//   - cmdResult: captured stdout, stderr, and exit code.
//   - error: non-nil on deadline expiry, spawn failure, or non-zero exit when allowFailure is false.
func runCommand(ctx context.Context, dir, operation string, allowFailure bool, name string, args ...string) (cmdResult, error) {

	if ctx.Err() != nil {
		return cmdResult{}, newRefusal("DeadlineExceeded",
			fmt.Sprintf("Hard readiness deadline exceeded before starting %s.", operation))
	}

	cmd := exec.CommandContext(ctx, name, args...)
	configureCommandCancel(cmd)
	if dir != "" {
		cmd.Dir = dir
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Run()
	if ctx.Err() != nil {
		return cmdResult{Stdout: stdoutBuf.Bytes(), Stderr: stderrBuf.Bytes(), ExitCode: -1},
			newRefusal("DeadlineExceeded", fmt.Sprintf("Hard readiness deadline exceeded during %s.", operation))
	}

	res := cmdResult{
		Stdout:   stdoutBuf.Bytes(),
		Stderr:   stderrBuf.Bytes(),
		ExitCode: 0,
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			if allowFailure {
				return res, nil
			}

			detail := strings.TrimSpace(stderrBuf.String())
			if detail == "" {
				detail = strings.TrimSpace(stdoutBuf.String())
			}

			return res, newRefusal("CommandFailed",
				fmt.Sprintf("%s failed (exit %d): %s", operation, res.ExitCode, detail))
		}

		return res, newRefusal("CommandLaunchFailed",
			fmt.Sprintf("Could not start %s (%s): %v", name, operation, err))
	}

	return res, nil
}

// sha256AsGitStores returns the SHA-256 digest of a worktree path as Git stores it: a symbolic link's target, read
// without following the link, or a regular file's bytes. On Windows a link's `\` separators become `/`, as Git reads a
// link back there. A link that Git checked out as a plain file, as it does when core.symlinks is false, holds its
// target as its bytes, so both forms give the same digest.
//
// Parameters:
//   - path: worktree path to hash.
//
// Returns:
//   - string: lowercase hex SHA-256 digest.
//   - bool: true when path is a symbolic link.
//   - error: non-nil when path cannot be read or is neither a regular file nor a symbolic link.
func sha256AsGitStores(path string) (string, bool, error) {

	info, err := os.Lstat(path)
	if err != nil {
		return "", false, err
	}

	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		if err != nil {
			return "", true, err
		}

		if runtime.GOOS == "windows" {
			target = strings.ReplaceAll(target, `\`, "/")
		}

		return sha256Text(target), true, nil
	}

	if !info.Mode().IsRegular() {
		return "", false, errors.New("it is neither a regular file nor a symbolic link")
	}

	digest, err := sha256File(path)
	return digest, false, err
}

// sha256Bytes returns the lowercase 64-character hex SHA-256 digest of data.
//
// Parameters:
//   - data: raw byte slice.
//
// Returns:
//   - string: lowercase hex SHA-256 digest.
func sha256Bytes(data []byte) string {

	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// sha256File streams a file from disk and returns its lowercase 64-character hex SHA-256 digest.
//
// Parameters:
//   - path: path to regular file.
//
// Returns:
//   - string: lowercase hex SHA-256 digest.
//   - error: non-nil if the file cannot be read.
func sha256File(path string) (_ string, err error) {

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer iox.Close(&err, f)

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// sha256Text returns the lowercase 64-character hex SHA-256 digest of UTF-8 text.
//
// Parameters:
//   - text: string to hash.
//
// Returns:
//   - string: lowercase hex SHA-256 digest.
func sha256Text(text string) string {

	return sha256Bytes([]byte(text))
}

// splitGitNulRecords splits NUL-delimited Git output into non-empty records without lossy quote parsing.
//
// Parameters:
//   - raw: raw stdout bytes from a Git -z command.
//
// Returns:
//   - []string: slice of raw record strings.
func splitGitNulRecords(raw []byte) []string {

	if len(raw) == 0 {
		return nil
	}

	parts := bytes.Split(raw, []byte{0})
	records := make([]string, 0, len(parts))

	for _, p := range parts {
		if len(p) == 0 {
			continue
		}

		records = append(records, string(p))
	}

	return records
}

// writeTempFile writes content to a private temporary file with 0o600 permissions and returns its path and cleanup fn.
//
// Parameters:
//   - prefix: filename prefix.
//   - ext: filename extension including dot.
//   - content: raw bytes to write.
//
// Returns:
//   - string: path to the temporary file.
//   - func(): cleanup closure removing the file.
//   - error: non-nil on creation or write error.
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
