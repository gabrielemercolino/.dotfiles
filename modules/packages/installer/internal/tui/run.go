package tui

import (
	"context"

	"dotfiles/installer/internal/installer"

	tea "github.com/charmbracelet/bubbletea"
)

// Run reports whether the installation failed. A nil catalog runs the simulation.
func Run(ctx context.Context, catalog *installer.Catalog) (failed bool, err error) {
	m := newModel(catalog)
	m.ctx = ctx
	result, err := tea.NewProgram(m, tea.WithAltScreen()).Run()
	if err != nil {
		return false, err
	}
	return result.(model).failed, nil
}
