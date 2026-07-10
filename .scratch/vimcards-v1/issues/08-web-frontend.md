# 08 — Web frontend

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

The second frontend, per ADR-0001 (`docs/adr/0001-drill-logic-server-side.md`): `vimcards web` starts a localhost HTTP server and opens the browser. A small JSON API (~4 endpoints: start session, current card, flip, grade/advance) drives the same core drill sessions the TUI uses — the page holds no drill logic. The page itself is a single vanilla HTML/CSS/JS file embedded in the binary via `go:embed` (no Node toolchain): a setup panel mirroring the TUI menu (style, first side, category multi-select with counts, last-used defaults), a card view with a flip, Deck Run progress and grading, and Endless Mode. Keyboard controls mirror the TUI (`space`/`enter`, `y`, `n`, `?`) with clickable buttons for mouse use.

## Acceptance criteria

- [ ] `vimcards web` serves on localhost and opens the browser; the binary remains the only artifact (`go build`, no build step)
- [ ] All drill behaviour (shuffle, re-queue, first side, endless no-consecutive-repeat, scope) comes from core sessions via the JSON API; the page contains no session logic
- [ ] Setup panel offers style, first side, and category multi-select with counts, pre-filled from the same last-used settings as the TUI
- [ ] Card flip, grading, progress, end-of-run, and Endless Mode all work with both keyboard and buttons
- [ ] Deck edits are picked up the same way as the TUI (shared deck file and validation)

## Blocked by

- `06-deck-seeding-and-validation.md`
- `07-setup-menu-last-used-defaults.md`
