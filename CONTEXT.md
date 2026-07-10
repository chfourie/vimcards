# vimcards — Ubiquitous Language

A memory/flashcard tool for learning Vim & Neovim keys, with a terminal TUI and a web frontend sharing one core.

## Glossary

- **Card** — a single learnable fact with two sides: one side carries the Vim *mode* and a *description* of an action/motion; the other side carries the *key combination*. A card may belong to more than one category.
- **Deck** — the full collection of cards available to the user. Seeded from the starter deck; owned and editable by the user thereafter.
- **Starter Deck** — the curated, comprehensive set of core Vim cards (plus Neovim-specific defaults) shipped with the tool, used to seed the user's deck on first run.
- **Activity** — what a session does, chosen in setup: one of the drills (Deck Run, Endless Mode) or the Reference. The umbrella term formerly called "drill style"; First side applies only to the drills.
- **Reference** — a read-only, browsable view of the deck for learning by lookup rather than recall: cards grouped by category, each shown with description and canonical combination side by side (plus alternates, and the Vim mode when it is informative). Respects Scope like a drill; no flipping, grading, or shuffling. A card carrying several categories appears under each of them.
- **Layout** — the Reference's presentation, toggleable in place: *flat* (one scrolling column with category headers) or *two-pane* (a category sidebar beside that category's cards). The last-used layout becomes the next session's default.
- **Category** — a named grouping of cards by topic (e.g. "visual mode", "windows/panes", "Neovim defaults"). Cards may carry multiple categories. The user can restrict a drill to one category.
- **Canonical combination** — the single key combination a card teaches as *the* answer; the idiomatic/fastest form when synonyms exist.
- **Alternate** — an equivalent key combination shown alongside the canonical one as supporting information, never as the primary answer.
- **Description side** — the card side carrying the Vim mode and a description of the action/motion.
- **Keys side** — the card side carrying the canonical combination and any alternates.
- **First side** — the drill setting choosing which side a card shows before flipping: `description`, `keys`, or `random`. Random is decided independently per card, forcing bidirectional recall within one session.
- **Deck Run** — a drill through a shuffled deck (or category) where each card appears exactly once and the run ends when the deck is exhausted. Runs are ephemeral: quitting abandons the run.
- **Endless Mode** — a drill that presents a random card each time, with repeats, and never ends. The same card is never dealt twice consecutively (unless the scope holds only one card).
- **Scope** — the set of categories a drill covers (default: all). A card is in scope if it carries any selected category.
- **Self-grade** — after flipping a card in a Deck Run, the user marks it *got it* or *missed it*. Missed cards are re-queued at the end of the run; the run ends only when every card has been got once. Grades are not persisted, and Endless Mode has no grading.
- **Mode** — the Vim mode a card applies to, from a fixed vocabulary: `normal`, `insert`, `visual`, `visual-line`, `visual-block`, `command`, `operator-pending`, `terminal`, `any`.
