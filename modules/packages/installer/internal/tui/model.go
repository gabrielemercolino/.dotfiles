package tui

import (
	"context"

	"dotfiles/installer/internal/installer"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type phase int

const (
	options phase = iota
	checking
	reviewing
	confirming
	installing
	replacingKey
	finished
)

type model struct {
	width, height int
	phase         phase
	form          hostForm
	dialog        confirmationDialog
	log           []string
	steps         []string
	next          int
	failed        bool

	catalog *installer.Catalog
	ctx     context.Context
	events  <-chan tea.Msg
}

func newModel(catalog *installer.Catalog) model {
	var profiles []installer.Profile
	if catalog == nil {
		profiles = simulatedProfiles()
	} else {
		profiles = catalog.Profiles
	}
	return model{
		catalog: catalog,
		form:    newHostForm(profiles),
		dialog:  confirmationDialog{input: textinput.New()},
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.form.keyPath.Width = m.leftWidth() - 6
		m.dialog.input.Width = m.form.keyPath.Width
		return m, nil
	case tick:
		if m.catalog == nil {
			return m.updateProgress()
		}
	case liveLog, prepared, mounted, installed:
		return m.updateLive(msg)
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			if m.catalog != nil && m.phase == installing {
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
	case reviewing, confirming, replacingKey:
		return m.updateConfirmation(msg)
	default:
		return m, nil
	}
}
