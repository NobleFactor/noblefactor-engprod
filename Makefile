# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2025 Noble Factor. All rights reserved.

# The gates CI runs, one target each, and check, which runs them all and then the tests, so a local run and CI are one
# command (#268). CI installs the tools; locally they come from the package manager. GNU make 3.82 or later, for
# .ONESHELL.
#
# Build-Sandbox is not a gate and CI does not run it: it builds the agentic workstation's sandbox kit (#514).

SHELL := bash
.SHELLFLAGS := -o errexit -o nounset -o pipefail -c
.ONESHELL:
.DEFAULT_GOAL := help

# This Makefile's own directory, with a trailing slash. `make -C` and recursive invocations change the working
# directory, so a recipe addressing a file in the repository resolves it through this rather than through a relative
# path: Build-Sandbox copies from the worktree this Makefile is in, wherever make started.
PROJECT_ROOT := $(dir $(realpath $(firstword $(MAKEFILE_LIST))))

.PHONY: Build-Sandbox check frontmatter help powershell shell-lint spelling starlark test

help: ## Show the targets
	awk 'BEGIN { FS = ":.*## " } /^[A-Za-z-]+:.*## / { printf "  %-14s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

check: frontmatter spelling shell-lint powershell starlark test ## Run every gate CI runs, then the tests

# Enforces docs/documentation-standards.md, which this repository defines for the whole organization. Two document
# families, one rule: a document declaring `type` is a catalog document and takes decision statuses; one without is a
# working document and takes the lifecycle statuses from docs/plans/TEMPLATE.md.
frontmatter: ## Check every document's frontmatter
	./.github/scripts/Test-Frontmatter.sh

# Four checks per tracked .ps1, in .github/scripts/Test-PowerShell.ps1: the shebang and no BOM, the parser,
# [CmdletBinding()] with param() on every function, and PSScriptAnalyzer with the organization's settings
# (Home/common/.config/PSScriptAnalyzer).
powershell: ## Check every PowerShell script
	pwsh -NoProfile -File ./.github/scripts/Test-PowerShell.ps1

# The same gate the personal repository runs, so a script valid there is valid here: shfmt for form, shellcheck for
# substance, and shellcheck follows Declare-BashScript through -P (.github/scripts/shell-lint.sh).
shell-lint: ## Format-check and lint every shell script
	./.github/scripts/shell-lint.sh

# Prose is the product here. codespell has a low false-positive rate; new exceptions go in .github/codespell-ignore, one
# word per line. --builtin carries codespell's own default, clear and rare, plus en-GB_to_en-US (#234): naming the
# locale dictionary alone would drop the other two. The one skipped document is #234's own plan. Its subject is the
# difference between the two spellings, so it has to contain both, and a sweep over it turns its rename table into a
# tautology. That is one file named here, not a word exempted repository-wide. The files are what git tracks, as the
# frontmatter and shell gates' are, so a local run checks what CI checks and nothing git ignores, such as a worktree's
# scratch folder (ruled 2026-11-06); codespell walking the tree reads .gitignore not at all.
spelling: ## Check the prose
	git ls-files -z -- . ':!:*.svg' ':!:*.wasm' ':!:*.lock' ':!:docs/plans/fix/234-prose-is-not-checked-for.md' |
		xargs --null --no-run-if-empty codespell --builtin clear,rare,en-GB_to_en-US --ignore-words .github/codespell-ignore

# buildifier is Bazel's formatter and linter for the language and knows nothing of devlore's provider surface; it
# catches formatting, unused variables, confusing names and missing docstrings, and passes a well-formed call to a
# method that does not exist. The resolution checker that would catch that is a Go built-in (devlore-cli#721); this is
# the interim, ruled 2026-09-05. The two disabled warnings are buildifier's Google-docstring completeness rules;
# one-line docstrings are the house style. The files are the Starlark files git tracks, for the reason spelling gives.
starlark: ## Format-check and lint every Starlark file
	git ls-files -z -- '*.star' |
		xargs --null --no-run-if-empty buildifier -mode=check -lint=warn \
			-warnings=-function-docstring-args,-function-docstring-return

# Every test under tests/ that this platform runs (#312): on macOS and Linux every test but the PowerShell ones, through
# bin/Test-Here; on Windows the PowerShell tests, through bin/Test-Here.ps1. With HOSTS, the same on each host
# named, through bin/Test-OnHosts: here for a name that is this machine's, and over ssh, on a copy of this working
# tree, for any other, as in make test HOSTS="Danoble-MBP-A danoble-ud24-1.local danoble-wd11-3.local".
test: ## Run every test under tests/, here, or on each host HOSTS names
ifdef HOSTS
	./bin/Test-OnHosts $(HOSTS)
else ifeq ($(OS),Windows_NT)
	pwsh -NoProfile -NonInteractive -File ./bin/Test-Here.ps1
else
	./bin/Test-Here
endif

# The workstation sandbox kit, kits/workstation. sbx builds a kit with the kit's own directory as its build context, and
# a recipe cannot copy from outside its context (kit spec v3, §4), so the files the image takes from the layers are
# copied from this worktree, through PROJECT_ROOT, into the kit's staging/ directory first, each at its path under the
# home directory, and the recipe copies staging/ into the home directory whole. staging/ is emptied first, so it holds
# these files and no others. sbx kit validate then builds the kit and checks it against the kit spec and sbx's platform
# requirements.
SANDBOX_HOME_FILES := \
	Home/common/.local/bin/Declare-BashScript \
	Home/common/.local/share/shell/functions/Set-Environment \
	Home/common.Unix/.local/bin/New-CodeWorkspace \
	Home/common.Unix/.local/share/bash-completion/completions/New-CodeWorkspace \
	Home/common.Unix/.local/share/man/man1/New-CodeWorkspace.1

Build-Sandbox: ## Build the workstation sandbox kit and check it
	rm -rf "$(PROJECT_ROOT)kits/workstation/staging"
	for file in $(SANDBOX_HOME_FILES); do
		target="$(PROJECT_ROOT)kits/workstation/staging/$${file#Home/*/}"
		mkdir -p "$$(dirname "$$target")"
		cp "$(PROJECT_ROOT)$$file" "$$target"
	done
	sbx kit validate "$(PROJECT_ROOT)kits/workstation"
