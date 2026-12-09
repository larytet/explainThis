---
name: lecture-guide
description: Turn a lecture (a transcript, captions, slides or notes, pasted or in a file) into an ExplainThis guide, a single interactive HTML page that shows one frame per wide screen, with a small live model per idea and a hover tooltip on every special word and abbreviation. Use when the user asks for a guide, presentation, explainer or "ExplainThis page" based on a talk, lecture, video transcript or course notes ("make a guide from this lecture", "explain this talk as an interactive page", "turn these transcripts into slides").
---

# lecture-guide

Turn a lecture into a guide a person can click through in order. The lecture is the primary source for every statement.
Your job is to restructure it, define its terms, and add small models that let the reader try the idea. It is not to improve,
extend or correct the lecturer.

## Hard rules

- **Ground every claim in the lecture.** Each frame's prose comes from what the lecturer said. Keep a private ledger while
  you work: frame, claim, source (timestamp or chapter if the transcript has them). If a claim is yours (a definition, a
  number, a bridge between two ideas), label it so in the page: "model", "illustrative" or "added definition". Never present
  your own number as the lecturer's.
- **Do not put the lecturer's asides into the page.** Remove filler, jokes, camera and coffee talk, "I think", "to my
  knowledge", self-corrections ("I keep saying microcode, I mean micro-operations"), audio apologies and teasers for later
  episodes. Keep a caveat only when it changes what is true ("hardware does not literally use SSA"), and say it as a plain
  fact. Do not write "the talk says", "the speaker recalls" or "as announced in the series" anywhere in the page.
- **Fix transcription errors silently, and only when sure.** Auto captions garble names and jargon ("sisk" for CISC, "ei x"
  for eax, a lecturer's name). Repair a term only when the context leaves no doubt. If unsure, ask the user. Do not credit a
  named person unless the user or the material names them; otherwise credit the source generically ("a video series on ...").
- **No invented precision.** Cycle counts, sizes and latencies you add for a model are marked illustrative on the page and
  chosen to show the ratio the lecturer described. Do not check them against a chip you have not read about.
- **Several pasted parts are one lecture.** When the user pastes more than one transcript, order them by the lecturer's own
  numbering (day 1, day 2, chapter 3) and merge overlapping material into one sequence. Drop transcript scaffolding
  (timestamps, "Sync to video time", chapter markers) from the page.

## Method

1. **Read the whole lecture before writing.** Note its thesis, its order and every term of art. If it is long, list the
   outline back to the user in 5 to 10 lines and continue unless they object.
2. **Cut it into frames.** One idea per frame, 6 to 12 frames, in the lecturer's order. A frame has a title, two to four short
   paragraphs (about 100 words total) and at most one model. Add a start frame (what and why, with a map that jumps to each
   stage) and a summary frame (one card per idea). Do not add ideas the lecture did not cover.
3. **Design one model per idea that can be played with.** Pick the smallest interaction that makes the lecturer's point
   visible: a slider for an alignment, a toggle for with and without, a step button for a process, a select for variants.
   - It runs on a fixed small example, deterministic, no randomness, no network.
   - It has a one-line readout that says what the reader is looking at ("use 5 of 16 bytes, waste 11").
   - The default state already shows the point; nothing waits for a click to appear.
   - If the lecture gave real data (an instruction sequence, code, a table), use it exactly. Mark any filler you add.
4. **Build the glossary.** List every special word, abbreviation, product name and acronym a newcomer may not know. Define
   each in one or two sentences, in your own words, for the reader, not quoted from the lecture. Attach it to every
   occurrence in the prose, buttons and model labels where it fits, not only the first. Keep entries to what the lecture's
   level needs; do not turn a tooltip into a lecture.
   - **Stack-choice pass.** When a term is a technology the lecture picks for a job (a database, queue, language, framework,
     protocol, cloud service), check whether a more fitting or less exotic option does the same job for the task at hand, and
     add one short sentence to that tooltip. Example: for MongoDB in a plain relational workload, "PostgreSQL fits this
     task as well, with less operational novelty." Say what makes the alternative fit (data shape, maturity, tooling, team
     familiarity) and when the lecture's choice is still right. Prefer the common, boring option when the fit is equal.
     Mark it as added, in the tooltip itself ("Alternative (added):"), because it is your judgement and not the lecturer's.
     Skip terms that are not a choice (acronyms, concepts), and do not invent a rival when the lecture's pick is the
     standard one.
5. **Write the page** (see Page spec). Publish it per the guide's rules if the user wants a link; otherwise write the file.
6. **Check once.** Look at the page at a wide size (about 1280x720) if a screenshot is available: each frame must fit with no
   scrolling and no clipped text. Read every frame against the ledger, and remove any asides that slipped in. Fix what you
   find, then deliver. Do not loop.
7. **Report in a few lines.** What the guide is, the link or path, which numbers are illustrative, and anything you were
   unsure of (a repaired name, a term you defined yourself).

## Page spec

One self-contained HTML file; inline CSS and JS; Google Fonts allowed; no other network use.

- **Frames.** One frame visible at a time, filling the viewport between a top progress bar and a bottom bar. Wide layout is
  two columns: prose left, model right (about 5:6). Under about 860px the columns stack and the frame scrolls on its own.
  `html, body` are `height: 100%`, `body` does not scroll. Start and summary frames use one column.
- **Navigation.** Back and Next buttons, a clickable segment per frame in the progress bar (with the frame title as its
  tooltip), a counter with the frame title, ArrowLeft/ArrowRight/PageUp/PageDown/Home/End keys, and `#step-N` in the URL hash
  so a frame can be linked. Do not capture keys while focus is in a slider or select.
- **Tooltips.** One shared tooltip element, filled from a glossary object keyed by term. A technology term may carry an "Alternative (added)" line from the stack-choice pass, kept to one sentence. Terms are `<span class="t"
  data-k="key">` with a dotted underline, `tabindex="0"`, an `aria-label` carrying the definition, and shown on hover, focus
  and tap. Clamp the tooltip inside the viewport; hide it on Escape, scroll and frame change.
- **Models.** Each has a title ("Model: ..."), controls with `aria-pressed` on toggles, the drawing, and a readout line.
  Mark illustrative numbers on the model itself.
- **Look.** Define colour tokens in a bare `:root`, repeat them for `prefers-color-scheme: dark` and `data-theme="dark"`,
  and style only through tokens. One accent plus separate good, warning and bad colours. Respect `prefers-reduced-motion`,
  show a visible focus outline, and give every control a stable id.
- **Words.** Short, active sentences. The `<title>` is a short noun phrase naming the subject, not the lecture's title with a
  subtitle.

## Do not

- Do not add facts from your own knowledge to make a frame fuller. The only exception is the labelled stack-choice line in a tooltip. If the lecture is thin on a point, the frame is thin.
- Do not summarise the whole lecture into a wall of text, or split one idea over several frames to look thorough.
- Do not use a chart library or framework for a model that a few DOM nodes can draw.
- Do not claim the models were run against real hardware or code. They illustrate the lecturer's description.
