# 07 — Setup menu with last-used defaults

Status: ready-for-agent

## Parent

`.scratch/vimcards-v1/PRD.md`

## What to build

The menu-first launch experience. Running `vimcards` with no flags opens a setup screen: drill style (Deck Run / Endless), first side (description / keys / random), and a category multi-select listing every category present in the deck with its card count. Selections are pre-filled from the last-used settings, persisted in a small config file alongside the deck, so the habitual path is `vimcards` + enter. Any drill-configuring flag bypasses the menu entirely. Add the `?` help overlay listing all controls, available in the menu and in drills.

## Acceptance criteria

- [ ] `vimcards` with no flags opens the setup menu; enter on the pre-filled defaults starts the drill immediately
- [ ] Category picker derives its list (with counts) from the deck; multi-select works; default is all
- [ ] Last-used style, first side, and scope persist across launches; a scope naming categories that no longer exist degrades gracefully to all
- [ ] Flags skip the menu and take precedence
- [ ] `?` shows a help overlay of controls; keyboard-only navigation throughout

## Blocked by

- `02-self-grade-and-requeue.md`
- `03-first-side-setting.md`
- `04-endless-mode.md`
- `05-category-scope.md`
