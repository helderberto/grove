package cli

import (
	"fmt"
	"io"

	"github.com/helderberto/grove/internal/ui"
)

func writeThemes(w io.Writer) {
	for _, t := range ui.Themes() {
		fmt.Fprintf(w, "%-22s %s\n", t.Name, ui.Swatch(t))
	}
}
