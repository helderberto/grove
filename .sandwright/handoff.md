# Handoff: #18 custom themes

## Done
- config parses `[themes.<name>]` into `Config.Themes` (raw strings).

## Next
- ui: build custom theme from base + role overrides, validate hex/role.
- cli: wire into picker and `grove themes`, clash warning.
- README example.

## Decisions
- config keeps raw map; roles/hex validated in ui, which owns Theme.
- Config no longer comparable (map); tests use reflect.DeepEqual.

## Tried and dropped
- none

## Open questions
- none yet
