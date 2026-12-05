package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"dotfiles/installer/internal/installer"
	"dotfiles/installer/internal/tui"
)

func main() { os.Exit(run()) }

func run() int {
	test := flag.Bool("test", false, "simulate the installation without running commands")
	flakeDir := flag.String("flake-dir", ".", "path to the dotfiles checkout")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		return 2
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var catalog *installer.Catalog
	if !*test {
		var err error
		catalog, err = installer.LoadCatalog(ctx, *flakeDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	failed, err := tui.Run(ctx, catalog)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if failed {
		return 1
	}
	return 0
}
