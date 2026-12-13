# Plugin-window keys get context modes, not a separate context field

LazyVim's explorer and pickers bind single keys (`a`, `d`, `r`, `<CR>`, `<C-k>`…) that collide with stock normal and insert cards. Since a card's identity is its mode plus its keys (ADR-0003) and a higher-layer card with the same identity replaces the lower one (ADR-0002), the `lazyvim` Pack could not carry them without wiping out stock cards. The Mode vocabulary therefore gains two context modes, `explorer` and `picker`, naming where the keys apply rather than which Vim mode is active.

## Considered Options

- **A separate `context` field in the identity** — rejected: it would change the identity shape that Progress files, hides and layering all key on, for a need that two vocabulary entries meet; the drill face, Reference badge and web page already show the mode, so a context mode is displayed with no new UI.
- **Describing the context and leaving the keys out** — rejected: it is how the gap arose, and it leaves the explorer's essential file operations untaught.

## Consequences

Mode no longer always names a Vim mode. A picker's prompt is in insert mode and its list in normal mode, but both are `picker` cards. Moving an existing card onto a context mode gives it a new identity, so any Progress for the old identity is kept and ignored, and a user's own copy of the `lazyvim` Pack keeps its old cards until they reset it to the shipped version on the Packs screen. Another plugin window with colliding keys needs another context mode.
