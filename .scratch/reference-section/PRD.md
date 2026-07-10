# PRD: Reference section — browse the deck as a cheat sheet

Status: ready-for-agent

## Problem Statement

Drilling is recall practice, but when I'm learning a new area of Vim I often just want to *read* — skim everything the deck knows about, say, text objects or windows/panes, see the keys next to their descriptions, and absorb the landscape before I drill it. Today the only way to see a card's two sides together is to flip through a drill one card at a time, which is slow, shuffled, and graded. I end up reaching for external cheat sheets that don't match my own deck.

## Solution

vimcards gains a **Reference**: a read-only, browsable view of the deck for learning by lookup rather than recall. Cards are grouped by Category, each line showing the description and canonical combination side by side, with alternates and the Vim mode where informative. It is generated from the same deck the drills use — no separate content — and respects Scope exactly like a drill.

The setup menu's first row becomes an **Activity** row: Deck Run, Endless Mode, or Reference. The existing category multi-select scopes whichever activity is chosen; First side dims when Reference is selected since it only applies to drills. Inside the Reference, a key toggles between two **Layouts** — *flat* (one scrolling column with category headers and category-jump keys) and *two-pane* (a category sidebar beside that category's cards) — and the last-used layout is remembered like the other settings. The web frontend mirrors both layouts and the toggle, and a `-reference` CLI flag opens the Reference directly, bypassing the menu.

## User Stories

1. As a Vim learner, I want a Reference view showing every in-scope card's description and canonical combination side by side, so that I can learn by reading rather than recall drilling.
2. As a Vim learner, I want the Reference grouped by category with a header per category, so that I can study one topic area as a coherent unit.
3. As a Vim learner, I want the Reference built from my own deck (including my edits), so that what I read is exactly what I will later drill.
4. As a Vim learner, I want to scope the Reference to one or more categories using the same category multi-select as drills, so that I can focus my reading on a weak area.
5. As a Vim learner, I want a card that carries several categories to appear under each of them, so that I find it whichever topic I'm reading.
6. As a Vim learner, I want each Reference line to show the card's alternates alongside the canonical combination, so that I recognise valid synonyms when I see them in the wild.
7. As a Vim learner, I want the Vim mode shown on a Reference line only when it is informative (not `normal` or `any`), so that mode context is visible without badging every line with noise.
8. As a terminal user, I want the setup menu's first row to offer Reference as a third Activity next to Deck Run and Endless Mode, so that reading and drilling are reached through one habitual menu.
9. As a terminal user, I want the First side field visibly dimmed/inapplicable while Reference is the selected Activity, so that the menu doesn't imply a setting that has no effect.
10. As a terminal user, I want my chosen Activity persisted as the next launch's default, so that if I'm in a reading phase, `vimcards` + enter goes straight back to the Reference.
11. As a terminal user, I want a flat layout — one scrolling column of category sections — so that I can read the whole scoped deck linearly.
12. As a terminal user, I want to scroll the flat layout with familiar Vim-style keys (line, half-page, top/bottom) and jump between category sections, so that navigation feels like home.
13. As a terminal user, I want a two-pane layout with a category sidebar on the left and the selected category's cards on the right, so that I can look up one topic without scrolling past others.
14. As a terminal user, I want to move the sidebar selection and scroll the card pane independently in the two-pane layout, so that long categories are fully readable.
15. As a terminal user, I want a single key that toggles between flat and two-pane while inside the Reference, so that I can switch reading modes without leaving the view.
16. As a terminal user, I want my last-used Reference layout persisted and restored, so that the Reference always opens the way I like it.
17. As a terminal user, I want the Reference to show a help overlay on `?` listing its bindings, consistent with the drills and setup menu, so that I can discover its keys in place.
18. As a terminal user, I want to leave the Reference with the usual quit keys, so that exiting behaves like everywhere else in the app.
19. As a CLI user, I want a `-reference` flag that opens the Reference directly, bypassing the setup menu, so that a lookup is one shell command.
20. As a CLI user, I want `-reference` to combine with `-cat` for scoping, so that `vimcards -reference -cat "motions"` reads as it says.
21. As a CLI user, I want a clear error if I combine `-reference` with drill-only flags (`-first`, `-endless`), so that contradictory invocations fail fast instead of silently ignoring a flag.
22. As a web user, I want a Reference view in the web frontend with the same grouped card lines, so that both frontends stay at feature parity.
23. As a web user, I want both flat and two-pane layouts with the same toggle in the browser, so that the reading experience matches the terminal.
24. As a web user, I want the web Reference to respect the category scope I chose in the web setup, so that scoping means the same thing everywhere.
25. As a Vim learner, I want the Reference to be strictly read-only — no flipping, grading, or shuffling — so that reading mode never mutates or pretends to be a drill.
26. As a returning user, I want my previously persisted drill-style setting to keep working after the rename to Activity, so that the upgrade doesn't reset my defaults.

## Implementation Decisions

- **Vocabulary**: the umbrella concept "drill style" is renamed **Activity** (values: Deck Run, Endless Mode, Reference) across the core type, the setup menu label, the persisted setting, and the glossary. `CONTEXT.md` already defines *Activity*, *Reference*, and *Layout*.
- **Single source of truth**: the Reference is a pure projection of the deck; it introduces no new content or storage. Per ADR-0001, the grouping/ordering logic lives in core and both frontends are thin views over it.
- **Core**: a reference-building function in core takes the deck and a category scope and returns the in-scope cards grouped by category, categories in the deck's sorted order, each card listed under every category it carries. Frontends never group cards themselves.
- **Card line rendering rule** (both frontends): canonical keys, then description; a mode badge only when the mode is not `normal`/`any`; alternates always appended as secondary "(also …)" information. This rule was validated in a TUI prototype.
- **Setup menu**: the style row becomes the Activity row with three options; First side renders dimmed and is ignored while Reference is selected; the category multi-select and the "cards in scope" counter apply to the Reference unchanged. Starting with zero categories selected is rejected exactly as for drills.
- **Layouts** (validated in the prototype; a third dense multi-column variant was rejected): *flat* — one scrolling column, category header lines, line/half-page scrolling, top/bottom jumps, and next/previous-category jumps; *two-pane* — category sidebar with counts on the left, the selected category's cards on the right, independent pane scrolling. One key toggles between them in place.
- **Settings**: the persisted last-used settings gain the Activity (replacing drill style, with backward-compatible reading of the old value) and the Reference layout.
- **Web API**: a new read-only GET endpoint returns the scoped, category-grouped reference (categories in order, each with its cards: mode, description, keys, alternates). The web page renders both layouts client-side with a toggle; no session or server-side state is involved.
- **CLI**: a `-reference` flag bypasses the menu; it combines with repeatable `-cat` and conflicts with `-first` and `-endless` (error on the combination).
- **Help overlay**: the Reference gets its own binding set in the existing `?` help overlay system.
- **Prototype cleanup**: the throwaway prototype directory is deleted as part of implementing the real view.

## Testing Decisions

- Good tests exercise external behaviour at package seams — inputs in, observable outputs/state out — never rendering details or internal representations.
- **core** (existing seam, the primary one): the reference-building function — grouping, category ordering, scope filtering, multi-category duplication, empty-scope behaviour — and the Activity rename. Prior art: the existing scope, deck-run, endless, and drill-style tests in core.
- **settings** (existing seam): persistence and restoration of Activity and Reference layout, including backward-compatible reading of a previously persisted drill-style value. Prior art: the existing settings round-trip tests.
- No new seams: the TUI models, web handlers, and page remain untested thin views, consistent with the rest of the codebase.

## Out of Scope

- Any new reference *content* beyond the deck's cards (prose explanations, tips, external links).
- Search or filtering within the Reference beyond category scoping.
- Editing cards from the Reference view.
- Printing/exporting the cheat sheet.
- Reordering cards within a category (deck order is kept).
- The rejected dense multi-column "cheat sheet" layout.
- Web-frontend tests or any new testing seams.

## Further Notes

- Design was validated with a throwaway TUI prototype (`prototype/reference/`, verdict recorded in its `NOTES.md`); the prototype and notes should be deleted once the real view ships.
- The glossary updates in `CONTEXT.md` (Activity, Reference, Layout) are already committed to the working tree and are the naming authority for this feature.
