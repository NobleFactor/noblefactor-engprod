---
name: write-engineering-document
title: "Write engineering document"
description: "Write, revise, or review an engineering document, such as a design, decision record, plan, roadmap, issue, handbook page, procedure, README, or skill, so that its reader can act on it without the conversation that produced it. Applies Google's writing guidance, arc42 and the documentation standard. Use before you write or revise such a document, and whenever you review one."
---

# Write an engineering document

A document is complete when its reader can act on it without asking what its author meant. This skill applies Google's writing guidance to the engineering documents, and [arc42](https://arc42.org/overview/) to their architecture. The rules themselves live in the handbook, which this skill links to; where the two differ, the handbook wins, and you report the difference. Read the handbook in the noblefactor-engprod layer when it's on disk, or on GitHub.

## 1. Before you write

1. **Name the kind of document.** Each kind holds different things ([work assets](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/work-assets.md#identity-and-relationships)):
   - A design describes the wanted system: what people can do, how its parts fit together, the rules it meets, and its significant choices with their reasons and alternatives. It follows arc42's sections, as the [design template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/templates/design.md) lays them out.
   - A decision record states its outcome in its headline, then its context, reasons, alternatives, and consequences, and ends with its YAML footer ([decision records](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/standards/documentation.md#decision-records)).
   - A plan starts from what exists and says how to reach the design: the changes, commits, transitions, migration steps, and checks. It links the design instead of repeating it.
   - A schedule orders the issues that carry out the plans.
   - An issue states a problem, its scope and its intended result, and ends with its table of plan and design documents. It follows the [issue template](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/templates/issue.md).

   A plan, a roadmap or an issue that changes a design names the arc42 section of each change.
2. **Name the reader,** and what they must be able to do when they finish ([audience](https://developers.google.com/tech-writing/one/audience)).
3. **Find the one home of each rule you rely on,** and link to it instead of restating it ([duplication is evil](https://google.github.io/styleguide/docguide/best_practices.html#duplication-is-evil)).

## 2. Write

- **Lead with the point.** The first paragraph says what the document decides, delivers, or asks of its reader. A reader who stops there has it ([documents](https://developers.google.com/tech-writing/one/documents)).
- **Give each sentence one idea and each paragraph one topic,** and open each paragraph with its point ([short sentences](https://developers.google.com/tech-writing/one/short-sentences), [paragraphs](https://developers.google.com/tech-writing/one/paragraphs)).
- **Say who does what,** with strong verbs in the active voice ([clear sentences](https://developers.google.com/tech-writing/one/clear-sentences), [active voice](https://developers.google.com/tech-writing/one/active-voice)).
- **Use plain words.** Define each term you need once, and use it the same way everywhere. A label never stands in for a statement: say what the thing does ([words](https://developers.google.com/tech-writing/one/words)).
- **Number steps that happen in order,** and bullet everything else. In a [message to the Owner](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agent-operation.md#messages-to-the-owner), number every list. Keep the items of a list parallel, and introduce each list and table with a sentence ([lists and tables](https://developers.google.com/tech-writing/one/lists-and-tables)).
- **Write headings that say what their section holds,** in sentence case, and link text that names its target ([style highlights](https://developers.google.com/style/highlights)).
- **Write for whenever it is read.** Leave out words such as currently, now, new, and soon, and give a date where one matters ([timeless documentation](https://developers.google.com/style/timeless-documentation)).
- **Say how you know.** Back each claim with its evidence, mark what is assumed, and keep what is proposed, approved, built, and verified apart ([links, changes and history](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/standards/documentation.md#links-changes-and-history)).
- **State what the Owner means,** and never quote what they write in chat ([writing for publication](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/agent-operation.md#all-agents-writing-for-publication)).
- **Cut what does not help the reader act.** In a maintained document, delete text that is no longer true instead of marking it; historical records and evidence stay as they are ([minimum viable documentation](https://google.github.io/styleguide/docguide/best_practices.html#minimum-viable-documentation), [delete dead documentation](https://google.github.io/styleguide/docguide/best_practices.html#delete-dead-documentation)).
- **Follow our format:** frontmatter, one source line for each prose paragraph, numbered sections, kept anchors, and US English, as the [documentation standard](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/standards/documentation.md) sets them.

## 3. Keep the system apart from its history

A design says what the system is. Its plan says how we get there and what happened along the way. When you revise a design, move its transition steps, migration notes, and accounts of how it got here into its plan, and leave a link where a reader would look for them. A rejected alternative goes in the decision record, with the reason it lost.

Google's advice to delete dead documentation covers text that is no longer true. A design is not dead once it is built: it changes when the system we want changes ([designs](https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/engineering/work-assets.md#designs)).

## 4. Review

Review meaning first, then completeness, then prose. Repository checks cover format and spelling; passing them says nothing about whether a reader can act on the document.

1. **Meaning.** Read the document as its reader would, without the conversation behind it. State in your own words what it decides or delivers, who does what next, and why. Wherever you can't, you have a finding.
2. **Completeness.** It holds what its kind needs: a design covers the concerns of the design template that apply to it, a decision record has its footer, and a plan and an issue have their templates' sections. It neither contradicts nor repeats another document.
3. **Evidence.** Each claim is backed or marked as assumed, and nothing proposed reads as done.
4. **Prose.** Walk through section 2. Read the document aloud, or come back to it later: each catches what a first pass misses ([editing](https://developers.google.com/tech-writing/two/editing)).
5. **Links.** Follow every link and anchor. No check does it for you.

Report what you find with the [show-review-findings skill](../show-review-findings/SKILL.md). When the review is part of the work, record what it found and what changed.
