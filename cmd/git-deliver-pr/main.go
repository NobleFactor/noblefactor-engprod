// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

// Command git-deliver-pr records a merged pull request and closes its branch.
package main

import (
	"os"

	"github.com/NobleFactor/noblefactor-engprod/cmd/git-deliver-pr/deliver"
)

func main() {

	cmd := deliver.NewRootCmd()

	if err := deliver.ValidateCommandLine(cmd, os.Args[1:]); err != nil {
		os.Exit(deliver.ExitCode(err))
	}

	if err := cmd.Execute(); err != nil {
		os.Exit(deliver.ExitCode(err))
	}
}
