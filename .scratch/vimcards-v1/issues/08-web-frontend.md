# 08 — Web frontend

Status: done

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

## Comments

Implemented in `internal/web` plus a `web` subcommand in `main.go`.

- `vimcards web [-port N]` seeds/loads the deck (fail-fast like the TUI), serves the
  embedded page on 127.0.0.1 (ephemeral port by default), and opens the browser; still a
  single `go build` artifact.
- JSON API (5 small endpoints, "~4" per the PRD): `GET /api/setup` (categories with
  counts + last-used settings), `POST /api/session` (start), `GET /api/session`
  (current), `POST /api/session/flip`, `POST /api/session/advance` (grade in a Deck Run,
  deal in Endless Mode). Every response carries only the *visible* face, so even the
  flip round-trips to the core session per ADR-0001 and the page holds no drill logic.
- Deck is re-read through `deck.Load` (same validation and error messages) at every
  setup fetch and session start, so edits are picked up per drill; a malformed deck
  surfaces its exact parse error in the page with a retry.
- Settings are shared with the TUI via `settings.Load/Save`, including the
  all-selected-persists-as-whole-deck rule and `ScopeWithin` degradation.
- Page: single vanilla HTML/CSS/JS file via `go:embed`; system fonts only, no external
  requests, light/dark via `prefers-color-scheme`, reduced-motion respected. Keyboard
  mirrors the TUI (`space`/`enter`, `y`, `n`, `q`/`esc`, `?`) with clickable keycap
  buttons; a Vim-style statusline colored by the current card's mode carries drill
  style, deck path, and Deck Run progress (pos/total, remaining, re-queued, side).
- Deliberate deviation: the setup panel shows per-category counts and selected-count
  but not a live "cards in scope" union — computing an any-match union client-side is
  scope logic ADR-0001 keeps server-side.
- Per the PRD's testing decisions the HTTP layer and page are untested thin views;
  verified end-to-end against a temp `XDG_CONFIG_HOME` (full Deck Run with re-queue to
  completion, endless no-consecutive-repeat, keyboard and button flows via headless
  Chrome, deck-edit pickup, malformed-deck error).
