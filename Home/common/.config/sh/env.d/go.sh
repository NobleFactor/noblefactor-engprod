# shellcheck shell=bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2025 Noble Factor. All rights reserved.
#
# Go environment on all platforms. Every folder Go writes to is an XDG base directory, except one: on macOS, Go keeps
# its telemetry in ~/Library/Application Support/go, and no setting moves it.

export GOCACHE="${XDG_CACHE_HOME:-$HOME/.cache}/go-build"
export GOPATH="${XDG_DATA_HOME:-$HOME/.local/share}/go"
export GOBIN="$HOME/.local/bin"
export GOMODCACHE="${XDG_CACHE_HOME:-$HOME/.cache}/go/mod"
export GOENV="${XDG_CONFIG_HOME:-$HOME/.config}/go/env"
export GOPLSCACHE="${XDG_CACHE_HOME:-$HOME/.cache}/gopls"
