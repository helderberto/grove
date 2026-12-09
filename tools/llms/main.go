package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/llms"
)

func main() {
	src, err := llms.Read(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "llms:", err)
		os.Exit(1)
	}
	out := map[string]string{"llms.txt": llms.Index(), "llms-full.txt": llms.Full(src)}
	for name, body := range out {
		if err := os.WriteFile(filepath.Join("site", "public", name), []byte(body), 0o644); err != nil { //nolint:gosec // committed site files must stay world-readable
			fmt.Fprintln(os.Stderr, "llms:", err)
			os.Exit(1)
		}
	}
}
