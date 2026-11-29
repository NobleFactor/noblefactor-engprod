// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Package command runs the external commands the launcher depends on, to completion and within a time limit,
// capturing their output.
package command

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	// DefaultTimeout bounds a command for which the launcher names no other limit.
	DefaultTimeout = 45 * time.Second

	// waitDelay bounds the wait for a command's output once it has exited or been killed, for the case in which a
	// process it started still holds its output open.
	waitDelay = 5 * time.Second
)

// Result is a finished command's output and exit status.
type Result struct {
	ExitCode int    // exit status; -1 when a signal ended the command
	Stderr   string // standard error
	Stdout   string // standard output
}

// region EXPORTED METHODS

// region Behaviors

// Text returns the command's standard output followed by its standard error.
//
// Returns:
//   - string: standard output, then standard error
func (r Result) Text() string {

	return r.Stdout + r.Stderr
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// Output runs a command and returns its standard output, failing when the command exits nonzero.
//
// Parameters:
//   - dir: the command's working directory
//   - timeout: the limit on the command's run
//   - name: the command's binary
//   - args: the command's arguments
//
// Returns:
//   - string: standard output
//   - error: non-nil when the command cannot start, exceeds its timeout or exits nonzero; a nonzero exit's error
//     names the command and carries its standard error and standard output
func Output(dir string, timeout time.Duration, name string, args ...string) (string, error) {

	result, err := Run(dir, timeout, name, args...)
	if err != nil {
		return "", err
	}
	if result.ExitCode != 0 {
		return "", fmt.Errorf("command failed: %s\n%s%s", describe(name, args), result.Stderr, result.Stdout)
	}

	return result.Stdout, nil
}

// Run runs a command to completion and returns its output and exit status.
//
// The command inherits the launcher's standard input. A nonzero exit status is reported in the result, not as an
// error.
//
// Parameters:
//   - dir: the command's working directory
//   - timeout: the limit on the command's run; the command is killed when it is reached
//   - name: the command's binary
//   - args: the command's arguments
//
// Returns:
//   - Result: the command's output and exit status
//   - error: non-nil when the command cannot start or exceeds its timeout
func Run(dir string, timeout time.Duration, name string, args ...string) (Result, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var stdout, stderr strings.Builder
	process := exec.CommandContext(ctx, name, args...)
	process.Dir = dir
	process.Stdin = os.Stdin
	process.Stdout = &stdout
	process.Stderr = &stderr
	process.WaitDelay = waitDelay

	err := process.Run()
	if ctx.Err() != nil {
		return Result{}, fmt.Errorf("command timed out after %s: %s", timeout, describe(name, args))
	}
	var exitError *exec.ExitError
	if err != nil && !errors.As(err, &exitError) && !errors.Is(err, exec.ErrWaitDelay) {
		return Result{}, err
	}

	return Result{ExitCode: process.ProcessState.ExitCode(), Stderr: stderr.String(), Stdout: stdout.String()}, nil
}

// endregion

// region HELPER FUNCTIONS

// describe returns the first four words of a command line, which is how failure messages name a command.
//
// Parameters:
//   - name: the command's binary
//   - args: the command's arguments
//
// Returns:
//   - string: the binary and up to three of its arguments, separated by spaces
func describe(name string, args []string) string {

	words := append([]string{name}, args...)
	return strings.Join(words[:min(4, len(words))], " ")
}

// endregion
