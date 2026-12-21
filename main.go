package main

import (
	"os"

	"github.com/the0807/ff/internal/cli"
)

// version is set at build time by scripts/build-release.sh.
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], version, os.Stdout, os.Stderr))
}
