package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	accentStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	warningStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	panelStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

func (m model) View() string {
	if m.width < 66 || m.height < 20 {
		return "Resize the terminal to at least 66 × 20. Ctrl+C to quit."
	}
	mode := "LIVE"
	if m.test {
		mode = "SIMULATION"
	}
	title := accentStyle.Render("NixOS Installer") + " · " + warningStyle.Render(mode)
	panels := lipgloss.JoinHorizontal(lipgloss.Top, m.renderOptions(), m.renderProgress())
	return title + "\n" + panels + "\n" + m.renderFooter()
}

func (m model) renderOptions() string {
	h := hosts[m.selected]
	lines := []string{accentStyle.Render("Options"), "", "Host"}
	for i, candidate := range hosts {
		line := "  " + candidate.name
		if i == m.selected {
			line = accentStyle.Render("› " + candidate.name)
		}
		lines = append(lines, line)
	}
	lines = append(lines, "", "age key path", m.keyPath.View(), "", "Target device:", h.target)
	if m.phase == confirming || m.phase == replacingKey {
		prompt := accentStyle
		if h.destructive || m.phase == replacingKey {
			prompt = warningStyle
		}
		label := "Type: "
		if m.phase == replacingKey {
			label = "Replace the key? Type: "
		}
		lines = append(lines, "", prompt.Render(label+m.expectedConfirmation()), m.confirmation.View())
	}
	return m.renderPanel(m.leftWidth(), strings.Join(lines, "\n"))
}

func (m model) renderProgress() string {
	steps := make([]string, 0, len(m.log))
	for _, line := range m.log {
		steps = append(steps, renderLogLine(line))
	}
	if len(steps) == 0 {
		steps = []string{"Select a host and enter the key path."}
	}

	h := hosts[m.selected]
	action := h.action
	if h.destructive {
		action = warningStyle.Render(action)
	}
	width := m.width - m.leftWidth()
	wrap := lipgloss.NewStyle().Width(width - panelStyle.GetHorizontalFrameSize())
	header := wrap.Render(accentStyle.Render("Progress") + "\n\n" + action + "\n")
	logLines := strings.Split(wrap.Render(strings.Join(steps, "\n")), "\n")
	visible := m.panelHeight() - lipgloss.Height(header)
	logLines = logLines[max(0, len(logLines)-visible):]
	return m.renderPanel(width, header+"\n"+strings.Join(logLines, "\n"))
}

func renderLogLine(line string) string {
	switch {
	case strings.HasPrefix(line, "✓ "):
		return successStyle.Render(line)
	case strings.HasPrefix(line, "! "):
		return warningStyle.Render(line)
	case strings.HasPrefix(line, "→ "):
		return accentStyle.Render(line)
	default:
		return line
	}
}

func (m model) renderFooter() string {
	switch m.phase {
	case checking:
		return "Checking prerequisites · Ctrl+C Quit"
	case installing:
		if !m.test {
			return "Installation running · Please wait"
		}
		return "Simulation running · Ctrl+C Quit"
	case confirming, replacingKey:
		return "Enter Confirm · Esc Back"
	case finished:
		return "Enter or Esc to quit"
	default:
		return "↑↓ Host · Tab Switch field · Enter Next · Esc Quit"
	}
}

func (m model) leftWidth() int { return min(47, max(32, m.width*2/5)) }

func (m model) panelHeight() int { return m.height - 4 }

func (m model) renderPanel(width int, body string) string {
	return panelStyle.Width(width - panelStyle.GetHorizontalBorderSize()).Height(m.panelHeight()).Render(body)
}
