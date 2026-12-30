package main

import (
	"os"

	"github.com/mrpunkdasilva/opala-consultoria/fulgur/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
