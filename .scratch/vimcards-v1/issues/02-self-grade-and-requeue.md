# 02 — Self-grade and missed-card re-queue

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

Turn the Deck Run into a learning loop. After flipping a card, the user self-grades: `y` (got it) advances; `n` (missed it) re-queues the card at the end of the run. The run ends only when every card has been got once. The TUI shows progress (position, cards remaining, re-queued count) and a completion screen when the run ends. Grades are not persisted; quitting abandons the run (ephemeral, per the PRD).

## Acceptance criteria

- [ ] After flip, `y` marks got-it and advances; `n` re-queues the card at the end of the run
- [ ] Core-seam tests (seeded): a missed card reappears after the initial pass; a run ends only when all cards are got once; a card missed repeatedly keeps returning
- [ ] Grading keys are inert before the flip
- [ ] TUI shows run progress including re-queued count, and an end-of-run screen
- [ ] No grading state survives quitting

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
