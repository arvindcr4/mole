package main

import (
	"os"

	"github.com/arvind/mole/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
