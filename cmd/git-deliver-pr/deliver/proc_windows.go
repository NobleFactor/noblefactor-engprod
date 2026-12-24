// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

//go:build windows

package deliver

import (
	"os/exec"
	"time"
)

// configureCommandCancel bounds pipe-wait delay on Windows so child processes holding stdout/stderr cannot overrun
// context deadlines.
//
// Parameters:
//   - cmd: command prepared by exec.CommandContext.
func configureCommandCancel(cmd *exec.Cmd) {

	cmd.WaitDelay = 50 * time.Millisecond
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
}
