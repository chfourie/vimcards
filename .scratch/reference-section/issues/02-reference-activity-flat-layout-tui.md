# 02 — Reference activity with flat layout in the TUI

Status: ready-for-agent

## Parent

`.scratch/reference-section/PRD.md`

## What to build

The tracer bullet: a working Reference reachable end-to-end in the TUI. The setup menu's Activity row gains **Reference** as a third option next to Deck Run and Endless Mode; choosing it opens a read-only view of the in-scope deck in the **flat layout** — one scrolling column of category sections.

The grouping logic lives in core (per ADR-0001, frontends stay thin views): a reference-building function takes the deck and a category scope and returns the in-scope cards grouped by category, categories in sorted order, each card appearing under every category it carries. The TUI renders that structure.

Each card line follows the rule validated in the prototype: canonical keys, then description; a mode badge only when the mode is not `normal`/`any`; alternates always appended as secondary "(also …)" information.

Setup-menu behaviour: the category multi-select and in-scope card count apply to the Reference unchanged; zero selected categories is rejected as for drills; **First side renders dimmed and is ignored** while Reference is selected. The chosen Activity is persisted as the next launch's default, so a Reference-reading phase makes `vimcards` + enter open the Reference.

## Acceptance criteria

- [ ] Core exposes a reference-building function (deck + scope → ordered categories with their cards) tested at the existing core seam: grouping, sorted category order, scope filtering, multi-category duplication, and whole-deck (nil scope) behaviour.
- [ ] The setup menu's Activity row offers Deck Run / Endless Mode / Reference; First side is visibly dimmed and has no effect while Reference is selected.
- [ ] Starting the Reference from setup opens the flat layout scoped to the selected categories; category headers separate the sections.
- [ ] Card lines show keys then description; the mode badge appears only for modes other than `normal`/`any`; alternates render as secondary "(also …)" text whenever present.
- [ ] Flat-layout navigation: line scrolling, half-page scrolling, jump to top/bottom, and next/previous-category jumps, all with Vim-style keys.
- [ ] `?` shows a help overlay listing the Reference's bindings, consistent with the drills and setup menu; the usual quit keys leave the view.
- [ ] The Reference is strictly read-only: no flipping, grading, or shuffling anywhere in the flow.
- [ ] The last-used Activity (including Reference) is persisted and restored as the setup default, covered at the existing settings seam.

## Blocked by

- `.scratch/reference-section/issues/01-rename-drill-style-to-activity.md`
