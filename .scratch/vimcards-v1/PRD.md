# PRD: vimcards v1 — Vim/Neovim flashcard drill tool

Status: ready-for-agent

## Problem Statement

I'm learning Vim/Neovim and there are far too many keys, motions, and combinations to absorb by osmosis. I have no structured way to drill them: I forget keys I've looked up before, I don't know which areas (visual mode, window management, text objects) I'm weak in, and generic flashcard apps don't come with a good, comprehensive Vim deck or live where I work — the terminal.

## Solution

vimcards is a flashcard drill tool with two frontends — a terminal TUI (the default) and a local web app — sharing one deck and one set of drill rules. Each Card has a **description side** (the Vim mode plus a description of the action/motion) and a **keys side** (the canonical key combination, plus any alternates). I flip cards one by one, choosing which side is presented first — description, keys, or random per card.

I can drill two ways: a **Deck Run** works through a shuffled deck where each card appears exactly once and I self-grade each card (missed cards come back at the end of the run until I've got everything once); **Endless Mode** deals a random card forever, with repeats but never the same card twice in a row. I can scope any drill to one or more **Categories** (e.g. "visual mode", "windows/panes") to drill in on a weak area.

The tool ships with a comprehensive starter deck (~250 cards) covering core Vim plus Neovim-specific defaults, written to a human-editable YAML file on first run so I can tweak, add, and prune cards in vim itself.

## User Stories

1. As a Vim learner, I want a deck of flashcards where one side shows the mode and description of an action and the other side shows the key combination, so that I can memorise Vim keys through active recall.
2. As a Vim learner, I want to view cards one at a time and flip each card to reveal its other side, so that I can test my recall before seeing the answer.
3. As a Vim learner, I want to choose the description side as the first side, so that I can practise recalling keys from what I want to do.
4. As a Vim learner, I want to choose the keys side as the first side, so that I can practise recognising what a key combination does.
5. As a Vim learner, I want a random first-side option decided independently per card, so that a single session forces bidirectional recall and I can't settle into one direction.
6. As a Vim learner, I want a Deck Run that shuffles the in-scope deck and presents every card exactly once, so that I can systematically get through the whole deck.
7. As a Vim learner, I want to self-grade each card in a Deck Run as "got it" or "missed it" after flipping, so that the tool knows which cards I haven't recalled yet.
8. As a Vim learner, I want missed cards re-queued at the end of the current Deck Run until every card has been got once, so that a run doesn't end while I still have gaps.
9. As a Vim learner, I want a clear end-of-run screen when a Deck Run completes, so that I know I've recalled every in-scope card.
10. As a Vim learner, I want an Endless Mode that deals a random card each time with no end and possible repeats, so that I can drill casually without committing to a full run.
11. As a Vim learner, I want Endless Mode to never deal the identical card twice consecutively (unless only one card is in scope), so that the randomness doesn't feel broken.
12. As a Vim learner, I want to scope a drill to one or more categories (a card qualifies if it carries any selected category), so that I can drill in on a weak area like visual mode or window management.
13. As a Vim learner, I want cards to carry multiple categories where they logically belong to several, so that a card like `<C-w>v` shows up whether I drill "windows/panes" or a related topic.
14. As a Vim learner, I want the category picker to list the categories actually present in my deck with card counts, so that I can see what's available without consulting documentation.
15. As a Vim learner, I want a comprehensive starter deck (~250 cards) covering core Vim — motions, scrolling & jumps, editing, insert mode, text objects, operators & counts, visual mode, search & replace, registers & macros, windows/panes, tabs, buffers & files, marks, folding, case & numbers, indent & format, command-line mode — so that I don't have to author content before the tool is useful.
16. As a Neovim user, I want a "neovim defaults" category covering Neovim-specific behaviours (`Y`, `gcc`/`gc`, `]d`/`[d`, `K`, `Q`, `<C-l>`, terminal-mode `<C-\><C-n>`), so that I learn Neovim's actual defaults, not just classic Vim.
17. As a Vim learner, I want each card to show one canonical key combination as the answer, with any equivalent alternates displayed as secondary information, so that I learn the idiomatic form without being misled into thinking a valid synonym is wrong.
18. As a Vim learner, I want each card's description side to state the Vim mode it applies to, so that I know the context in which the keys work.
19. As the deck owner, I want the starter deck written to a human-editable YAML file in my config directory on first run, so that I can edit, add, and remove cards with vim itself.
20. As the deck owner, I want the tool to always read the deck from my config file after first run, so that my edits are what I drill, permanently.
21. As the deck owner, I want a clear, specific error message when my deck file is malformed (bad YAML, unknown mode, missing fields), so that I can fix my edit quickly instead of guessing.
22. As a terminal user, I want running `vimcards` to open a TUI setup menu with drill style, first side, and category scope pre-selected from my last-used settings, so that my habitual drill is just `vimcards` + enter.
23. As a terminal user, I want CLI flags to specify drill style, first side, and categories, so that I can skip the menu entirely once I know what I want.
24. As a terminal user, I want to flip with `space`/`enter`, grade with `y`/`n`, back out with `q`/`esc`, and see a help overlay with `?`, so that the drill is fully keyboard-driven with minimal keys.
25. As a terminal user, I want the TUI to show my progress through a Deck Run (position, remaining, re-queued count), so that I know how far I have to go.
26. As a web user, I want `vimcards web` to serve the same tool as a local web page and open it in my browser, so that I can drill in a more visual setting when I prefer it.
27. As a web user, I want the web page to support the same keyboard controls as the TUI plus clickable buttons, so that I can use either keyboard or mouse.
28. As a web user, I want the web app to use the same deck file and identical drill rules as the TUI, so that behaviour never differs between frontends.
29. As a user of either frontend, I want quitting mid-run to simply abandon the run (no prompts, no saved state), so that the tool stays simple and a fresh shuffle is always one command away.
30. As a user, I want my last-used drill settings (style, first side, scope) persisted between launches as menu defaults, so that repeat sessions have zero friction.
31. As a user, I want the tool distributed as a single self-contained binary, so that installation is dropping one file into my `$PATH`.

## Implementation Decisions

All decisions below were resolved in a design grilling session; the domain glossary is `CONTEXT.md` and the architectural decision record is `docs/adr/0001-drill-logic-server-side.md`. Use the glossary's terms in code and docs.

- **Language & shape**: Go, single binary. TUI built with Bubble Tea; it is the default command. `vimcards web` starts a localhost HTTP server serving an embedded web page and opens the browser.
- **One core, thin frontends** (ADR-0001): all drill logic — deck loading/validation, shuffling, scope filtering, per-card first-side selection, missed-card re-queueing, endless no-consecutive-repeat draw — lives once in a core Go package exposing a drill-session API (start session with deck + scope + style + first side; then current card / flip / grade / advance). The TUI consumes it directly; the web frontend consumes it via a small localhost JSON API (~4 endpoints: start session, get current card, flip, grade/advance). The web page must not grow session logic of its own.
- **Web page**: a single vanilla HTML/CSS/JS page embedded in the binary via `go:embed`. No Node toolchain, no build step; `go build` is the whole pipeline.
- **Deck storage**: starter deck embedded in the binary; on first run it is written to the user config directory (`~/.config/vimcards/deck.yaml` per XDG conventions) and the tool always reads from that file thereafter.
- **Card schema** (YAML): each card has `mode` (fixed vocabulary: `normal`, `insert`, `visual`, `visual-line`, `visual-block`, `command`, `operator-pending`, `terminal`, `any`), `description` (string), `keys` (the canonical combination, string), optional `alternates` (list of strings), and `categories` (list of free-form strings). No `id` field — a card is identified by content; nothing persists across sessions. Categories are defined by use; the picker derives the list from the cards.
- **Drill semantics**: Deck Run = shuffle in-scope cards, each appears once; after flipping, the user grades got-it/missed-it; missed cards re-queue at the end; the run ends when every card has been got once. Runs are ephemeral — quitting abandons them. Endless Mode = random draw with repeats, never the same card twice consecutively (except single-card scope), no grading, no end. First side `random` is decided independently per card. Scope is a set of categories, default all; a card is in scope if it carries any selected category.
- **Randomness**: the core takes an injectable random source so tests can seed it deterministically.
- **Setup flow**: menu-first with last-used settings persisted (small config file alongside the deck) as defaults; CLI flags (drill style, first side, categories) bypass the menu.
- **Controls** (TUI, mirrored in web with buttons added): `space`/`enter` flip (and advance in Endless Mode), `y` got it, `n` missed it, `q`/`esc` back out, `?` help. No back-navigation — re-queueing is the see-it-again mechanism.
- **Starter deck**: comprehensive (~250 cards) across the categories listed in user story 15, plus `neovim defaults`. Canonical combinations favour the idiomatic/faster form (e.g. `ZZ` canonical, `:wq` alternate).

## Testing Decisions

- **One seam**: the core drill-session API. Tests construct a session from an in-memory deck with a seeded random source and drive it exactly as a frontend would (current card → flip → grade → advance), asserting only externally observable behaviour: every card appears exactly once per Deck Run pass, missed cards reappear after the initial pass and the run ends only when all are got, endless draws never repeat consecutively, scope filtering by any-category-match, per-card random first side, single-card-scope edge cases, empty-scope handling.
- **Deck parsing through the same package**: bytes in → cards or a descriptive error out (malformed YAML, unknown mode, missing required fields).
- **Starter deck validity as a test**: the embedded deck must parse and every card must pass validation; also assert rough comprehensiveness (e.g. minimum card count, expected categories present).
- **What makes a good test here**: behaviour, not implementation — no asserting on internal queue ordering or shuffle internals beyond what a user observes; determinism comes only from the injected seed.
- **Not tested**: the Bubble Tea TUI and the web page/HTTP layer — thin views per ADR-0001. No prior art in the repo; this PRD establishes the convention.

## Out of Scope

- Persistence of learning state: no spaced repetition, no stats, no history of grades across sessions.
- Resumable Deck Runs (quitting always abandons; may be added later without breaking anything).
- Back-navigation to a previous card.
- In-app deck editing (the YAML file edited externally is the editing interface).
- Multi-user, sync, hosting the web app anywhere but localhost.
- Non-default keymaps/plugins in the starter deck (users add their own cards).

## Further Notes

- Glossary: `CONTEXT.md` (Card, Deck, Starter Deck, Category, Scope, Deck Run, Endless Mode, First side, Self-grade, Canonical combination, Alternate, Mode, Description side, Keys side).
- ADR: `docs/adr/0001-drill-logic-server-side.md` — drill logic stays in the Go core; web frontend is a thin client over a localhost JSON API.
- Neovim-vs-Vim differences worth encoding in the starter deck: `Y` yanks to end of line, `Q` replays the last recorded macro, `gcc`/`gc` comment operators, `]d`/`[d`/`<C-w>d` diagnostics, `K` LSP hover, `<C-l>` clears search highlight, terminal mode and `<C-\><C-n>`.
