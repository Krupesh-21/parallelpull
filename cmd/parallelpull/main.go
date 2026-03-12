package main

import (
	"fmt"
	"os"

	flags "parallelpull/internal/cli"
)

func main() {
	if err := flags.RootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
