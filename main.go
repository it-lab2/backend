package main

import (
	"os"

	"github.com/it-lab2/backend/internal/cli"
)

func main() {
	if !cli.Run(os.Args) {
		os.Exit(1)
	}
}
