# shellcheck shell=bash
# SPDX-License-Identifier: Apache-2.0
# Copyright (c) 2026 Noble Factor. All rights reserved.
#
# XDG base directories on macOS, each set to the specification's default unless already set. Some tools that read these
# variables, Vale among them, keep their files under ~/Library on macOS when the variables are unset. On Linux, those
# tools already use these defaults, so writ deploys this file only on macOS.

export XDG_CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"
export XDG_DATA_HOME="${XDG_DATA_HOME:-$HOME/.local/share}"
export XDG_STATE_HOME="${XDG_STATE_HOME:-$HOME/.local/state}"
export XDG_CACHE_HOME="${XDG_CACHE_HOME:-$HOME/.cache}"
