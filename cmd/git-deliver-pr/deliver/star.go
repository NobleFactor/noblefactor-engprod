// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// StarClient runs star, without a shell, in one working directory.
type StarClient struct {
	dir string // working directory for star
}

// region EXPORTED METHODS

// region Behaviors

// Fallible actions

// CheckAccess checks, before any other request, that the GitHub sign-in has every permission finish needs on account's
// issues, projects and repositories. star makes the check, `star github access check`, so the one list of what each kind
// of work needs, and the words that say how to add what is missing, are star's (#741, #742).
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - account: the organization or user that owns the repository.
//   - command: the command the messages name, for the user to run again.
//
// Returns:
//   - error: AccessMissing, with star's words, when the sign-in falls short; StarMissing when star is not on PATH; or
//     AccessNotChecked when star could not make the check.
func (s *StarClient) CheckAccess(ctx context.Context, account, command string) error {

	if _, err := exec.LookPath("star"); err != nil {
		return newRefusal("StarMissing", "star checks the GitHub sign-in for finish, and it is not on PATH. "+
			"Install devlore-cli, which has it: https://github.com/NobleFactor/devlore-cli#readme")
	}

	res, err := runCommand(ctx, s.dir, "Checking the GitHub sign-in", true,
		"star", "github", "access", "check", account, "--for", "write", "--command", command, "--silent", "--output", "none")
	if err != nil {
		return err
	}

	if res.ExitCode == 0 {
		return nil
	}

	// star prints where its command stopped, then what it said.
	text := strings.TrimSpace(normalizeNewlines(string(res.Stderr)))
	if _, said, found := strings.Cut(text, "Error in fail: "); found {
		return newRefusal("AccessMissing", said)
	}

	return newRefusal("AccessNotChecked", fmt.Sprintf("star could not check the GitHub sign-in (exit %d): %s\n"+
		"Its GitHub commands come with noblefactor-engprod's layer; writ deploy brings them up to date.", res.ExitCode, text))
}

// endregion

// endregion
