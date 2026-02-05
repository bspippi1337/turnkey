package main

import (
	"os"

	"github.com/bspippi1337/stressless/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:]))
}
