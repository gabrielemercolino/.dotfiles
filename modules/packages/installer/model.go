package main

import (
	"context"
	"strings"

	"dotfiles/installer/internal/installer"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type phase int

const (
	options phase = iota
	checking
	confirming
	installing
	replacingKey
	finished
)

type model struct {
	width, height int
	selected      int
	editingPath   bool
	keyPath       textinput.Model
	confirmation  textinput.Model
	phase         phase
	steps         []string
	next          int
	log           []string

	test     bool
	ctx      context.Context
	flakeDir string
	plan     *installer.Plan
	events   <-chan tea.Msg
	failed   bool
}

func newModel() model {
	path := textinput.New()
	path.Placeholder = "/media/ventoy/keys.txt"
	return model{test: true, keyPath: path, confirmation: textinput.New()}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.keyPath.Width = m.leftWidth() - 6
		m.confirmation.Width = m.keyPath.Width
		return m, nil
	case tick:
		return m.updateProgress()
	case liveLog, prepared, mounted, installed:
		return m.updateLive(msg)
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			if !m.test && m.phase == installing {
				return m, nil
			}
			return m, tea.Quit
		}
		if m.phase == finished && (msg.Type == tea.KeyEnter || msg.Type == tea.KeyEsc) {
			return m, tea.Quit
		}
	}

	switch m.phase {
	case options:
		return m.updateOptions(msg)
	case confirming, replacingKey:
		return m.updateConfirmation(msg)
	default:
		return m, nil
	}
}

func (m model) updateOptions(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyTab, tea.KeyShiftTab:
			return m.focusPath(!m.editingPath)
		case tea.KeyEnter:
			return m.submitOptions()
		case tea.KeyUp:
			if !m.editingPath {
				m.selected = max(0, m.selected-1)
			}
		case tea.KeyDown:
			if !m.editingPath {
				m.selected = min(len(hosts)-1, m.selected+1)
			}
		}
	}
	if !m.editingPath {
		return m, nil
	}
	var cmd tea.Cmd
	m.keyPath, cmd = m.keyPath.Update(msg)
	return m, cmd
}

func (m model) submitOptions() (tea.Model, tea.Cmd) {
	if !m.editingPath {
		return m.focusPath(true)
	}
	if strings.TrimSpace(m.keyPath.Value()) == "" {
		m.log = []string{"! Enter the path to your age key."}
		return m, nil
	}
	m.keyPath.Blur()
	m.phase = checking
	if !m.test {
		return m.prepareLive()
	}
	m.log = []string{"→ Simulating preflight checks…"}
	return m, advance()
}

func (m model) focusPath(editing bool) (tea.Model, tea.Cmd) {
	m.editingPath = editing
	if editing {
		cmd := m.keyPath.Focus()
		return m, cmd
	}
	m.keyPath.Blur()
	return m, nil
}

func (m model) updateConfirmation(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyEsc:
			m.confirmation.Blur()
			if m.phase == replacingKey {
				m.phase = finished
				m.addLog("Installation canceled. No key was replaced; filesystems remain mounted.")
				return m, nil
			}
			m.plan = nil
			m.phase = options
			m.log = []string{"Operation canceled."}
			return m.focusPath(false)
		case tea.KeyEnter:
			return m.submitConfirmation()
		}
	}
	var cmd tea.Cmd
	m.confirmation, cmd = m.confirmation.Update(msg)
	return m, cmd
}

func (m model) submitConfirmation() (tea.Model, tea.Cmd) {
	confirmation := m.confirmation.Value()
	if confirmation != m.expectedConfirmation() {
		m.log[len(m.log)-1] = "! Incorrect confirmation. Try again."
		return m, nil
	}
	m.confirmation.Blur()
	m.log[len(m.log)-1] = "✓ Confirmation accepted"
	replace := m.phase == replacingKey
	m.phase = installing
	if !m.test {
		if replace {
			return m.installLive(true)
		}
		return m.mountLive(confirmation)
	}
	m.steps = simulatedInstall(hosts[m.selected])
	m.next = 0
	return m, advance()
}

func (m model) expectedConfirmation() string {
	if m.phase == replacingKey {
		return "y"
	}
	if m.plan != nil {
		return m.plan.Confirmation
	}
	return hosts[m.selected].confirm
}

func (m model) promptConfirmation(next phase) (tea.Model, tea.Cmd) {
	m.phase = next
	m.confirmation.SetValue("")
	m.confirmation.Placeholder = m.expectedConfirmation()
	cmd := m.confirmation.Focus()
	return m, cmd
}

func (m model) updateProgress() (tea.Model, tea.Cmd) {
	switch m.phase {
	case checking:
		m.log = append(m.log, simulatedChecks()...)
		return m.promptConfirmation(confirming)
	case installing:
		m.log = append(m.log, m.steps[m.next])
		m.next++
		if m.next < len(m.steps) {
			return m, advance()
		}
		m.phase = finished
	}
	return m, nil
}
