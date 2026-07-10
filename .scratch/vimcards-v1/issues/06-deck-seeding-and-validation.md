# 06 — Deck seeding and validation UX

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

Make the deck the user's own. On first run, the embedded starter deck is written to the user's config directory (`~/.config/vimcards/deck.yaml`, following XDG conventions); every subsequent run reads exclusively from that file, so user edits are what gets drilled. Malformed decks fail fast with specific, fixable error messages (bad YAML syntax, unknown mode, missing required field — each naming the offending card/line where possible). The seeded file never overwrites an existing one.

## Acceptance criteria

- [ ] First run creates the config directory and writes the embedded deck; a message tells the user where their deck lives
- [ ] Subsequent runs read only the user file; edits (add/change/remove cards) are reflected in drills
- [ ] An existing deck file is never overwritten or re-seeded
- [ ] Core-seam tests: descriptive errors for invalid YAML, unknown `mode`, and missing `description`/`keys`; error output identifies the offending card
- [ ] Both frontends (once the web exists) share the same file and validation path

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
