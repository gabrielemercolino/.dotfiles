package tui

import (
	"strings"

	"dotfiles/installer/internal/installer"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type hostForm struct {
	profiles   []installer.Profile
	selected   int
	keyPath    textinput.Model
	editingKey bool
}

func newHostForm(profiles []installer.Profile) hostForm {
	path := textinput.New()
	path.Placeholder = "/media/ventoy/keys.txt"
	return hostForm{profiles: profiles, keyPath: path}
}

func (f hostForm) profile() installer.Profile { return f.profiles[f.selected] }

func (f *hostForm) focusKey(editing bool) tea.Cmd {
	f.editingKey = editing
	if editing {
		return f.keyPath.Focus()
	}
	f.keyPath.Blur()
	return nil
}

func (f *hostForm) update(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyTab, tea.KeyShiftTab:
			return f.focusKey(!f.editingKey)
		case tea.KeyUp:
			if !f.editingKey {
				f.selected = max(0, f.selected-1)
			}
		case tea.KeyDown:
			if !f.editingKey {
				f.selected = min(len(f.profiles)-1, f.selected+1)
			}
		}
	}
	if !f.editingKey {
		return nil
	}
	var cmd tea.Cmd
	f.keyPath, cmd = f.keyPath.Update(msg)
	return cmd
}

func (m model) updateOptions(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			return m.submitOptions()
		}
	}
	cmd := m.form.update(msg)
	return m, cmd
}

func (m model) submitOptions() (tea.Model, tea.Cmd) {
	if !m.form.editingKey {
		cmd := m.form.focusKey(true)
		return m, cmd
	}
	if strings.TrimSpace(m.form.keyPath.Value()) == "" {
		m.log = []string{"! Enter the path to your age key."}
		return m, nil
	}
	m.form.keyPath.Blur()
	m.phase = checking
	if m.catalog != nil {
		return m.prepareLive()
	}
	m.log = []string{"→ Simulating preflight checks…"}
	return m, advance()
}
