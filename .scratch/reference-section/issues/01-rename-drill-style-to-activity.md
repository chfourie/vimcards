# 01 — Prefactor: rename Drill style to Activity

Status: ready-for-agent

## Parent

`.scratch/reference-section/PRD.md`

## What to build

A pure prefactoring rename with no behaviour change: the umbrella concept "drill style" becomes **Activity** (per the glossary in `CONTEXT.md`), preparing for the Reference to join Deck Run and Endless Mode as a third value. The rename covers the core type and its values' surrounding vocabulary, the setup menu's field label, the persisted last-used setting, and any web-facing naming — everywhere the old term appears.

Previously persisted settings must keep working: a settings file written before the rename (carrying the old drill-style key/value) is read successfully and yields the same defaults it did before.

## Acceptance criteria

- [ ] The core type formerly called drill style is named Activity; Deck Run and Endless Mode remain its values and behave identically.
- [ ] The setup menu's first field is labelled "Activity" and works exactly as before.
- [ ] The persisted last-used setting uses the new name, and a settings file written under the old name is read backward-compatibly (same effective defaults, no error, no reset).
- [ ] Settings round-trip tests at the existing settings seam cover both the new name and the backward-compatible read of the old one.
- [ ] Core tests at the existing core seam are updated to the new vocabulary and pass.
- [ ] No user-visible behaviour changes: drills, CLI flags, and the web frontend work exactly as before.

## Blocked by

None - can start immediately.
