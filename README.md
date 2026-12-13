# vimcards

A flashcard tool for learning Vim and Neovim keys. A card has two sides: one
carries a mode and a description of an action, the other the key combination
that does it. vimcards has a terminal TUI and a browser frontend that share
one core.

The cards come in Packs, which are yours to edit. vimcards ships `vim` (core
Vim plus Neovim's defaults) and `lazyvim` (LazyVim's default keymaps), and you
can add Packs of your own. Together the enabled Packs make up your Deck.

## Install

Releases are published on the
[GitHub releases page](https://github.com/chfourie/vimcards/releases): one
self-contained binary for Linux, macOS and Windows, plus `deb`, `rpm` and
`apk` packages.

```sh
# Homebrew
brew install chfourie/vimcards/vimcards

# Scoop
scoop bucket add vimcards https://github.com/chfourie/scoop-vimcards
scoop install vimcards

# From source
go install github.com/chfourie/vimcards@latest
```

## Run

```sh
vimcards
```

With no flags vimcards opens its setup menu, filled in the way you last left
it. There you choose an Activity:

- **Deck Run**: every card once, shuffled. A missed card comes back at the
  end until you have got each card once.
- **Endless Mode**: a random card each time, with repeats, until you stop.
- **Daily Review**: learning across days. It shows the cards that are due
  today and brings in new ones when you ask for them, and it is the only
  Activity that remembers your progress.
- **Reference**: a read-only cheat sheet of the Deck, grouped by category.

`?` shows the keys of the screen you are on, except while you are typing an
answer (see the pause key below). `p` on the menu manages Packs.

A flag skips the menu:

| Flag | What it does |
|---|---|
| `-daily` | Open the Daily Review |
| `-endless` | Run Endless Mode instead of a Deck Run |
| `-reference` | Open the Reference; combine with `-cat` to scope it |
| `-first description\|keys\|random` | Which side of each card a drill shows first |
| `-cat <category>` | Restrict a drill to a category; repeat it to add more |
| `-version` | Print the version and exit |

`vimcards web` serves the browser frontend on localhost and opens it in your
browser; `-port` picks the port.

Packs, settings and progress live in `$XDG_CONFIG_HOME/vimcards`, or
`~/.config/vimcards` when that is not set.

## Typed answers

When a card shows its description side first, you answer it by typing its
key combination, and vimcards grades what you typed.

- The combination the card teaches, or any Alternate listed on the card, is
  *got it*. The first wrong key is *missed it*, with no second try on that
  showing.
- After every answer the keys side is shown, with what you typed. `space` or
  `enter` moves to the next card.
- If you do not know a card, press `<Esc>`: you see the answer and take the
  miss. On a card whose answer is `<Esc>`, it is simply correct.
- `<C-[>` counts as `<Esc>` and `<C-m>` as `<CR>`. `<leader>` is Space.
  `<C-i>` and `<Tab>` are different keys, and so are `<C-h>` and `<BS>`,
  unless the card lists the other as an Alternate.
- A one-key placeholder such as `{char}` or `{reg}` takes any key that fits,
  and `{count}` takes any digits. Where a combination has an open-ended part,
  such as the `{motion}` of `d{motion}`, typing the keys before it is enough.
  An ex-command is complete at its last character, without Enter.

A typed answer counts exactly as the matching self-grade would: a missed card
comes back at the end, and the Daily Review schedules the card by it.

A card that shows its keys side first is flipped and graded by you, as
before. So is every card in `vimcards web`.

### The Answer setting

The menu's **Answer** row chooses how a description-first card is answered:

- `type` (the default): a Typed answer.
- `flip`: flip the card and grade it yourself.

Your choice is remembered, and a drill opened by a flag such as `-daily` uses
it too.

### The pause key

While you are typing an answer every key is part of the answer, so one key is
reserved: `<C-c>` pauses. Pausing never grades the card. From the pause
screen:

| Key | What it does |
|---|---|
| `enter` | Resume the card, with the keys typed so far kept |
| `f` | Flip this card and grade it yourself (Endless Mode has no grading) |
| `?` | Help |
| `esc` | Leave the drill |
| `q` | Quit vimcards |

Everywhere else `<C-c>` quits, as it always has.

### Terminal support

To hear every key exactly, vimcards uses the kitty keyboard protocol, which
it asks the terminal for at startup. Ghostty, iTerm2 and kitty have it.
WezTerm has it only once `enable_kitty_keyboard = true` is set in its
configuration; it is off there by default. macOS Terminal.app does not have
it. A terminal that does not answer is taken not to have it.

Without the protocol a terminal cannot report some keys as the key you
pressed, so a card whose combination needs one of those keys falls back to
flipping. Every other card is still typed. The keys that need the protocol
are:

- `<C-i>`, which otherwise arrives as `<Tab>`
- `<C-/>`, which otherwise arrives as `<C-_>`, and Ctrl held with a digit or
  with most other punctuation. `<C-[>`, `<C-\>`, `<C-]>`, `<C-^>`, `<C-_>`
  and `<C-Space>` arrive without it.
- Ctrl and Shift held with a letter
- any key held with Alt, such as `<A-j>`
- a special key held with a modifier, such as `<S-CR>`, apart from `<S-Tab>`

In the shipped Packs that comes to five cards. When Answer is `type` and the
terminal lacks the protocol, the Answer row says how many cards of the
selected Activity will flip when they show their description side. It says
nothing when First side is `keys`, where no card is typed anyway. An Alternate
that needs the protocol is not accepted there; the card is still typed by its
other combinations.

Some cards are flipped in every terminal: one whose combination contains
`<C-c>`, which is the pause key, or a Command-key chord, which the operating
system keeps. An Alternate with such a key is never accepted.

Two things vimcards does not detect:

- A key your operating system or window manager takes before the terminal
  sees it. Pause with `<C-c>` and press `f` to flip that card.
- tmux. There is no setup or detection for it: a tmux that does not pass the
  protocol through is treated as a terminal without it.

## Design notes

The glossary is in [CONTEXT.md](CONTEXT.md) and the decisions behind the
design are in [docs/adr](docs/adr).
