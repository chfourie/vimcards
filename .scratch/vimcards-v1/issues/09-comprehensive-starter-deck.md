# 09 — Comprehensive starter deck (~250 cards)

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

Replace the sample deck with the full curated starter deck: comprehensive core Vim coverage (~250 cards) across the PRD's category map — motions, scrolling & jumps, editing, insert mode, text objects, operators & counts, visual mode, search & replace, registers & macros, windows/panes, tabs, buffers & files, marks, folding, case & numbers, indent & format, command-line mode — plus a `neovim defaults` category for Neovim-specific behaviour (`Y` yanks to end of line, `Q` replays last macro, `gcc`/`gc`, `]d`/`[d`/`<C-w>d`, `K` hover, `<C-l>`, terminal mode `<C-\><C-n>`). Canonical combinations favour the idiomatic form with synonyms as alternates (e.g. `ZZ` canonical, `:wq`/`:x` alternates). Cards carry multiple categories where they logically belong to several. Every card is accurate for stock Neovim.

## Acceptance criteria

- [ ] ~250 cards; a validity test asserts the embedded deck parses and every card passes schema validation
- [ ] A comprehensiveness test asserts a minimum card count and that every expected category is present
- [ ] `neovim defaults` category covers the Neovim-vs-Vim differences listed above
- [ ] Descriptions state what the action does without leaking the keys; keys sides use consistent notation (`<C-w>`, `<Esc>`, etc.)
- [ ] Multi-category cards used where topics genuinely overlap; no near-duplicate cards for synonyms (alternates instead)

## Blocked by

- `01-walking-skeleton-deck-run-tui.md`
