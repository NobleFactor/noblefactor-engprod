---
title: "Shared agent rules"
---

# Shared agent rules

These rules apply to every agent host we support: Antigravity (`agy`), Claude Code, Codex, and OpenCode. writ deploys this file to `$HOME/.config/agents/AGENTS.md` from the noblefactor-engprod layer, and each host's own rules location links to it. The shared skills are beside it, in `$HOME/.config/agents/skills/`.

- Before you act, read the engineering handbook's common commandments, `docs/engineering/agents/commandments.md`, and the page for your role. The handbook, `docs/engineering/index.md`, holds our process and standards. Read it in the noblefactor-engprod layer on disk: `$HOME/.local/share/devlore/writ/repos/noblefactor-engprod` on a workstation, or the read-only base mount in a sandbox. Where the layer is not on disk, read the [common commandments](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/commandments.md) and the [handbook](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/index.md) on GitHub.
- Write plainly. Lead with the answer, or with the action you need from the reader. Say what happened, who does what next, and how you know it.
- Report the findings of a review, an audit, or a recheck with the `show-inspection-report` skill.
