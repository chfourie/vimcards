# 04 — `-reference` CLI flag

Status: ready-for-agent

## Parent

`.scratch/reference-section/PRD.md`

## What to build

A `-reference` flag that opens the Reference directly, bypassing the setup menu — making a lookup a single shell command. It mirrors how `-endless` bypasses the menu for drills.

The flag combines with the repeatable `-cat` flag for scoping, so `vimcards -reference -cat "motions"` opens the Reference scoped to motions. Combining `-reference` with drill-only flags (`-first`, `-endless`) is a contradiction and fails fast with a clear error rather than silently ignoring a flag.

## Acceptance criteria

- [ ] `vimcards -reference` opens the Reference directly over the whole deck, skipping the setup menu.
- [ ] `-reference` combines with one or more `-cat` flags to scope the Reference; an unknown category fails with the same clear error drills give.
- [ ] `-reference` together with `-first` or `-endless` exits with a clear error naming the conflicting flags.
- [ ] The flag's help text describes the behaviour.

## Blocked by

- `.scratch/reference-section/issues/02-reference-activity-flat-layout-tui.md`
