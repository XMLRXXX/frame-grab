package main

import (
	"os"

	"tinytools/frame-grab/internal/app"
)

var version = "dev"

func main() {
	app.Run(version, os.Args[1:])
}
