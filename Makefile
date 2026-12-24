# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2025-2026 Noble Factor. All rights reserved.

# The gates CI runs, one target each, and check, which runs them all and the tests at once (#718), so a local run and CI
# are one command (#268). Go cross-build and version stamping follow devlore-cli's Makefile model (CGO_ENABLED=0,
# PLATFORM=host|all|<goos>/<goarch>, ldflags into devlore-cli/pkg/application). GNU make 4.4 or later, which honors
# the --jobs set below; an older make runs the targets one at a time.

ifeq ($(OS),Windows_NT)
  GIT_BASH := $(firstword $(wildcard C:/PROGRA~1/Git/bin/bash.exe C:/PROGRA~1/Git/usr/bin/bash.exe \
                                     $(subst \,/,$(LOCALAPPDATA))/Programs/Git/bin/bash.exe))
  ifneq ($(GIT_BASH),)
    SHELL := $(GIT_BASH)
  else
    SHELL := bash
  endif
else
  SHELL := bash
endif
.SHELLFLAGS := -o errexit -o nounset -o pipefail -c
.ONESHELL:
.DEFAULT_GOAL := help

# Each target runs at once with every other it does not depend on, as many at a time as this machine has processors
# (#718), and prints its output whole when it ends. JOBS=1 runs everything one at a time, the tests under tests/
# included. A -j on the command line sets make's own count, and leaves Test-Here's at JOBS.
JOBS ?= $(shell getconf _NPROCESSORS_ONLN 2>/dev/null || echo 1)
# make -n, -t and -q run a line marked +, script-test's, where they run no other: there, : before its command makes
# it run nothing.
make_letters := $(firstword -$(MAKEFLAGS))
dry_run := $(if $(findstring n,$(make_letters))$(findstring t,$(make_letters))$(findstring q,$(make_letters)),:)
MAKEFLAGS += --jobs=$(JOBS) --output-sync=target
ifneq ($(firstword $(sort $(MAKE_VERSION) 4.4)),4.4)
  $(warning GNU make $(MAKE_VERSION) runs these targets one at a time: it honors a Makefile's --jobs from 4.4)
endif

## PARAMETERS

DEVLORE_VERSION ?= develop

VERSION ?= $(shell git describe --tags --match "v*" --always 2>/dev/null || echo "dev")
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE ?= $(shell TZ=UTC git log -1 --format=%cd --date=format-local:%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo "none")
VERSION := $(VERSION)
COMMIT := $(COMMIT)
BUILD_DATE := $(BUILD_DATE)
export VERSION COMMIT BUILD_DATE

CHANNEL ?=
PRERELEASE ?=
VERSION_PACKAGE := github.com/NobleFactor/devlore-cli/pkg/application
LDFLAGS := -ldflags "-s -w -X $(VERSION_PACKAGE).Version=$(VERSION) -X $(VERSION_PACKAGE).Commit=$(COMMIT) \
	-X $(VERSION_PACKAGE).BuildDate=$(BUILD_DATE) -X $(VERSION_PACKAGE).Channel=$(CHANNEL) \
	-X $(VERSION_PACKAGE).Prerelease=$(PRERELEASE)"

# Every platform this repository deploys compiled Go tools to via writ's <project>.<os>.<arch> selectors.
ALL_PLATFORMS := darwin/arm64 linux/amd64 linux/arm64 windows/amd64 windows/arm64
HOST_GOOS := $(shell go env GOHOSTOS)
HOST_GOARCH := $(shell go env GOHOSTARCH)
PLATFORM ?=
expand = $(if $(filter all,$(1)),$(ALL_PLATFORMS),$(if $(filter host,$(1)),$(HOST_GOOS)/$(HOST_GOARCH),$(1)))
select = $(call expand,$(if $(PLATFORM),$(PLATFORM),$(1)))
build_targets := $(addprefix build-,$(subst /,-,$(call select,host)))

.PHONY: build check devlore-sync frontmatter go-test help powershell script-test shell-lint spelling starlark test \
	test-codex $(build_targets)

help: ## Show the targets
	awk 'BEGIN { FS = ":.*## " } /^[a-z-]+:.*## / { printf "  %-14s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# The tests come first, as they take longest: with fewer processors than targets, make starts them first.
check: test frontmatter spelling shell-lint powershell starlark ## Run every gate CI runs and the tests, at once

# Updates go.mod/go.sum to the latest current devlore-cli build on develop by default, or pins any specific release:
#   make devlore-sync                         # latest current build (@develop)
#   make devlore-sync DEVLORE_VERSION=v0.1.0  # pin a specific release tag
devlore-sync: ## Sync devlore-cli dependency to latest build (or DEVLORE_VERSION=<tag>)
	go get github.com/NobleFactor/devlore-cli@$(DEVLORE_VERSION)
	go mod tidy

# Builds git-deliver-pr into writ's Home/common.<OS>.<arch>/.local/bin/ directories (CGO_ENABLED=0), one target per
# platform, build-<goos>-<goarch>, so that the platforms build at once (#718).
#   make build                  # host platform only
#   make build PLATFORM=all     # darwin/arm64, linux/amd64, linux/arm64, windows/amd64, windows/arm64
build: $(build_targets) ## Build git-deliver-pr into Home/common.<OS>.<arch>/.local/bin/

$(build_targets): build-%:
	goos="$(firstword $(subst -, ,$*))"
	goarch="$(lastword $(subst -, ,$*))"
	case "$${goos}" in
		darwin)  os_dir="Darwin";  ext="" ;;
		linux)   os_dir="Linux";   ext="" ;;
		windows) os_dir="Windows"; ext=".exe" ;;
		*) echo "Unsupported GOOS: $${goos}" >&2; exit 1 ;;
	esac
	out="Home/common.$${os_dir}.$${goarch}/.local/bin/git-deliver-pr$${ext}"
	mkdir -p "$$(dirname "$${out}")"
	echo "Building $${out} ($${goos}/$${goarch})"
	CGO_ENABLED=0 GOOS="$${goos}" GOARCH="$${goarch}" go build -trimpath $(LDFLAGS) -o "$${out}" ./cmd/git-deliver-pr

go-test: ## Vet and test all Go packages
	go vet ./...
	go test -v ./...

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
# Two exact historical Owner lines retain their original spelling in the role-context source.
# The exclusion file matches complete lines only; authored prose and other occurrences remain checked.
spelling: ## Check the prose
	git ls-files -z -- . ':!:*.svg' ':!:*.wasm' ':!:*.lock' ':!:*.exe' ':!:Home/common.*.*/.local/bin/*' ':!:docs/plans/fix/234-prose-is-not-checked-for.md' |
		xargs --null --no-run-if-empty codespell --builtin clear,rare,en-GB_to_en-US --ignore-words .github/codespell-ignore --exclude-file .github/codespell-verbatim-lines

# buildifier is Bazel's formatter and linter for the language and knows nothing of devlore's provider surface; it
# catches formatting, unused variables, confusing names and missing docstrings, and passes a well-formed call to a
# method that does not exist. The resolution checker that would catch that is a Go built-in (devlore-cli#721); this is
# the interim, ruled 2026-09-05. The two disabled warnings are buildifier's Google-docstring completeness rules;
# one-line docstrings are the house style. The files are the Starlark files git tracks, for the reason spelling gives.
starlark: ## Format-check and lint every Starlark file
	git ls-files -z -- '*.star' |
		xargs --null --no-run-if-empty buildifier -mode=check -lint=warn \
			-warnings=-function-docstring-args,-function-docstring-return

# Every test under tests/ that this platform runs (#312), and the Go unit and integration tests, at once (#718).
test: script-test go-test ## Run every test under tests/ and Go tests, here, or on each host HOSTS names

# The tests under tests/ that this platform runs (#312): here, up to JOBS at once, or on each host HOSTS names. make
# holds each target's output to print it whole, but not a line marked +, which it takes for a recursive make's: the
# tests' output and their lines of progress show as they come (#718).
script-test: ## Run every test under tests/, here, or on each host HOSTS names
ifdef HOSTS
	+$(dry_run) ./bin/Test-OnHosts $(HOSTS)
else ifeq ($(OS),Windows_NT)
	+$(dry_run) pwsh -NoProfile -NonInteractive -File ./bin/Test-Here.ps1
else
	+$(dry_run) ./bin/Test-Here --jobs $(JOBS)
endif

# What a fresh Codex session loads from the shared agent folder, as writ deployed it on this machine (#729). It needs
# a signed-in Codex, so check and CI don't run it: run it after each writ deploy.
test-codex: ## Test that a fresh Codex session loads the shared rules and skills
	./bin/Test-CodexHost
