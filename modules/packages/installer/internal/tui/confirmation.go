package tui

import (
	"dotfiles/installer/internal/installer"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type confirmationDialog struct {
	input     textinput.Model
	plan      *installer.Plan
	review    string
	offset    int
	incorrect bool
}

func (d *confirmationDialog) clear() {
	d.input.Blur()
	d.plan, d.offset, d.review = nil, 0, ""
}

func (d *confirmationDialog) prompt() tea.Cmd {
	d.incorrect = false
	d.input.SetValue("")
	return d.input.Focus()
}

func (d *confirmationDialog) accepts(expected string) bool {
	d.incorrect = expected == "" || d.input.Value() != expected
	return !d.incorrect
}

func (d *confirmationDialog) scroll(delta, count, visible int) {
	last := max(0, count-visible)
	d.offset = min(last, max(0, min(d.offset, last)+delta))
}

func (m model) reviewingDisk() bool { return m.phase == reviewing || m.phase == confirming }

func (m model) updateConfirmation(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyEsc:
			return m.cancelConfirmation()
		case tea.KeyEnter:
			if !m.reviewingDisk() || m.canShowPlan() {
				return m.submitConfirmation()
			}
			return m, nil
		case tea.KeyUp, tea.KeyDown:
			if m.reviewingDisk() && m.canShowPlan() {
				_, lines, visible := m.diskPlan()
				delta := 1
				if key.Type == tea.KeyUp {
					delta = -1
				}
				m.dialog.scroll(delta, len(lines), visible)
				return m, nil
			}
		}
	}
	var cmd tea.Cmd
	m.dialog.input, cmd = m.dialog.input.Update(msg)
	return m, cmd
}

func (m model) cancelConfirmation() (tea.Model, tea.Cmd) {
	m.dialog.clear()
	if m.phase == replacingKey {
		m.phase = finished
		m.addLog("Installation canceled. No key was replaced; filesystems remain mounted.")
		return m, nil
	}
	m.phase = options
	m.log = []string{"Operation canceled."}
	cmd := m.form.focusKey(false)
	return m, cmd
}

func (m model) submitConfirmation() (tea.Model, tea.Cmd) {
	if !m.dialog.accepts(m.expectedConfirmation()) {
		return m, nil
	}
	confirmation := m.dialog.input.Value()
	if m.phase == reviewing {
		m.dialog.review = confirmation
		return m.promptConfirmation(confirming)
	}
	if m.phase == confirming && m.dialog.review != installer.ReviewConfirmation {
		return m.promptConfirmation(reviewing)
	}
	m.dialog.input.Blur()
	replace := m.phase == replacingKey
	m.phase = installing
	if replace {
		return m.installLive(true)
	}
	m.addLog("✓ Disk plan confirmed")
	if m.catalog != nil {
		return m.mountLive(m.dialog.review, confirmation)
	}
	m.steps = simulatedInstall(m.form.profile())
	m.next = 0
	return m, advance()
}

func (m model) expectedConfirmation() string {
	switch m.phase {
	case reviewing:
		return installer.ReviewConfirmation
	case replacingKey:
		return "y"
	case confirming:
		if m.dialog.plan != nil {
			return m.dialog.plan.Confirmation
		}
	}
	return ""
}

func (m model) reviewPlan(plan *installer.Plan) (tea.Model, tea.Cmd) {
	m.dialog.clear()
	m.dialog.plan = plan
	return m.promptConfirmation(reviewing)
}

func (m model) promptConfirmation(next phase) (tea.Model, tea.Cmd) {
	m.phase = next
	cmd := m.dialog.prompt()
	return m, cmd
}
