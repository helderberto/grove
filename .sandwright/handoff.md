# Handoff: #18 custom themes

## Done
- config parses `[themes.<name>]` into `Config.Themes` (raw strings).
- ui: `CustomTheme` (base + overrides, hex/role validation, key-path errors), `WithCustom` (custom replaces clashing built-in), `Lookup`.
- cli: custom themes in picker, --theme and `grove themes` (sorted after built-ins); clash warns on stderr; invalid -> exit 2 with config path + key path.

## Next

- README example.

## Decisions
- config keeps raw map; roles/hex validated in ui, which owns Theme.
- Config no longer comparable (map); tests use reflect.DeepEqual.
- Custom names sorted alphabetically, appended after built-ins; a clashing one replaces the built-in in place.
- Invalid custom theme fails the whole config even if --theme picks another, like other config errors.
- Hex must be #RRGGBB (6 digits), matching built-ins.

## Tried and dropped
- none

## Open questions
- none yet
