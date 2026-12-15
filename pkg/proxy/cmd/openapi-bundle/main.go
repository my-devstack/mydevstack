package main

import (
	"fmt"
	"os"
	"path/filepath"
)

const apiDir = "pkg/proxy/api"

func main() {
	entry := filepath.Join(apiDir, "openapi.definitions.yaml")
	out := filepath.Join(apiDir, "openapi.yaml")

	fmt.Println("Loading entry:", entry)
	b, err := bundleBytes(apiDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\nDone! %s\n", out)
}
