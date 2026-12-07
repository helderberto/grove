# Handoff: #18 custom themes

## Done
- config parses `[themes.<name>]` into `Config.Themes` (raw strings).
- ui: `CustomTheme` (base + overrides, hex/role validation, key-path errors), `WithCustom` (custom replaces clashing built-in), `Lookup`.

## Next

- cli: wire into picker and `grove themes`, clash warning.
- README example.

## Decisions
- config keeps raw map; roles/hex validated in ui, which owns Theme.
- Config no longer comparable (map); tests use reflect.DeepEqual.

## Tried and dropped
- none

## Open questions
- none yet
