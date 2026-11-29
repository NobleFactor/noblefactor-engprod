// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Start-AgentSession attaches the terminal to the one native agent session that serves a role on a Schedule, starting
// the agent host's daemon, and creating the session first, when needed.
//
// Repeated launches reuse the same native session. With --check, it prints the daemon's state and the session's
// identity as JSON and starts, creates, renames and attaches nothing.
//
// Usage:
//
//	Start-AgentSession --host=claude --role=Coder --schedule=NobleFactor/noblefactor-engprod#551
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/assignment"
	"github.com/NobleFactor/noblefactor-engprod/kits/workstation/src/internal/host"
)

const (
	// description summarizes the program above the flags that --help lists.
	description = "Control-plane prototype: reuse a daemon and one native session per host/Schedule/role."

	// epilog follows the flags that --help lists.
	epilog = "Examples: --role auditor --schedule NobleFactor/noblefactor-engprod#551. Repeated launches reuse the " +
		"same native session. --check never starts a daemon or creates a session."

	// errorPrefix opens every launch failure the program reports.
	errorPrefix = "Role launcher: "

	// programName names the program in its help and its command-line errors.
	programName = "Start-AgentSession"
)

var (
	// errUsage marks a command-line error that has already been reported with the program's help.
	errUsage = errors.New("usage")
)

// options are the launch options parsed from the command line.
type options struct {
	check         bool            // inspect only: start, create, rename and attach nothing
	directory     string          // working directory for a new session
	handbook      string          // published shared handbook directory
	host          string          // agy, claude, codex or opencode
	model         string          // model for a new session; empty for the host's default
	role          assignment.Role // role key
	schedule      string          // schedule key
	scheduleTitle string          // Schedule title for a new assignment, used as written
	workspace     string          // workspace root, which holds scratch/role-sessions
}

// main runs one launch and exits with its status.
func main() {

	os.Exit(start(os.Args[1:]))
}

// region HELPER FUNCTIONS

// parseOptions parses the command line into launch options, with their paths resolved.
//
// Parameters:
//   - arguments: the command-line arguments, without the program name
//   - output: where help and command-line errors are written
//
// Returns:
//   - options: the parsed options
//   - error: flag.ErrHelp when help was requested; errUsage, wrapped, when an argument is invalid or a required one
//     is missing; otherwise non-nil when the home or working directory is unknown
func parseOptions(arguments []string, output io.Writer) (options, error) {

	home, err := os.UserHomeDir()
	if err != nil {
		return options{}, err
	}
	directory, err := os.Getwd()
	if err != nil {
		return options{}, err
	}

	parsed := options{directory: directory, workspace: filepath.Join(home, "Workspace", "NobleFactor")}
	flags := flag.NewFlagSet(programName, flag.ContinueOnError)
	flags.SetOutput(output)
	flags.Usage = func() { printUsage(flags, output) }

	flags.BoolVar(&parsed.check, "check", false,
		"Inspect daemon and identity without starting, creating, renaming or attaching")
	flags.StringVar(&parsed.directory, "directory", parsed.directory,
		"Working directory for a NEW agent (default: current directory)")
	flags.StringVar(&parsed.handbook, "handbook", "",
		"Published shared handbook directory (default: <workspace>/noblefactor-engprod/docs/engineering)")
	flags.Func("host", "agy, claude, codex or opencode", func(value string) error {
		if !slices.Contains(host.Names, value) {
			return fmt.Errorf("invalid choice: %q (choose from %s)", value, strings.Join(host.Names, ", "))
		}
		parsed.host = value
		return nil
	})
	flags.StringVar(&parsed.model, "model", "",
		"Optional model for a NEW agent; existing agents keep their configured model")
	flags.Func("role", "designer, planner, coder, reviewer, auditor; 'Compliance auditor' is also accepted",
		func(value string) (err error) {
			parsed.role, err = assignment.ParseRole(value)
			return err
		})
	flags.Func("schedule", "owner/repository#number or a GitHub issue URL", func(value string) (err error) {
		parsed.schedule, err = assignment.ParseSchedule(value)
		return err
	})
	flags.StringVar(&parsed.scheduleTitle, "schedule-title", "",
		"Optional Schedule title for a new assignment, used as written; otherwise read existing names or star")
	flags.StringVar(&parsed.workspace, "workspace", parsed.workspace,
		"Workspace root holding scratch/role-sessions (default: ~/Workspace/NobleFactor)")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options{}, err
		}
		return options{}, fmt.Errorf("%w: %w", errUsage, err)
	}
	if flags.NArg() > 0 {
		return options{}, reportUsage(flags, output, "unrecognized arguments: "+strings.Join(flags.Args(), " "))
	}
	var missing []string
	if parsed.host == "" {
		missing = append(missing, "--host")
	}
	if parsed.role == "" {
		missing = append(missing, "--role")
	}
	if parsed.schedule == "" {
		missing = append(missing, "--schedule")
	}
	if len(missing) > 0 {
		return options{}, reportUsage(flags, output, "the following arguments are required: "+
			strings.Join(missing, ", "))
	}

	parsed.workspace = resolvePath(parsed.workspace, home)
	if parsed.handbook == "" {
		parsed.handbook = filepath.Join(parsed.workspace, "noblefactor-engprod", "docs", "engineering")
	}
	parsed.handbook = resolvePath(parsed.handbook, home)
	parsed.directory = resolvePath(parsed.directory, home)

	return parsed, nil
}

// printUsage writes the program's help: a usage line, its summary, every flag but the internal --host, and examples.
//
// Parameters:
//   - flags: the program's flags
//   - output: where the help is written
func printUsage(flags *flag.FlagSet, output io.Writer) {

	fmt.Fprintf(output, "usage: %s --role ROLE --schedule SCHEDULE [flags]\n\n%s\n\nflags:\n", programName,
		description)
	fmt.Fprintf(output, "  -h, --help\n        show this help message and exit\n")
	flags.VisitAll(func(entry *flag.Flag) {
		if entry.Name == "host" {
			return
		}
		name := "--" + entry.Name
		if boolean, ok := entry.Value.(interface{ IsBoolFlag() bool }); !ok || !boolean.IsBoolFlag() {
			name += " " + strings.ToUpper(strings.ReplaceAll(entry.Name, "-", "_"))
		}
		fmt.Fprintf(output, "  %s\n        %s\n", name, entry.Usage)
	})
	fmt.Fprintf(output, "\n%s\n", epilog)
}

// reportUsage writes a command-line error followed by the program's help.
//
// Parameters:
//   - flags: the program's flags
//   - output: where the error and the help are written
//   - message: the error
//
// Returns:
//   - error: errUsage, wrapped with the message
func reportUsage(flags *flag.FlagSet, output io.Writer, message string) error {

	fmt.Fprintln(output, message)
	flags.Usage()

	return fmt.Errorf("%w: %s", errUsage, message)
}

// resolvePath returns a path with a leading ~ expanded and made absolute, with its symbolic links resolved when the
// path exists. A path that does not exist is returned absolute but otherwise as given.
//
// Parameters:
//   - path: the path to resolve
//   - home: the home directory that ~ names
//
// Returns:
//   - string: the resolved path
func resolvePath(path string, home string) string {

	if path == "~" {
		path = home
	} else if rest, ok := strings.CutPrefix(path, "~/"); ok {
		path = filepath.Join(home, rest)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return absolute
	}

	return resolved
}

// start runs one launch.
//
// Parameters:
//   - arguments: the command-line arguments, without the program name
//
// Returns:
//   - int: the exit status: 0 on success or help, 1 when the launch fails, 2 on a command-line error
func start(arguments []string) int {

	parsed, err := parseOptions(arguments, os.Stderr)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errUsage):
		return 2
	case err != nil:
		fmt.Fprintln(os.Stderr, errorPrefix+err.Error())
		return 1
	}
	if strings.ContainsAny(parsed.scheduleTitle, "\n\r|") {
		fmt.Fprintln(os.Stderr, errorPrefix+"the Schedule title must be one line without a vertical bar")
		return 1
	}

	adapter, err := host.New(parsed.host, host.Config{Directory: parsed.directory, Handbook: parsed.handbook,
		Model: parsed.model, Role: parsed.role, Schedule: parsed.schedule, Workspace: parsed.workspace})
	if err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+err.Error())
		return 1
	}
	defer adapter.Close()

	if err := (&launcher{host: adapter, options: parsed}).run(); err != nil {
		fmt.Fprintln(os.Stderr, errorPrefix+err.Error())
		return 1
	}

	return 0
}

// endregion
