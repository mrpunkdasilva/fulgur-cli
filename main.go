package main

import (
	"os"

	"github.com/mrpunkdasilva/fulgur/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
