# Handoff: #18 custom themes

## Done
- config parses `[themes.<name>]` into `Config.Themes` (raw strings).
- ui: `CustomTheme` (base + overrides, hex/role validation, key-path errors), `WithCustom` (custom replaces clashing built-in), `Lookup`.
- cli: custom themes in picker, --theme and `grove themes` (sorted after built-ins); clash warns on stderr; invalid -> exit 2 with config path + key path.
- README: custom theme example and role list.

## Next
- Nothing; sandwright runs make lint / make test.

## Decisions
- config keeps raw map; roles/hex validated in ui, which owns Theme.
- Config no longer comparable (map); tests use reflect.DeepEqual.
- Custom names sorted alphabetically, appended after built-ins; a clashing one replaces the built-in in place.
- Invalid custom theme fails the whole config even if --theme picks another, like other config errors.
- Hex must be #RRGGBB (6 digits), matching built-ins.

## Tried and dropped
- none

## Open questions
- No contrast check on custom themes; README says contrast is up to the user.
- `base` must be a built-in, not another custom theme (issue says "a built-in name").
- `grove config init` template unchanged; custom themes documented only in README.
