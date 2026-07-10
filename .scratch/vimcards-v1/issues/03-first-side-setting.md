# 03 — First side: description, keys, or random per card

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

The First side setting: each drill can present the description side first, the keys side first, or pick randomly — decided independently per card, so one session mixes both recall directions. Exposed as a CLI flag (e.g. `--first description|keys|random`); the TUI renders whichever side is first and flips to the other.

## Acceptance criteria

- [ ] CLI flag selects first side; default is description-first
- [ ] Keys-first rendering shows the canonical combination (with alternates) before the flip and mode + description after
- [ ] Core-seam tests (seeded): `random` chooses per card independently — a single run contains both directions; `description`/`keys` are uniform
- [ ] A re-queued card may get a fresh random first side on reappearance (random is per presentation-independent per card, not sticky)

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
