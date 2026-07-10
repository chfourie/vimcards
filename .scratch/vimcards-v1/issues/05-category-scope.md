# 05 — Category scope

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

Scope a drill to a set of categories via a repeatable CLI flag (e.g. `--cat "visual mode" --cat "windows/panes"`). A card is in scope if it carries **any** selected category; default scope is the whole deck. Categories are free-form strings defined by use on cards — no registry. Works for both drill styles.

## Acceptance criteria

- [ ] Repeatable category flag restricts the drill; unscoped runs cover the whole deck
- [ ] Core-seam tests: any-match semantics (a multi-category card qualifies via any one of them); combining categories unions their cards without duplicates
- [ ] An empty scope (no matching cards, e.g. a typo'd category) produces a clear error listing available categories, not an empty drill
- [ ] Works in both Deck Run and Endless Mode

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
