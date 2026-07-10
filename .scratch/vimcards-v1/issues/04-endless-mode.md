# 04 — Endless Mode

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

The second drill style: Endless Mode (e.g. `--endless`) deals a random card each time with no end — repeats allowed, but never the identical card twice consecutively unless only one card is in scope. There is no grading and no progress; `space`/`enter` flips and then advances to the next random card, forever, until the user quits.

## Acceptance criteria

- [ ] Endless Mode runs indefinitely; `q`/`esc` is the only exit
- [ ] Core-seam tests (seeded): over many draws, no two consecutive cards are identical; repeats do occur; a single-card scope deals that card repeatedly
- [ ] No grading keys and no run progress are shown in Endless Mode
- [ ] First side setting (issue 03) applies per dealt card

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
