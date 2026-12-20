---
title: "Shared agent rules"
---

# Shared agent rules

These rules apply across Antigravity (`agy`), Claude Code, Codex, and OpenCode. On the workstation, writ links the host skill paths to the noblefactor-engprod base layer, and each host reaches this rules file through a host link. See the [host paths](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/architecture/agentic-developer-workstation.md#shared-agent-assets).

- Before you act, read the engineering handbook's common commandments, `docs/engineering/agents/commandments.md`, and the page for your role. The handbook, `docs/engineering/index.md`, holds our process and standards. Read it in the noblefactor-engprod layer on disk: `$HOME/.local/share/devlore/writ/repos/noblefactor-engprod` on a workstation, or the read-only base mount in a sandbox. Where the layer is not on disk, read the [common commandments](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/commandments.md) and the [handbook](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/index.md) on GitHub.
- Write plainly. Lead with the answer, or with the action you need from the reader. Say what happened, who does what next, and how you know it.
- Report the findings of a review, an audit, or a recheck with the `show-review-findings` skill.
- Load `submit-owner-script` before drafting a command or reading a script you will replace for the Owner. Check the finished command or script and your handover message against the skill.
- Every pull request says AI assisted and is signed off. Its description ends with a horizontal rule, `---`, then `Written with AI assistance.`, then two lines: `Signed-off-by:` for the person accountable, and `Assisted-by: <host> (<model ID>)`, naming the host you run in and the model you run on. Take the model ID from your host: Claude Code and OpenCode state it in your instructions; Antigravity states the model's name, and `agy models` lists its ID; Codex states only the model family, so read the `model` line of `$HOME/.codex/config.toml`. We add both lines to the commit message when we complete the merge, whatever the merge type, and `git deliver-pr finish` checks that the merged commit ends with them, above any `Co-authored-by:` lines GitHub adds when it squashes. Branch commits carry neither line. Add no `Co-Authored-By:` line, no "Generated with" footer, and no session link.
