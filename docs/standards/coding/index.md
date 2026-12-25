---
title: "Coding standards"
status: draft
created: 2026-10-28
updated: 2026-12-25
---

# Coding standards

[Up: Documentation](../../index.md)

<a id="shared-expectations"></a>

## 1. Shared expectations

Applicable to everyone. Implement the approved behavior; do not substitute success stubs, suppress failures or bypass hooks and gates. Fix warnings and errors discovered in the work. Record unrelated issues and coordinate their resolution under the process rather than silently expanding scope.

Don't edit generated files. Change generator input and regenerate through the repository's supported build entry point. Update affected documentation in the [same pull request](../../engineering/work-assets.md#lifecycle-and-freshness). Test after each change with focused checks appropriate to the behavior; the repository's full required gates still apply before PR execution.

Use repository build/test/vet entry points; devlore-cli requires Make rather than direct Go commands. Immediate Go formatting is explicitly exempt from that routing rule.

<a id="language-standards"></a>

<a id="style-guides"></a>

## 2. Style guides

Every file follows the style guide for its language, strictly, whoever writes it and however small the change. The [Standards Auditor](../../engineering/agents/auditor.md) holds any file that breaks its guide, and passing linters doesn't clear a file.

| Language | Style guide |
| --- | --- |
| Bash | [Bash standards](bash.md) |
| Go | [Go standards](go.md) |
| PowerShell | [PowerShell standards](powershell.md) |
| Starlark | [Starlark standards](starlark.md) |
| Markdown | The [documentation standard](../documentation.md) and [Google's developer documentation style guide](https://developers.google.com/style) |
| JSON and YAML | [JSON and YAML](#json-and-yaml), below |
| Any other language, such as Makefiles | The form of the repository's existing files in that language, until the Owner adopts a style guide for it |

Go and PowerShell retain their detailed shared standards, with the Owner-approved comment and applicability clarifications recorded in the review. Bring unresolved contradictions to the Owner; apply settled decisions without silently introducing another style rule. Repository-specific product constraints remain in the owning repository, linked from [the local requirements record](../../engineering/review/repository-requirements.md).

<a id="json-and-yaml"></a>

## 3. JSON and YAML

A JSON or YAML file indents with two spaces and never with tabs, ends no line with trailing whitespace, and ends with a newline. A JSON file has the form that `jq .` writes. The YAML inside Markdown documents, their frontmatter and decision footers, follows the [documentation standard](../documentation.md).

<a id="greenfield-product-policy"></a>

## 4. Greenfield product policy

DevLore is a new product being developed toward its first minimally viable release. Its implementation must not accommodate superseded development behavior through compatibility layers or fallbacks. This policy applies to `devlore-cli`, `devlore-registry`, and `devlore.noblefactor.com`.

For other repositories, compatibility requirements are decided case by case. Agents must not assume backward compatibility is required. On discovering a compatibility question, pause the affected work, explain the issue and its consequences, and obtain the Owner’s decision before proceeding. The Owner determines the applicable requirement.
