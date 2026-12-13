# Typed answers stay in the terminal, on the kitty keyboard protocol

A Typed answer needs vimcards to hear exactly which key was pressed. A classic terminal cannot say: `<C-i>` and `<Tab>` arrive as the same byte, as do `<C-m>` and `<CR>`, and `<C-[>` and `<Esc>`, while `<C-/>` arrives as `<C-_>`, `<S-CR>` as `<CR>`, and an Alt chord as whatever character the terminal types for it. `<C-Space>` and `<C-^>` do arrive intact. We keep the terminal TUI as the one place Typed answers happen and move it to Bubble Tea v2, which turns on the kitty keyboard protocol where the terminal supports it and reports whether it does. A card whose keys cannot reach vimcards in the terminal at hand is Self-graded instead, card by card.

## Considered Options

- **A native window (Wails, Fyne, Gio)** — rejected: all need CGO on macOS and Linux, which ends the single cross-compiled binary and brings per-OS builds, an app bundle shipped as a cask, and signing and notarization. It hears no key the protocol does not.
- **The browser frontend** — rejected: on Linux and Windows the browser takes `Ctrl-W`, `Ctrl-T` and `Ctrl-N` before the page sees them, which loses every `<C-w>` card. Keyboard Lock recovers them only in Chromium, only in fullscreen.
- **Staying on Bubble Tea v1** — rejected: the merged and mangled keys above could never be Typed answers.

## Consequences

Keys the operating system or a window manager takes (`Cmd-…`, `Ctrl-Space` with several input sources) reach no application, so their cards are Self-graded in every terminal. In a terminal without the protocol (macOS Terminal.app) only the cards that need it fall back; the rest are typed. Because the protocol tells `<C-[>` from `<Esc>` and `<C-m>` from `<CR>`, vimcards must treat each pair as one key itself, for answers and for its own controls. While a Typed answer is pending every key is answer input, so one key, `<C-c>`, is reserved to pause and reach the usual controls; a combination containing it cannot be a Typed answer. The browser frontend keeps flipping and Self-grade.