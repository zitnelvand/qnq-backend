package main

import (
	"fmt"
	"os"

	"github.com/zitnelvand/qnq-backend/internal/presentation/cli"
)

func main() {
	root := cli.BuildRootCommand()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "qnq-server:", err)
		os.Exit(1)
	}
}
