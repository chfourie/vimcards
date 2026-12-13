# vimcards — Ubiquitous Language

A memory/flashcard tool for learning Vim & Neovim keys, with a terminal TUI and a web frontend sharing one core.

## Glossary

- **Card** — a single learnable fact with two sides: one side carries the Vim *mode* and a *description* of an action/motion; the other side carries the *key combination*. A card may belong to more than one category. A card is identified by its mode and key combination: no two cards in the Deck share both.
- **Deck** — the full collection of cards available to the user: the cards of every enabled Pack, after higher layers have replaced or hidden lower ones.
- **Pack** — a named set of cards, owned and editable by the user. The tool ships `vim` (core Vim plus Neovim-specific defaults) and `lazyvim` (LazyVim's default keymaps); a shipped Pack is copied into the user's configuration when first enabled. Users may also write Packs of their own (e.g. `personal`, for their own keymaps). A Pack is enabled, disabled or available; a disabled Pack is kept but contributes nothing to the Deck, and an available Pack is a shipped Pack not yet copied into the user's configuration. Packs are layered: `vim` at the base, then the other shipped Packs, then the user's own. A card replaces any lower-layer card with the same mode and key combination, and a Pack may hide a lower-layer card outright when its keys no longer do anything. Two cards in the same layer may not share a mode and key combination. _Avoid_: Starter Deck (retired; it is now the `vim` Pack).
- **Tier** — a card's importance for day-to-day editing: `essential` (needed to work a full day without leaving the editor), `useful`, or `rare`. A card without a Tier is `useful`.
- **Activity** — what a session does, chosen in setup: one of the drills (Deck Run, Endless Mode), the Daily Review, or the Reference. The umbrella term formerly called "drill style"; First side applies only to the drills.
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
- **Daily Review** — the Activity for learning across days: presents every Due card plus the day's Ration of New cards. Always shows the description side first, so the user produces the keys, and always covers the whole Deck regardless of Scope. Self-graded like a Deck Run, with missed cards re-queued until got once. The only Activity that reads or changes Progress; the drills stay ephemeral.
- **Progress** — what the tool remembers about the user's learning: each reviewed card's Box and the day it is next Due. Progress for a card that is no longer in the Deck is kept, so the card resumes where it left off if it returns.
- **Box** — how well a card is known, from 1 (just met or just missed) to 5 (solid); each Box waits longer than the last before the card is Due again. The first answer of the day decides: got it moves the card up one Box, missed it returns the card to Box 1. A New card got on first sight starts in Box 2.
- **Known** — a card in Box 3 or higher: got on at least two successive reviews. The measure of how much of a Tier the user has learned.
- **Due** — a reviewed card whose wait has elapsed: scheduled for today or earlier.
- **New** — a card that has never been reviewed in a Daily Review.
- **Ration** — how many New cards a Daily Review introduces per calendar day. New cards are introduced by Tier (`essential`, then `useful`, then `rare`); within a Tier each Pack is introduced in its own order, the Ration shared between Packs in proportion to what each has left. The user may pull the next Ration early.
- **Today's keys** — the list of New cards introduced today, shown when a Daily Review ends: the user's practice list for hands-on work in the editor.
- **Scope** — the set of categories a drill covers (default: all). A card is in scope if it carries any selected category.
- **Self-grade** — after flipping a card in a Deck Run or Daily Review, the user marks it *got it* or *missed it*. Missed cards are re-queued at the end; the run or review ends only when every card has been got once. A Deck Run's grades are not persisted, a Daily Review's grades update Progress, and Endless Mode has no grading.
- **Mode** — the Vim mode a card applies to, from a fixed vocabulary: `normal`, `insert`, `visual`, `visual-line`, `visual-block`, `command`, `operator-pending`, `terminal`, `any`.
