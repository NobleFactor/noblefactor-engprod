---
name: submit-owner-script
title: "Submit Owner script"
description: "Use before drafting a command or reading a script you will replace for the Owner. Check the finished script and handover against the checklist. Applies to pull request scripts."
---

# Submit a script to the Owner

Use this checklist for a command or script you prepare for the Owner to run. Load it before you draft the command or read a script you're about to replace. The header and your handover message must tell the Owner everything the script changes. The [pull request procedure](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/procedures/pull-request.md#dedicated-pr-script-standard) sets that boundary, and the [PR script template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/guides/pr-script-template.md#template) sets a script's layout and its [delivery rules](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/guides/pr-script-template.md#rules). Before handover, check the finished command or script and your message against the seven checks below.

## Checks

1. **Read the script before you overwrite it.** Read the script on disk and confirm that its `cd` names the worktree you are working in; if it names another, you have the wrong path. After a compaction, read it again: a summary is not the file.
2. **Check what each command does before you rely on it.** For every behavior and path the script depends on, such as the branch types a ruleset allows or the part of an issue a command rewrites, read the tool's source, its help, or the live state ([shared obligations](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agent-operation.md#all-agents-shared-obligations)). Never test a guess with a command that moves or changes the Owner's files.
3. **Stop after committing a proposal.** A script that commits a new plan or a substantive change to approved scope, behavior, or verification stops at that proposal. Wait for the Owner to review the committed proposal and direct implementation ([prepare and review](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/process.md#prepare-and-review)), unless the Owner has expressly waived that review. Tick completed phases and update factual status in the implementation commit that completes the work.
4. **Pin and lint.** Pin each file the script commits by its SHA-256, so that the run commits the bytes you handed over. Lint a bash script with `shellcheck` and `shfmt`, and a PowerShell script with PSScriptAnalyzer.
5. **Name every change.** List every file the script commits, moves, or deletes, and every GitHub write it makes, in the script's header and in your message. For each write, say what it replaces: a command that rewrites a whole section, field, or description says so. Check the list against the script's commands, and rewrite the header each time you change the script.
6. **Hand over one command, and let the Owner run it.** Give the Owner the one command that runs the script. For a pull request script, the Owner can expressly authorize one agent run. Report that run step by step, including any refusal. After a failed run, find the cause without changing anything, fix the script, and hand the command back.
7. **Let the Owner follow the run.** The script adds everything it prints to a log and prints the log's path first, as the [template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/guides/pr-script-template.md#template) does. When your host moves a run to the background, say so at once and give the Owner the command that follows the log: `tail -f <log>`, or `Get-Content <log> -Wait` in PowerShell. When the run ends, report its result.
