// Command soundline checks a repository's CLAIMS file and writes the page that says what a green
// build means. See docs/format.md.
package main

import (
	"os"

	"github.com/ravistakumar/soundline/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
