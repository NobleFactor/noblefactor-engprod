// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

//go:build unix

package deliver

import (
	"os/exec"
	"syscall"
	"time"
)

// configureCommandCancel places cmd in its own process group so context cancellation terminates the entire process
// tree and bounds pipe-wait delay so grandchildren holding stdout/stderr cannot overrun the deadline.
//
// Parameters:
//   - cmd: command prepared by exec.CommandContext.
func configureCommandCancel(cmd *exec.Cmd) {

	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 50 * time.Millisecond
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			return cmd.Process.Kill()
		}
		return nil
	}
}
