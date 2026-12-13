# Progress is keyed by mode + keys and scheduled with Leitner boxes

The Daily Review needs to remember each card across sessions, which reverses v1's "nothing persists" stance and forces a card identity. A card is identified by its mode and key combination, with no `id` field, and Progress stores a Box (1–5) and a next-due day per identity. Scheduling is plain Leitner: waits of 1/2/4/8/16 days, got it moves up one Box, missed it returns to Box 1.

Mode + keys was chosen because it is already unique across the shipped cards, it is true to the domain (on one setup a key in a mode does exactly one thing), and it is the same identity Pack layering uses to decide which card replaces which. Editing a description keeps a card's history; changing its keys makes it a new card, which is the right outcome since the thing to recall changed.

## Considered Options

- **An explicit `id` per card** — rejected: hand-edited YAML is the editing interface, and ids are a chore to invent and easy to duplicate or forget when adding cards in an editor.
- **SM-2 or FSRS scheduling** — rejected: the tool's purpose is a ramp-up of a few weeks, where intervals beyond about a week rarely fire; a tuned algorithm adds parameters and opacity for no observable gain, while Leitner is explainable in one sentence and trivially testable.

## Consequences

Progress keeps one history per card, not one per direction: the Daily Review always shows the description first. Progress for an identity that is no longer in the Deck is kept and ignored, so disabling a Pack and re-enabling it loses nothing. Swapping the scheduler later means migrating stored Boxes into the new algorithm's state.
