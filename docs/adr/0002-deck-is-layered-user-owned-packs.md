# The Deck is a layered union of user-owned Pack files

vimcards used to seed one `deck.yaml` from the embedded starter deck and never touch it again, which meant cards shipped later (the `lazyvim` Pack) could not reach an existing user without merging into a file they own. The Deck is now assembled from one user-owned YAML file per Pack: a shipped Pack is copied into the config directory when first enabled, and the Deck is every enabled Pack's cards after layering (`vim` at the base, then other shipped Packs, then the user's own). A higher layer replaces a lower card with the same mode and keys, or hides it outright; a clash within one layer is a load error.

Layering exists because distributions remap stock keys. On LazyVim, `s`, `S`, `H`, `L`, `gd` and normal-mode `<C-l>` do something different from stock Neovim, and `grn`/`gra`/`grr`/`gri` are shadowed by a `nowait` mapping on `gr`; a flat union would teach both meanings of one key.

## Considered Options

- **One `deck.yaml`, with a command that appends a Pack into it** — rejected: a one-way merge into a user-edited file, with no clean way to take a Pack out again or to tell shipped cards from the user's.
- **Shipped Packs stay read-only in the binary; the user's file holds only additions and overrides** — rejected: breaks the standing promise that every card is editable in the user's own editor, and makes fixing a shipped card an override rather than an edit.

## Consequences

Seeded Pack files are never updated automatically, so improvements to a shipped Pack reach an existing user only through an explicit reset (which backs up their copy). Pack management lives in the TUI's Packs screen rather than in CLI subcommands.
