// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package host

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var (
	// permissionPattern matches the wording with which a command reports that the operating system refused it access.
	permissionPattern = regexp.MustCompile(`(?i)permission denied|operation not permitted|EACCES|EPERM`)
)

// formatUUID returns sixteen bytes in canonical UUID form.
//
// Parameters:
//   - value: the UUID's sixteen bytes
//
// Returns:
//   - string: lowercase hexadecimal digits, hyphenated 8-4-4-4-12
func formatUUID(value []byte) string {

	digits := hex.EncodeToString(value)
	return digits[0:8] + "-" + digits[8:12] + "-" + digits[12:16] + "-" + digits[16:20] + "-" + digits[20:32]
}

// newUUID returns a random, version 4 UUID in canonical form.
//
// Returns:
//   - string: the UUID
//   - error: non-nil when the system's random source fails
func newUUID() (string, error) {

	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	value[6] = value[6]&0x0f | 0x40
	value[8] = value[8]&0x3f | 0x80

	return formatUUID(value), nil
}

// permissionFailure reports whether a command's output says that the operating system refused it access.
//
// Parameters:
//   - text: the command's standard output and standard error
//
// Returns:
//   - bool: true when the output reports a permission failure
func permissionFailure(text string) bool {

	return permissionPattern.MatchString(text)
}

// uuidText returns a UUID in canonical form, accepting the spellings Python's uuid.UUID accepts: braces, a urn:uuid:
// prefix, hyphens anywhere, and either case.
//
// Parameters:
//   - value: the UUID as a host reported it
//
// Returns:
//   - string: lowercase hexadecimal digits, hyphenated 8-4-4-4-12
//   - error: non-nil when the value is not 32 hexadecimal digits once its decorations are removed
func uuidText(value string) (string, error) {

	digits := strings.ReplaceAll(strings.ReplaceAll(value, "urn:", ""), "uuid:", "")
	digits = strings.ReplaceAll(strings.Trim(digits, "{}"), "-", "")
	decoded, err := hex.DecodeString(digits)
	if err != nil || len(decoded) != 16 {
		return "", fmt.Errorf("badly formed hexadecimal UUID string: %q", value)
	}

	return formatUUID(decoded), nil
}
