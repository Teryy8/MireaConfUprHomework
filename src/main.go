package main

import (
	"os"

	"mirea/config-homework/src/cli"
)

// main передаёт аргументы и стандартные потоки консольной команде.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
