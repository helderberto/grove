// Package themes holds grove's built-in color themes, one TOML file each.
package themes

import "embed"

//go:embed *.toml
var Files embed.FS
