# Drill logic stays in the Go core; the web frontend is a thin client

vimcards ships as one Go binary with two frontends (a Bubble Tea TUI and `vimcards web`, which serves an embedded page on localhost). To keep a single implementation of the drill rules — shuffling, missed-card re-queueing, per-card first-side selection — the drill session state machine lives in the Go core, and the web page drives it through a small localhost JSON API (start session, current card, flip, grade) doing rendering and keypresses only. This means even flipping a card round-trips to the server, which looks odd for a flashcard page, but latency on localhost is nil.

## Considered Options

- **Ship the deck to the browser and reimplement drill logic in JS** — rejected: two implementations of shuffle/re-queue/first-side would drift, defeating the reason we chose a single binary.
- **Compile the Go core to WASM and run it client-side** — rejected: adds a WASM build pipeline that is disproportionate for a tool of this size.

## Consequences

Future drill features (e.g. resumable runs, persistence, spaced repetition) are implemented once in the Go core and both frontends get them for free. The web page must not grow session logic of its own; if it starts to, revisit this ADR.
