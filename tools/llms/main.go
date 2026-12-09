package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/helderberto/grove/internal/llms"
)

func main() {
	if err := run("."); err != nil {
		fmt.Fprintln(os.Stderr, "llms:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	src, err := llms.Read(root)
	if err != nil {
		return err
	}
	out := map[string]string{"llms.txt": llms.Index(), "llms-full.txt": llms.Full(src)}
	for name, body := range out {
		if err := os.WriteFile(filepath.Join(root, "site", "public", name), []byte(body), 0o644); err != nil { //nolint:gosec // committed site files must stay world-readable
			return err
		}
	}
	return nil
}
