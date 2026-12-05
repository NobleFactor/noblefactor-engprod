// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Noble Factor. All rights reserved.

package deliver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
)

const deliveryPolicyPath = ".github/delivery-policy.json"

// Policy represents the Owner-approved repository delivery policy loaded from origin/<target> or a bootstrap file.
type Policy struct {
	SchemaVersion   int      // schema version (must be 1)
	Repository      string   // owner/repo governed by this policy
	DefaultTarget   string   // default base branch declared by repository policy
	Workflow        string   // exact GitHub Actions workflow path (e.g. .github/workflows/ci.yaml)
	RequiredChecks  []string // required check job names
	GateCommand     []string // selected platform gate command argv (no shell)
	ScheduleProject string   // GitHub Schedule project title
	PolicySha256    string   // raw-byte SHA-256 of the loaded policy JSON
	Source          string   // provenance string (origin/<target> or bootstrap)
}

// region EXPORTED FUNCTIONS

// LoadApprovedPolicy loads and validates the repository delivery policy from fetched origin/<target> (preferred) or
// an explicit external bootstrap file when no policy exists on origin/<target> yet.
//
// Parameters:
//   - ctx: context carrying optional deadline.
//   - git: Git client bound to the worktree.
//   - expectedRepo: expected owner/repo slug.
//   - targetBranch: target branch name.
//   - targetTipOID: freshly fetched origin/<target> commit OID.
//   - forbiddenDirs: repository/worktree directories forbidden for external bootstrap files.
//   - bootstrapPath: optional external bootstrap policy file path.
//
// Returns:
//   - Policy: validated delivery policy.
//   - error: refusal if policy is missing, invalid, or conflicts with origin/<target>.
func LoadApprovedPolicy(
	ctx context.Context,
	git *GitClient,
	expectedRepo, targetBranch, targetTipOID string,
	forbiddenDirs []string,
	bootstrapPath string,
) (Policy, error) {

	entry, err := git.CommitTreeEntry(ctx, targetTipOID, deliveryPolicyPath)
	if err != nil {
		return Policy{}, err
	}

	if entry.Present {
		if bootstrapPath != "" {
			return Policy{}, newRefusal("BootstrapPolicyNotAllowed",
				fmt.Sprintf("Owner-approved %s already exists on origin/%s; --bootstrap-policy is refused.",
					deliveryPolicyPath, targetBranch))
		}

		if entry.Type != "blob" || !reSha1Hex.MatchString(entry.OID) {
			return Policy{}, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("%s on origin/%s is not a regular blob (%s).", deliveryPolicyPath, targetBranch, entry.Type))
		}

		raw, blobErr := git.CatFileBlob(ctx, entry.OID)
		if blobErr != nil {
			return Policy{}, blobErr
		}

		return parseDeliveryPolicyBytesForOS(raw, expectedRepo, fmt.Sprintf("origin/%s@%s", targetBranch, targetTipOID), runtime.GOOS)
	}

	if strings.TrimSpace(bootstrapPath) == "" {
		return Policy{}, newRefusal("DeliveryPolicyMissing",
			fmt.Sprintf("No Owner-approved %s exists on origin/%s yet; supply --bootstrap-policy <external-path> once during bootstrap.",
				deliveryPolicyPath, targetBranch))
	}

	canon, err := confirmExternalPath(bootstrapPath, forbiddenDirs, "Bootstrap policy", true)
	if err != nil {
		return Policy{}, err
	}

	raw, err := os.ReadFile(canon)
	if err != nil {
		return Policy{}, newRefusal("BootstrapPolicyUnreadable",
			fmt.Sprintf("Cannot read bootstrap policy %q: %v", canon, err))
	}

	return parseDeliveryPolicyBytesForOS(raw, expectedRepo, "bootstrap:"+canon, runtime.GOOS)
}

// endregion

// region SUPPORTING TYPES

type rawDeliveryPolicy struct {
	SchemaVersion   int             `json:"schema_version"`
	Repository      string          `json:"repository"`
	DefaultTarget   string          `json:"default_target"`
	ScheduleProject string          `json:"schedule_project"`
	Workflow        string          `json:"workflow"`
	Gate            json.RawMessage `json:"gate"`
	RequiredChecks  []string        `json:"required_checks"`
}

type rawPlatformGate struct {
	Unix    []string `json:"unix"`
	Windows []string `json:"windows"`
}

// endregion

// region HELPER FUNCTIONS

// parseDeliveryPolicyBytesForOS strictly validates raw delivery policy JSON bytes and selects the gate argv for goos.
//
// Parameters:
//   - raw: raw policy JSON bytes.
//   - expectedRepo: expected owner/repo slug.
//   - source: provenance description.
//   - goos: target runtime.GOOS value used to select unix vs windows gate.
//
// Returns:
//   - Policy: validated policy value.
//   - error: refusal on schema or field violation.
func parseDeliveryPolicyBytesForOS(raw []byte, expectedRepo, source, goos string) (Policy, error) {

	var doc rawDeliveryPolicy
	if err := decodeStrictJSON(raw, &doc); err != nil {
		return Policy{}, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) is invalid JSON or has unrecognized fields: %v", source, err))
	}

	if doc.SchemaVersion != 1 {
		return Policy{}, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) schema_version must be 1, got %d.", source, doc.SchemaVersion))
	}

	if doc.Repository != expectedRepo {
		return Policy{}, newRefusal("PolicyRepositoryMismatch",
			fmt.Sprintf("Delivery policy (%s) governs %q, not %q.", source, doc.Repository, expectedRepo))
	}

	if doc.DefaultTarget != "" {
		if strings.TrimSpace(doc.DefaultTarget) != doc.DefaultTarget ||
			strings.ContainsAny(doc.DefaultTarget, " \t\r\n\\") ||
			strings.Contains(doc.DefaultTarget, "..") {
			return Policy{}, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) default_target %q is not a valid branch name.", source, doc.DefaultTarget))
		}
	}

	if err := validateWorkflowPath(doc.Workflow, source); err != nil {
		return Policy{}, err
	}

	if len(doc.RequiredChecks) == 0 {
		return Policy{}, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) must declare at least one required check.", source))
	}

	seenChecks := make(map[string]struct{}, len(doc.RequiredChecks))
	for _, check := range doc.RequiredChecks {
		if strings.TrimSpace(check) == "" || check != strings.TrimSpace(check) {
			return Policy{}, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) contains an empty or whitespace-padded check name %q.", source, check))
		}

		if _, dup := seenChecks[check]; dup {
			return Policy{}, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) duplicates required check %q.", source, check))
		}

		seenChecks[check] = struct{}{}
	}

	gateCmd, err := parsePolicyGate(doc.Gate, goos, source)
	if err != nil {
		return Policy{}, err
	}

	if strings.TrimSpace(doc.ScheduleProject) == "" {
		return Policy{}, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) must declare schedule_project.", source))
	}

	return Policy{
		SchemaVersion:   doc.SchemaVersion,
		Repository:      doc.Repository,
		DefaultTarget:   doc.DefaultTarget,
		Workflow:        doc.Workflow,
		RequiredChecks:  doc.RequiredChecks,
		GateCommand:     gateCmd,
		ScheduleProject: doc.ScheduleProject,
		PolicySha256:    sha256Bytes(raw),
		Source:          source,
	}, nil
}

// parsePolicyGate parses gate as either a single argv array or a {unix, windows} map and returns the argv for goos.
//
// Parameters:
//   - raw: raw JSON value of the policy "gate" field.
//   - goos: target runtime.GOOS value ("windows" selects windows; all other values select unix).
//   - source: provenance description for refusal text.
//
// Returns:
//   - []string: selected gate command argv.
//   - error: refusal if gate is missing, malformed, or contains empty argv elements.
func parsePolicyGate(raw json.RawMessage, goos, source string) ([]string, error) {

	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) must declare gate as an argv array or {unix, windows} map.", source))
	}

	switch trimmed[0] {
	case '[':
		var argv []string
		if err := decodeStrictJSON(trimmed, &argv); err != nil {
			return nil, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) gate array is invalid: %v", source, err))
		}

		if err := validateGateArgv(argv, "gate", source); err != nil {
			return nil, err
		}

		return argv, nil
	case '{':
		var pm rawPlatformGate
		if err := decodeStrictJSON(trimmed, &pm); err != nil {
			return nil, newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) gate object is invalid or has unrecognized keys: %v", source, err))
		}

		if err := validateGateArgv(pm.Unix, "gate.unix", source); err != nil {
			return nil, err
		}

		if err := validateGateArgv(pm.Windows, "gate.windows", source); err != nil {
			return nil, err
		}

		if goos == "windows" {
			return pm.Windows, nil
		}

		return pm.Unix, nil
	default:
		return nil, newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) gate must be an argv array or {unix, windows} object.", source))
	}
}

// validateGateArgv verifies that argv is a non-empty command argument vector with no empty tokens.
//
// Parameters:
//   - argv: candidate command argv slice.
//   - label: policy field label for error reporting.
//   - source: provenance description.
//
// Returns:
//   - error: refusal when argv is empty or contains empty elements.
func validateGateArgv(argv []string, label, source string) error {

	if len(argv) == 0 || strings.TrimSpace(argv[0]) == "" {
		return newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) %s must be a non-empty argv list.", source, label))
	}

	for _, tok := range argv {
		if tok == "" {
			return newRefusal("InvalidDeliveryPolicy",
				fmt.Sprintf("Delivery policy (%s) %s contains an empty argument.", source, label))
		}
	}

	return nil
}

// validateWorkflowPath verifies that workflow is a safe repository-relative .github/workflows/*.yml|yaml path.
//
// Parameters:
//   - workflow: workflow path declared in policy.
//   - source: provenance description for refusal text.
//
// Returns:
//   - error: refusal if the workflow path is invalid.
func validateWorkflowPath(workflow, source string) error {

	if !strings.HasPrefix(workflow, ".github/workflows/") ||
		(!strings.HasSuffix(workflow, ".yml") && !strings.HasSuffix(workflow, ".yaml")) {
		return newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) workflow %q must be a .github/workflows/*.yml or .yaml path.", source, workflow))
	}

	if strings.Contains(workflow, "\\") || strings.Contains(workflow, "..") || strings.Contains(workflow, "\x00") {
		return newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) workflow %q contains forbidden path characters.", source, workflow))
	}

	base := strings.TrimPrefix(workflow, ".github/workflows/")
	if base == "" || strings.Contains(base, "/") {
		return newRefusal("InvalidDeliveryPolicy",
			fmt.Sprintf("Delivery policy (%s) workflow %q must lie directly under .github/workflows/.", source, workflow))
	}

	return nil
}

// endregion
