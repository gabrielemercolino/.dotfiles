package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	test := flag.Bool("test", false, "simulate the installation without running commands")
	flakeDir := flag.String("flake-dir", ".", "path to the dotfiles checkout")
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := newModel()
	m.test, m.ctx, m.flakeDir = *test, ctx, *flakeDir
	result, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		cancel()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if result.(model).failed {
		cancel()
		os.Exit(1)
	}
}
