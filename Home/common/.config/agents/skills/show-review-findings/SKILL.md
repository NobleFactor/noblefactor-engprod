---
name: show-review-findings
title: "Show review findings"
description: "Show the Owner the findings of a review, an audit, a recheck, or a cross-check in plain English: the verdict, then each finding with its problem, impact, fix, and evidence. Use whenever you report findings, or relay another agent's findings to the Owner."
---

# Show review findings

A finding tells the Owner what is wrong, why it matters, and what fixes it. Write each one so that the Owner can decide what to do from its problem and impact alone.

## Shape

Open the report with its verdict, `cleared` or `held`, and one sentence saying why. Then give each finding in the shape the review comment template sets, most severe first. Read the template on disk, at `docs/templates/review-comment.md` in the noblefactor-engprod layer, or [on GitHub](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/templates/review-comment.md) when the layer is not on disk:

1. **Title:** the severity and the problem in a few words.
2. **Problem:** one plain sentence saying what is wrong.
3. **Impact:** what goes wrong if it stays, and for whom.
4. **Fix:** the smallest change that removes the problem.
5. **Evidence:** the place and what shows the problem: files, lines, quotes, and identifiers, with the reviewed revision and what you checked. An audit also names the rule the problem breaks and its source. A recheck gives the disposition and the evidence on the corrected revision.

<a id="an-audit"></a>

## A review or an audit of a pull request

The report of a review or an audit has three more parts, by the [rules for grades and exceptions](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agents/auditor.md#grades). Keep all three when you relay it to the Owner:

1. **Grades:** a table with a pass or a fail for every language that the change touches, once for what it adds and once for the whole files. Beside each grade stands the number of breaks that an exception covers.
2. **Findings by language,** with new ones apart from those in lines that the change leaves alone.
3. **Exceptions:** every one that stands, with where the Owner granted it. Nobody else grants one.

An audit that clears the pull request has a fourth part, its certification. It says that every language passes and that the work meets every coding and documentation standard, apart from the exceptions it names. It gives the full SHA of the head that it covers.

## What we are looking for

- Plain English, for a reader who knows the project but has not read the files you read.
- No file names, line numbers, identifiers, labels, decision numbers, or quotes in the title, problem, impact, or fix. They belong in the evidence.
- One problem for each finding. A finding that needs two problem sentences is two findings.
- A concrete impact: who is affected, and what happens to them. "Weakens a decision" is not an impact; "an agent signs its comments with another session's name" is.
- A defect, not a preference. Leave preferences out, or mark them as preferences.
- What you did not check, and what you are unsure of, said plainly.

## Before you send

Read each finding's problem and impact lines alone. Rewrite any that would not let the Owner decide what to do.
