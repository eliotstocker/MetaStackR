package main

import (
	"fmt"
	"os"

	"metastackr/internal/cli"
)

func runMain() error {
	rootCmd := cli.NewRootCmd()
	return rootCmd.Execute()
}

func main() {
	if err := runMain(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
