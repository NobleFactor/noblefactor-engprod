#!/usr/bin/env bash

# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Noble Factor. All rights reserved.

# Install-CITools.sh - Install CI tools, each at its pinned version
#
# Usage: Install-CITools.sh TOOL...
#
# TOOL is buildifier, codespell, psscriptanalyzer, shellcheck, shfmt or star. This file holds every CI tool's pin
# (#712). This repository's CI runs it, and so do spelling-check.yml, shell-lint.yml and powershell-lint.yml, which
# other repositories call: they get the pins of the commit they name. A gate whose tool changes under CI fails on
# someone else's commit, so each tool is pinned:
#
# - shfmt, shellcheck and buildifier to a release asset and its SHA-256, checked before the binary is installed. Each
#   digest is the one GitHub records for its asset, read with gh release view on 2026-12-19, and on 2026-12-25 for
#   buildifier. For shfmt and buildifier these match the digests computed from the assets.
# - codespell to a version, installed through pipx.
# - PSScriptAnalyzer to a version. The PowerShell Gallery publishes no digest, so the pin is the version alone.
# - star to a devlore-cli release, installed by that release's install.sh, which checks the archive against the
#   release's checksums before it extracts anything. The release must carry devlore-cli#1215: before it, star wrote an
#   empty list as null, and the cases in tests/Test-StarGitHub-1 on the report's home and the sweep's lists fail.
#
# shfmt, shellcheck and buildifier are Linux x86-64 binaries, the platform of GitHub's Ubuntu runners; the script
# refuses them anywhere else. star, codespell and PSScriptAnalyzer install wherever their installers run. The tools go
# to ~/.local/bin, which the script adds to the job's PATH through GITHUB_PATH when it runs in GitHub Actions.

set -euo pipefail

readonly SHFMT_VERSION=v3.15.0
readonly SHFMT_SHA256=f2492d84c0608cccadabf7b1f94f0b669352f17c5d19ecac5f1418b6835f5e41
readonly SHELLCHECK_VERSION=v0.12.0
readonly SHELLCHECK_SHA256=11b3672390576d2dc9d7172d52d51a90f917100b07e0f840a1a96bcc6bc9294e
readonly BUILDIFIER_VERSION=v10.3.0
readonly BUILDIFIER_SHA256=5593d3228f4b1d81a43d6f9672dccd9c09bb760352e5c990250475f03f541e0a
readonly CODESPELL_VERSION=2.4.3
readonly PSSCRIPTANALYZER_VERSION=1.25.0
readonly DEVLORE_VERSION=v0.1.0-dev.20261225024913

readonly bin="${HOME}/.local/bin"

usage() {
    printf 'Usage: %s TOOL...\nTOOL is buildifier, codespell, psscriptanalyzer, shellcheck, shfmt or star.\n' \
        "${0##*/}" >&2
    exit 64
}

# download saves a URL to a file. Each try has a time limit, since retrying handles a download that fails, not one that
# stalls: devlore-cli's gate once hung for more than 20 minutes on one (devlore-cli#439).
download() {
    curl -sSfL --retry 3 --retry-all-errors --connect-timeout 15 --max-time 120 -o "$2" "$1"
}

# fetch downloads a URL to a file and checks the file against its SHA-256.
fetch() {
    local url="$1" file="$2" digest="$3"
    download "${url}" "${file}"
    printf '%s  %s\n' "${digest}" "${file}" | sha256sum --check --strict
}

# linux_x86_64 refuses a tool whose binary is a Linux x86-64 asset on any other platform.
linux_x86_64() {
    local platform
    platform="$(uname -s)/$(uname -m)"
    if [[ "${platform}" != Linux/x86_64 ]]; then
        printf '%s: %s is a Linux x86-64 binary, and this is %s\n' "${0##*/}" "$1" "${platform}" >&2
        exit 69
    fi
}

install_tool() {
    case "$1" in
        buildifier)
            linux_x86_64 buildifier
            fetch "https://github.com/bazel-contrib/buildtools/releases/download/${BUILDIFIER_VERSION}/buildifier-linux-amd64" \
                "${work}/buildifier" "${BUILDIFIER_SHA256}"
            install -m 0755 "${work}/buildifier" "${bin}/buildifier"
            buildifier --version
            ;;
        codespell)
            pipx install "codespell==${CODESPELL_VERSION}"
            codespell --version
            ;;
        psscriptanalyzer)
            # Install-PSResource ships with PowerShell 7.4 and later, with the PowerShell Gallery already registered.
            # The older module installer once found no gallery in devlore-cli's CI (devlore-cli#1110).
            env PSSCRIPTANALYZER_VERSION="${PSSCRIPTANALYZER_VERSION}" pwsh -NoProfile -NonInteractive -Command '
                $ErrorActionPreference = "Stop"
                Install-PSResource -Name PSScriptAnalyzer -Version $env:PSSCRIPTANALYZER_VERSION `
                    -Repository PSGallery -TrustRepository -Scope CurrentUser
                $module = Get-Module -ListAvailable PSScriptAnalyzer | Where-Object Version -EQ $env:PSSCRIPTANALYZER_VERSION
                "PSScriptAnalyzer $($module.Version)"'
            ;;
        shellcheck)
            linux_x86_64 shellcheck
            fetch "https://github.com/koalaman/shellcheck/releases/download/${SHELLCHECK_VERSION}/shellcheck-${SHELLCHECK_VERSION}.linux.x86_64.tar.gz" \
                "${work}/shellcheck.tar.gz" "${SHELLCHECK_SHA256}"
            tar -xzf "${work}/shellcheck.tar.gz" -C "${work}"
            install -m 0755 "${work}/shellcheck-${SHELLCHECK_VERSION}/shellcheck" "${bin}/shellcheck"
            shellcheck --version
            ;;
        shfmt)
            linux_x86_64 shfmt
            fetch "https://github.com/mvdan/sh/releases/download/${SHFMT_VERSION}/shfmt_${SHFMT_VERSION}_linux_amd64" \
                "${work}/shfmt" "${SHFMT_SHA256}"
            install -m 0755 "${work}/shfmt" "${bin}/shfmt"
            shfmt --version
            ;;
        star)
            # install.sh installs the release DEVLORE_VERSION names in its environment, and the newest without it.
            download "https://raw.githubusercontent.com/NobleFactor/devlore-cli/${DEVLORE_VERSION}/install.sh" \
                "${work}/install.sh"
            env DEVLORE_VERSION="${DEVLORE_VERSION}" bash "${work}/install.sh"
            star version --output value --silent
            ;;
    esac
}

(($# > 0)) || usage
for tool in "$@"; do
    case "${tool}" in
        buildifier | codespell | psscriptanalyzer | shellcheck | shfmt | star) ;;
        *) usage ;;
    esac
done

work="$(mktemp -d)"
trap 'rm -rf -- "${work}"' EXIT
mkdir -p -- "${bin}"
export PATH="${bin}:${PATH}"

for tool in "$@"; do
    install_tool "${tool}"
done

if [[ -n "${GITHUB_PATH:-}" ]]; then
    printf '%s\n' "${bin}" >>"${GITHUB_PATH}"
fi
