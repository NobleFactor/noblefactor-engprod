// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2025-2026 Noble Factor. All rights reserved.

package assignment

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

const (
	// commandmentsPage is the handbook page that every role's prompt includes.
	commandmentsPage = "commandments.md"
)

// Source identifies one shared role resource that an initialization prompt includes.
type Source struct {
	Source string `json:"source"` // path of the resource file
	SHA256 string `json:"sha256"` // hexadecimal SHA-256 digest of the text the prompt includes
}

// region EXPORTED FUNCTIONS

// Prompt returns the initialization prompt for one role assignment and the shared role resources it includes.
//
// The prompt opens with the assignment marker, so the session it creates can be found again from its first message.
// It then states the assignment and its limits and includes the handbook's commandments and the role's page.
//
// Parameters:
//   - handbook: published shared handbook directory, holding agents/commandments.md and the role pages
//   - schedule: schedule key
//   - role: role key
//   - title: the session's exact title
//
// Returns:
//   - string: the prompt
//   - []Source: the shared role resources the prompt includes
//   - error: non-nil when a resource cannot be read
func Prompt(handbook string, schedule string, role Role, title string) (string, []Source, error) {

	pieces := []string{
		Marker(schedule, role),
		"Owner: David Noble\nSession name: " + title,
		"You are assigned to the " + role.Name() + " role for Schedule " + schedule + ".",
		"This initializes your assignment. Acknowledge it and wait for the Owner's work request. Do not call tools, " +
			"delegate, change files, post comments, or start work during initialization.",
		"At the start of work, read applicable host/repository instructions and restore the Schedule using star " +
			"github schedule get " + schedule + ". Role assignment grants no Git, publication, merge, or cross-worker " +
			"communication authority. Work in an approved worktree; canonical clones are read-only for development.",
		"Keep the exact session name for attribution. Host, model, role, conversation and attached terminal are " +
			"distinct.",
		"The Owner requests compliance audits on demand. A future commit trigger may request an audit after " +
			"successful pre-commit checks; it is not installed or enabled by the handbook, and universal blocking " +
			"remains deferred pending separate Owner approval. The auditor checks every changed file and all assets " +
			"that might be affected, including code, tests, designs, plans, documentation, help, completions and man " +
			"pages. Audit findings cite requirements and evidence. Establish the actual auditor and builder model " +
			"families before claiming independence.",
	}

	sources := make([]Source, 0, 2)
	for _, page := range []string{commandmentsPage, role.Page()} {
		path := filepath.Join(handbook, "agents", page)
		text, err := os.ReadFile(path)
		if err != nil {
			return "", nil, err
		}
		digest := sha256.Sum256(text)
		sources = append(sources, Source{Source: path, SHA256: hex.EncodeToString(digest[:])})
		pieces = append(pieces, "Shared role resource: "+path+"\n\n"+string(text))
	}

	return strings.Join(pieces, "\n\n"), sources, nil
}

// endregion
