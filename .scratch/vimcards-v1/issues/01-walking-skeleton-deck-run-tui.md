# 01 — Walking skeleton: minimal Deck Run in the TUI

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

The end-to-end skeleton every other slice hangs off: a Go binary where running `vimcards` starts a Deck Run over a small embedded sample deck (~15 real Vim cards). The core package owns the drill-session API (start a session from a deck; current card / flip / advance) with an injectable random source, and parses cards from YAML using the PRD's card schema (`mode` from the fixed vocabulary, `description`, `keys`, optional `alternates`, `categories`). The Bubble Tea TUI shows the description side (mode + description), flips to the keys side (canonical combination, alternates as secondary info) on `space`/`enter`, advances to the next card, and shows a simple end screen when the shuffled deck is exhausted. `q`/`esc` quits.

No grading, no first-side setting, no scope, no menu yet — description-first, whole deck, one pass.

## Acceptance criteria

- [ ] `go build` produces a single self-contained binary; running it starts a Deck Run immediately
- [ ] Cards are parsed from YAML with the full schema; unknown `mode` values are rejected
- [ ] The session shuffles via an injectable random source; core-seam tests with a fixed seed assert every card appears exactly once per run and the run ends when exhausted
- [ ] TUI: description side first, `space`/`enter` flips to the keys side (alternates rendered as secondary), then advances; `q`/`esc` quits; end-of-run screen shown
- [ ] All drill logic lives in the core package; the TUI is a thin view (per ADR-0001)

## Blocked by

None - can start immediately.
