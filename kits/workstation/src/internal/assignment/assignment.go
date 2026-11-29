// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

// Package assignment defines a role assignment and how it is spelled: role and schedule keys, the session titles that
// name an assignment, the marker that opens an initialization prompt, and the prompt itself.
package assignment

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	// spaceCharacters lists, for a regular-expression class, the characters Python's \s matches in a str pattern:
	// Unicode white space and the ASCII information separators. Go's \s matches only ASCII white space.
	spaceCharacters = `\t\n\v\f\r\x1c-\x1f\x85\p{Z}`

	// space is the regular-expression class of the characters spaceCharacters lists.
	space = `[` + spaceCharacters + `]`
)

var (
	// errSchedule is returned for every value that names no schedule.
	errSchedule = errors.New("use owner/repository#number or its GitHub issue URL")

	// legacyTitlePattern matches the earlier session-title form: "<owner/repository>#<number> | <Role>: <label>".
	legacyTitlePattern = regexp.MustCompile(`(?i)^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)` + space + `*#([1-9][0-9]*)` +
		space + `*\|` + space + `*(Designer|Planner|Coder|Reviewer|Compliance auditor|Auditor):` + space + `*(.+)$`)

	// markerPattern matches the assignment marker at the start of an initialization prompt.
	markerPattern = regexp.MustCompile(`^NobleFactor role assignment\nschedule: ([^\n]+)\nrole: ([^\n]+)\n`)

	// scheduleIssuePattern matches the GitHub issue URL of a schedule.
	scheduleIssuePattern = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/issues/([1-9][0-9]*)/?$`)

	// schedulePattern matches a schedule key, "<owner/repository>#<number>", with optional space before the "#".
	schedulePattern = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)` + space + `*#([1-9][0-9]*)$`)

	// titlePattern matches the session-title form, "<owner/repository>#<number> | <title> | <Role>", and the form
	// before it, which put a space before the "#". The title is everything between the first " | " and the last,
	// exactly as written, so a "Schedule:" that opens it is part of it.
	titlePattern = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)` + space + `*#([1-9][0-9]*)` +
		` \| (.*) \| ([^|]+)$`)
)

// Assignment names the Schedule and role that one native session serves.
type Assignment struct {
	Schedule string // schedule key: owner/repository#number
	Role     Role   // role key
	Label    string // the Schedule's title, exactly as written; empty when a marker, not a title, names the assignment
}

// region EXPORTED METHODS

// region Behaviors

// Names reports whether the assignment names the schedule, compared without regard to case, and the role.
//
// Parameters:
//   - schedule: schedule key
//   - role: role key
//
// Returns:
//   - bool: true when both match
func (a Assignment) Names(schedule string, role Role) bool {

	return strings.EqualFold(a.Schedule, schedule) && a.Role == role
}

// endregion

// endregion

// region EXPORTED FUNCTIONS

// IsSpace reports whether a character is white space as Python's str.strip and str.isspace define it: Unicode white
// space and the ASCII information separators, U+001C through U+001F.
//
// Parameters:
//   - r: the character
//
// Returns:
//   - bool: true when the character is white space
func IsSpace(r rune) bool {

	return unicode.IsSpace(r) || ('\x1c' <= r && r <= '\x1f')
}

// IsTitle reports whether a session title has the session-title form, whether or not its role is known.
//
// Parameters:
//   - title: the session title
//
// Returns:
//   - bool: true when the title has the form "<owner/repository>#<number> | <title> | <Role>", with or without a
//     space before the "#"
func IsTitle(title string) bool {

	return titlePattern.MatchString(title)
}

// Marker returns the assignment marker that opens an initialization prompt and identifies the session it creates.
//
// Parameters:
//   - schedule: schedule key
//   - role: role key
//
// Returns:
//   - string: the marker, three newline-terminated lines
func Marker(schedule string, role Role) string {

	return "NobleFactor role assignment\nschedule: " + schedule + "\nrole: " + string(role) + "\n"
}

// ParseMarker returns the assignment named by the marker at the start of text.
//
// Parameters:
//   - text: the first user message of a native session
//
// Returns:
//   - Assignment: the marked assignment, with an empty label
//   - bool: true when text begins with a marker
//   - error: non-nil when the marker names an invalid schedule or role
func ParseMarker(text string) (Assignment, bool, error) {

	match := markerPattern.FindStringSubmatch(text)
	if match == nil {
		return Assignment{}, false, nil
	}
	schedule, err := ParseSchedule(match[1])
	if err != nil {
		return Assignment{}, false, err
	}
	role, err := ParseRole(match[2])
	if err != nil {
		return Assignment{}, false, err
	}

	return Assignment{Schedule: schedule, Role: role}, true, nil
}

// ParseSchedule returns the schedule key that a key or a GitHub issue URL names.
//
// Parameters:
//   - value: "owner/repository#number", optionally with space before the "#", or the issue's GitHub URL
//
// Returns:
//   - string: the schedule key, "owner/repository#number"
//   - error: non-nil when the value names no schedule or its owner or repository is "." or ".."
func ParseSchedule(value string) (string, error) {

	value = strings.TrimFunc(value, IsSpace)
	match := scheduleIssuePattern.FindStringSubmatch(value)
	if match == nil {
		match = schedulePattern.FindStringSubmatch(value)
	}
	if match == nil || slices.ContainsFunc(strings.Split(match[1], "/"), func(part string) bool {
		return part == "." || part == ".."
	}) {
		return "", errSchedule
	}

	return match[1] + "#" + match[2], nil
}

// ParseTitle returns the assignment that a session title names, in the session-title form or the earlier one.
//
// Parameters:
//   - title: the native session title
//
// Returns:
//   - Assignment: the named assignment and the Schedule's title, exactly as the session title carries it
//   - bool: true when the title names an assignment; false for any other title, including one with an unknown role
func ParseTitle(title string) (Assignment, bool) {

	if match := titlePattern.FindStringSubmatch(title); match != nil {
		role, err := ParseRole(match[4])
		if err != nil {
			return Assignment{}, false
		}
		return Assignment{Schedule: match[1] + "#" + match[2], Role: role, Label: match[3]}, true
	}
	if match := legacyTitlePattern.FindStringSubmatch(title); match != nil {
		role, err := ParseRole(match[3])
		if err != nil {
			return Assignment{}, false
		}
		return Assignment{Schedule: match[1] + "#" + match[2], Role: role, Label: match[4]}, true
	}

	return Assignment{}, false
}

// SplitSchedule returns the repository and the issue number of a schedule key.
//
// Parameters:
//   - schedule: schedule key, "owner/repository#number"
//
// Returns:
//   - string: "owner/repository"
//   - string: the issue number
func SplitSchedule(schedule string) (string, string) {

	repository, number, _ := strings.Cut(schedule, "#")
	return repository, number
}

// Title returns the session title for an assignment: "<owner/repository>#<number> | <title> | <Role>", the Schedule's
// title exactly as given. Nothing is added to it or taken from it: a Schedule's issue title opens with "Schedule:" by
// convention, and then so does the title.
//
// Parameters:
//   - schedule: schedule key
//   - label: the Schedule's title
//   - role: role key
//
// Returns:
//   - string: the session title
func Title(schedule string, label string, role Role) string {

	return schedule + " | " + label + " | " + role.Name()
}

// endregion
