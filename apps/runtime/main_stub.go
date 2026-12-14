//go:build !windows

package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "aaf-runtime native desktop window currently targets Windows; macOS/Linux backends are planned for Phase 5.")
	os.Exit(1)
}
