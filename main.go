package main

import (
	"os"

	"github.com/mrpunkdasilva/fulgur-cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
