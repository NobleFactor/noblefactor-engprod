// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package assignment

import (
	"errors"
	"regexp"
	"strings"
)

// The role keys that session records, assignment markers and state directories spell.
const (
	Designer Role = "designer" // designs the Schedule's work
	Planner  Role = "planner"  // plans the Schedule's work
	Coder    Role = "coder"    // implements the Schedule's work
	Reviewer Role = "reviewer" // reviews the Schedule's work
	Auditor  Role = "auditor"  // audits the Schedule's work for compliance
)

var (
	// errRole is returned for every spelling that names no role.
	errRole = errors.New("use designer, planner, coder, reviewer, or auditor (Compliance auditor)")

	// roleNames maps each role key to the name that session titles and prompts use.
	roleNames = map[Role]string{
		Designer: "Designer",
		Planner:  "Planner",
		Coder:    "Coder",
		Reviewer: "Reviewer",
		Auditor:  "Compliance auditor",
	}

	// rolePages maps each role key to its page in the handbook's agents directory.
	rolePages = map[Role]string{
		Designer: "designer.md",
		Planner:  "planner.md",
		Coder:    "coder.md",
		Reviewer: "reviewer.md",
		Auditor:  "auditor.md",
	}

	// roleSeparators matches the runs of white space and underscores that a role spelling folds into one hyphen.
	roleSeparators = regexp.MustCompile(`[` + spaceCharacters + `_]+`)
)

// Role is a role key: designer, planner, coder, reviewer or auditor.
type Role string

// region EXPORTED METHODS

// region State management

// Name returns the role's display name, as session titles and prompts spell it.
//
// Returns:
//   - string: the display name; empty for a value that is not a role key
func (r Role) Name() string {

	return roleNames[r]
}

// Page returns the file name of the role's page in the handbook's agents directory.
//
// Returns:
//   - string: the page's file name; empty for a value that is not a role key
func (r Role) Page() string {

	return rolePages[r]
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// ParseRole returns the role key a spelling names, in any case, with whitespace or underscores for hyphens.
//
// "Compliance auditor" and "compliance-auditor" name the auditor role.
//
// Parameters:
//   - value: the spelling to parse
//
// Returns:
//   - Role: the role key
//   - error: non-nil when the spelling names no role
func ParseRole(value string) (Role, error) {

	key := roleSeparators.ReplaceAllString(strings.ToLower(strings.TrimFunc(value, IsSpace)), "-")
	if key == "compliance-auditor" {
		return Auditor, nil
	}
	if _, ok := roleNames[Role(key)]; !ok {
		return "", errRole
	}

	return Role(key), nil
}

// endregion
