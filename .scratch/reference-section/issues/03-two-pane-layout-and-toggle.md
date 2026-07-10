# 03 — Two-pane layout and the layout toggle

Status: ready-for-agent

## Parent

`.scratch/reference-section/PRD.md`

## What to build

The Reference's second **Layout** and the means to switch: a **two-pane** layout with a category sidebar (names and card counts) on the left and the selected category's cards on the right, plus a single key that toggles between flat and two-pane in place, without leaving the view.

In the two-pane layout the sidebar selection moves independently of the card pane's scrolling, so long categories are fully readable. Card lines follow the same rendering rule as the flat layout. Changing the sidebar selection shows that category's cards from the top.

The last-used layout is persisted with the other settings and restored, so the Reference always opens the way the user left it.

This slice also deletes the throwaway prototype directory (and its notes), since both validated layouts now exist for real.

## Acceptance criteria

- [ ] A single key toggles between flat and two-pane while inside the Reference; the toggle is listed in the `?` help overlay.
- [ ] Two-pane layout: sidebar lists the in-scope categories with card counts; the right pane shows the selected category's cards using the shared card-line rule.
- [ ] Sidebar selection movement and card-pane scrolling are independent; selecting a different category resets the pane to its top.
- [ ] The last-used layout is persisted and restored as the default, covered by tests at the existing settings seam.
- [ ] The prototype directory and its notes are deleted.

## Blocked by

- `.scratch/reference-section/issues/02-reference-activity-flat-layout-tui.md`
