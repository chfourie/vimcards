# 05 — Reference in the web frontend

Status: ready-for-agent

## Parent

`.scratch/reference-section/PRD.md`

## What to build

Feature parity for the browser: the web frontend gains the Reference, mirroring the TUI's two layouts and in-place toggle.

A new read-only GET endpoint returns the scoped, category-grouped reference — categories in order, each with its cards (mode, description, keys, alternates) — produced by the same core reference-building function the TUI uses. No session or server-side state is involved; the endpoint is a pure projection of the deck.

The web page offers Reference as an activity alongside the drills, respecting the category scope chosen in the web setup. It renders both the flat and two-pane layouts client-side with a toggle, following the shared card-line rule (keys then description, mode badge only when informative, alternates as secondary text).

## Acceptance criteria

- [ ] A read-only GET endpoint returns the grouped reference for a given category scope; omitting the scope returns the whole deck.
- [ ] The web setup offers Reference as an activity next to the drills; the chosen category scope applies to it.
- [ ] The page renders the flat layout (scrolling column with category headers and a way to jump between categories) and the two-pane layout (category sidebar plus that category's cards), with a toggle between them.
- [ ] Card lines follow the shared rule: keys then description; mode badge only for modes other than `normal`/`any`; alternates as secondary "(also …)" text.
- [ ] The web Reference is strictly read-only: no flipping, grading, or session mutation.
- [ ] The web layer remains an untested thin view, consistent with the codebase's testing decisions.

## Blocked by

- `.scratch/reference-section/issues/03-two-pane-layout-and-toggle.md`
