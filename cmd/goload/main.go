package main

import (
	"fmt"
	"os"

	"github.com/egordushenko/goload/internal/cli"
)

var version = "dev"

func main() {
	cmd := cli.NewRootCommand(version, os.Stdout, os.Stderr)
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
