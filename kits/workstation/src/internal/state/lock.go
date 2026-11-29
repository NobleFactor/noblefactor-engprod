// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package state

import (
	"os"
	"path/filepath"
	"syscall"
)

// Lock is an exclusive advisory lock, flock(2), on one lock file, held from Acquire until Release.
type Lock struct {
	file *os.File // the open lock file; closing it releases the lock
}

// region EXPORTED METHODS

// region Behaviors

// Release releases the lock by closing its file.
//
// Returns:
//   - error: non-nil when the file cannot be closed
func (l *Lock) Release() error {

	return l.file.Close()
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// Acquire creates the lock file and its directory when missing, then blocks until it holds the file's exclusive lock.
//
// Parameters:
//   - path: the lock file
//
// Returns:
//   - *Lock: the held lock
//   - error: non-nil when the file cannot be created or locked
func Acquire(path string) (*Lock, error) {

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		_ = file.Close()
		return nil, err
	}

	return &Lock{file: file}, nil
}

// endregion
