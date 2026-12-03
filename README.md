# ExplainThis!

A Claude Code skill that explains a large subsystem or module top-down, piece by piece. Each piece is reviewed bottom-up
first, so every statement in the explanation is backed by code that was actually read. After each piece it stops and waits
for your follow-up questions.

## Skill

`.claude/skills/explain-this/SKILL.md`

How it works:

1. Maps the subsystem and proposes an ordered list of pieces.
2. For each piece, reviews the code from the leaves upward before writing anything.
3. Presents the piece top-down, with a `file:line` reference on every claim, labelled verified, inferred or unverified.
4. Re-checks each citation against the code before sending.
5. Stops and waits for follow-up questions or "next".

It is read-only and never edits the code it explains.

## Use

Open Claude Code in this repo, or copy `.claude/skills/explain-this` to `~/.claude/skills/` to use it anywhere, then ask:

```
/explain-this internal/auth
```

## Way Beyond Compare

A side-by-side diff shows what changed. It does not say what the change does, which parts depend on which, or what nobody checked.
`diff-viz` turns a diff into a page that does: a slider from raw code up to one overview, and a guided "Lead me" walkthrough that
groups the changes by meaning and shows one at a time. Every sentence on the page carries a label (verified, inferred, stated or
unverified) and cites the lines it rests on, and a script checks those citations before the page is built. Light and dark themes.

The pages below are built by the `diff-mock` skill (`.claude/skills/diff-mock/`) from small artificial changes, one per language.
The code is made up: the C++ change compiles and its test passes, the Python tests pass (4 passed), and the Go change is a
fragment that is not meant to build. Each page passed the checks (0 errors). Open any `mock.html` in a browser;
the diff and the ledger of claims sit beside it. Spec: `diff-viz/REQUIREMENTS.md`.

The screenshots below use the dark theme; the Theme button in the page cycles auto, light and dark.

To make one for your own change, ask Claude Code in this repo: `/diff-mock` and name a commit, a range, a patch file or a file of code.

### C++ Edition

A resolver cache that grew without limit is replaced by a mutex-guarded LRU cache (`diff-viz/gallery/cpp/`, 6 files, +90 -6).
The page finds a race the title does not mention (get, lookup and put are three separate locked steps, so two threads can repeat
a lookup) and a side effect (the mutex makes `Resolver` non-copyable), and it folds a pure reformat of `main.cpp`.

Zoom view, symbols level, with the evidence for one inferred claim:

![C++ edition, zoom view](diff-viz/docs/img/cpp-zoom.jpg)

Lead me, layer 2 of 6, with a sequence diagram built from the cited lines:

![C++ edition, Lead me](diff-viz/docs/img/cpp-lead-me.jpg)

### Python Edition

A token-bucket rate limiter is added to an API client (`diff-viz/gallery/python/`, 5 files, +57 -1). The page notes that each client
makes its own bucket (the limit is per client, not per process), that the wait is unbounded, and that the PR title's promise to
stop rate-limit errors is more than the code does. The tests cover the bucket alone, and the page says so.

![Python edition, zoom view](diff-viz/docs/img/python-zoom.jpg)

![Python edition, Lead me](diff-viz/docs/img/python-lead-me.jpg)

### Go Edition

A payment client retries failed charges with a capped, doubling delay (`diff-viz/gallery/go/`, 4 files, +27 -5). The page flags that
the retried POST carries no idempotency key, marks the provider's behaviour as unverified (it is not in the repository), and shows the
retry loop as a flow diagram.

![Go edition, zoom view](diff-viz/docs/img/go-zoom.jpg)

![Go edition, Lead me](diff-viz/docs/img/go-lead-me.jpg)

## IDSD: intent-driven development

`.claude/skills/idsd/SKILL.md` is a skill for Intent-Driven Software Development (the ICE method: Intent, Context, Expectations),
after Kapil Viren Ahuja's "The Method That Replaces Spec-Driven Development". It splits the single spec into three crafts: the
human owns the intent and the expectations, and the harness owns the context.

1. Takes one outcome and drafts its intent in five parts: wanted, constraints, failure scenarios, success scenarios, connections.
2. Hunts for every place an agent would still have to guess, and asks you instead of filling the hole.
3. Writes short expectations (done when, failed when, limits) in your terms and gets your OK.
4. Runs the build loop in rounds, validating against the expectations and stopping for any decision that belongs to you.

```
/idsd add a red shoe under $90 to the shop
```

## stale-check: is it out of date?

`.claude/skills/stale-check/SKILL.md` reviews a spec, skill, mock, roadmap or code base for stale assumptions, after Claudio Lupi's
"AI Is Now Building AI Twice as Fast. The Evidence Is Redacted." It extracts the high-level requirements, matches each against what
is available today (commercial or free, checked on the web, with source, date and lineage tag), and flags what sits in a busy niche,
can be replaced by a product or provider feature, or could be better or cheaper another way. It ends with an assumption register
with expiry dates.

```
/stale-check the plan in docs/roadmap.md
```

## lecture-guide: a lecture as a guide

`.claude/skills/lecture-guide/SKILL.md` turns a lecture (a transcript, captions, slides or notes) into one interactive HTML guide, one
frame per wide screen. Each frame has a short piece of the lecture, a small live model you can play with, and a hover tooltip on every
special word and abbreviation. Everything comes from the lecture: asides, filler and transcription slips are dropped, and any number the
skill adds for a model is marked illustrative.

1. Reads the whole lecture and cuts it into 6 to 12 frames, in the lecturer's order.
2. Designs one deterministic model per idea, with a one-line readout.
3. Builds a glossary and attaches a tooltip to every occurrence of a term.
4. Writes a single-file page with keyboard navigation, a progress bar and light and dark themes, then checks it once at 1280x720.

```
/lecture-guide the transcripts in notes/x86-day1.txt and notes/x86-day2.txt
```

## Artifacts

`artifacts/` collects the single-file ExplainThis! pages, served by GitHub Pages at
<https://larytet.github.io/explainThis/artifacts/>:

- [LLM Visual Guide](https://larytet.github.io/explainThis/artifacts/llm-visual-guide.html): how an LLM works, as ten interactive toys, plus the agent frameworks.
- [Maker Taker Lab](https://larytet.github.io/explainThis/artifacts/maker-taker-lab.html): a market-making game about maker-taker fees. Scores are kept in the browser.
- [How an x86 CPU Starts](https://larytet.github.io/explainThis/artifacts/how-x86-starts.html): a guide, one frame per screen, from fetching bytes to branch prediction, with a small model per stage and tooltips on every term.
- [Hilbert Space Step by Step](https://larytet.github.io/explainThis/artifacts/hilbert-space-step-by-step.html): a guide, one frame per screen, from arrows and dot products to ℓ², operators, invariant subspaces and the outline of a reported counterexample, with a model and tooltips on every term.
- [Bridges and articulation points](https://larytet.github.io/explainThis/artifacts/two-connectivity.html): a guide, one frame per screen, from edge-disjoint paths and bridges to articulation points and Euler cycles, with a model and tooltips on every term.
- [Dominator Tree](https://larytet.github.io/explainThis/artifacts/dominator-tree.html): a guide, one frame per screen, from dominators to semidominators and the three-pass algorithm, with a model and tooltips on every term.
- [Fusion Tree](https://larytet.github.io/explainThis/artifacts/fusion-tree.html): a guide, one frame per screen, from packed fields and the top bit in O(1) to sketches and the √(log n) bound, with a model and tooltips on every term.
- [How Git Remembers](https://larytet.github.io/explainThis/artifacts/how-git-remembers.html): objects, the hash chain, why a revert keeps data, and how to really remove a blob.
