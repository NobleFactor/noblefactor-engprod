---
title: "Shared agent rules"
---

# Shared agent rules

These rules apply to every agent host we support: Antigravity (`agy`), Claude Code, Codex, and OpenCode. writ deploys this file to `$HOME/.config/agents/AGENTS.md` from the noblefactor-engprod layer, and each host's own rules location links to it. The shared skills are beside it, in `$HOME/.config/agents/skills/`.

- Before you act, read the engineering handbook's common commandments, `docs/engineering/agents/commandments.md`, and the page for your role. The handbook, `docs/engineering/index.md`, holds our process and standards. Read it in the noblefactor-engprod layer on disk: `$HOME/.local/share/devlore/writ/repos/noblefactor-engprod` on a workstation, or the read-only base mount in a sandbox. Where the layer is not on disk, read the [common commandments](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/commandments.md) and the [handbook](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/index.md) on GitHub.
- Write plainly. Lead with the answer, or with the action you need from the reader. Say what happened, who does what next, and how you know it.
- Report the findings of a review, an audit, or a recheck with the `show-review-findings` skill.
- Before you hand the Owner a script or a command to run, check it with the `submit-owner-script` skill.
- Every pull request says AI assisted and is signed off. Its description ends with two lines: `Signed-off-by:` for the person accountable, and `Assisted-by: <host> (<model ID>)`, naming the host you run in and the model you run on. Take the model ID from your host: Claude Code and OpenCode state it in your instructions; Antigravity states the model's name, and `agy models` lists its ID; Codex states only the model family, so read the `model` line of `$HOME/.codex/config.toml`. We add both lines to the commit message when we complete the merge, whatever the merge type, and `git deliver-pr finish` checks that the merged commit ends with them. Branch commits carry neither line. Add no `Co-Authored-By:` line, no "Generated with" footer, and no session link.
