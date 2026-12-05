package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestSimulation(t *testing.T) {
	for selected, h := range hosts {
		t.Run(h.name, func(t *testing.T) {
			m := newModel()
			m.selected = selected
			send := func(msg tea.Msg) {
				t.Helper()
				next, _ := m.Update(msg)
				m = next.(model)
			}
			enter := tea.KeyMsg{Type: tea.KeyEnter}
			send(enter) // focus the path field
			send(enter) // refuse empty input
			if m.phase != options {
				t.Fatal("accepted an empty key path")
			}
			m.keyPath.SetValue("/nonexistent/simulated-age-key.txt")
			send(enter)
			send(tick{})
			if m.phase != confirming {
				t.Fatal("simulation did not reach disk confirmation")
			}
			send(enter)
			if m.phase != confirming {
				t.Fatal("proceeded without disk confirmation")
			}
			m.confirmation.SetValue(h.confirm)
			send(enter)
			for range m.steps {
				send(tick{})
			}
			if m.phase != finished || !strings.Contains(strings.Join(m.log, "\n"), "nixos-install --no-root-password") {
				t.Fatal("simulation did not complete the expected steps")
			}
			send(tea.WindowSizeMsg{Width: 66, Height: 20})
			view := m.View()
			if lipgloss.Width(view) > m.width || lipgloss.Height(view) > m.height {
				t.Fatalf("view is %d×%d, terminal is %d×%d:\n%s", lipgloss.Width(view), lipgloss.Height(view), m.width, m.height, view)
			}
		})
	}
}
