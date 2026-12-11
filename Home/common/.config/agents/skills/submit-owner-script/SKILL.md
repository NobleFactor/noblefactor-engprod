---
name: submit-owner-script
title: "Submit Owner script"
description: "Check a script or command before you hand it to the Owner to run: read the script it replaces, check what each command does, stop after a plan commit, pin and lint what it commits, name every change it makes, and hand over one command. Use whenever you write a script or a command for the Owner to run, a pull request script included."
---

# Submit a script to the Owner

The Owner runs the scripts and commands that change a repository, GitHub, or the Owner's machine; you write them and hand them over. Hand one over only when the Owner can tell from its header and your message everything it will change, and nothing in it rests on a guess. The [pull request procedure](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/procedures/pull-request.md#dedicated-pr-script-standard) sets that boundary, and the [PR script template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/guides/pr-script-template.md#template) sets a script's layout and its [delivery rules](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/guides/pr-script-template.md#rules). Check every script against the list below before you hand it over.

## Checks

1. **Read the script before you overwrite it.** Read the script on disk and confirm that its `cd` names the worktree you are working in; if it names another, you have the wrong path. After a compaction, read it again: a summary is not the file.
2. **Check what each command does before you rely on it.** For every behavior and path the script depends on, such as the branch types a ruleset allows or the part of an issue a command rewrites, read the tool's source, its help, or the live state ([shared obligations](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agent-operation.md#all-agents-shared-obligations)). Never test a guess with a command that moves or changes the Owner's files.
3. **Stop after a plan commit.** A script that commits a plan or a plan revision commits nothing else, and the work waits for the Owner's review and direction to start ([prepare and review](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/process.md#prepare-and-review)), unless the Owner has waived that review in so many words.
4. **Pin and lint.** Pin each file the script commits by its SHA-256, so that the run commits the bytes you handed over. Lint a bash script with `shellcheck` and `shfmt`, and a PowerShell script with PSScriptAnalyzer.
5. **Name every change.** List every file the script commits, moves, or deletes, and every GitHub write it makes, in the script's header and in your message. For each write, say what it replaces: a command that rewrites a whole section, field, or description says so. Check the list against the script's commands, and rewrite the header each time you change the script.
6. **Hand over one command, and let the Owner run it.** Give the Owner the one command that runs the script. Run it yourself only when the Owner grants that one run in so many words. After a failed run, find the cause without changing anything, fix the script, and hand the command back.
