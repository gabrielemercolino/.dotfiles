package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const minWidth, minHeight = 66, 20

var (
	accentStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	warningStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("3"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	panelStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

func (m model) View() string {
	if !m.canShowPlan() {
		return "Resize the terminal to at least 66 × 20. Ctrl+C to quit."
	}
	mode := "LIVE"
	if m.catalog == nil {
		mode = "SIMULATION"
	}
	title := accentStyle.Render("NixOS Installer") + " · " + warningStyle.Render(mode)
	panels := lipgloss.JoinHorizontal(lipgloss.Top, m.renderOptions(), m.renderProgress())
	return title + "\n" + panels + "\n" + m.renderFooter()
}

func (m model) renderOptions() string {
	var lines []string
	switch m.phase {
	case reviewing:
		lines = []string{accentStyle.Render("Confirm 1/2"), "", "Host: " + m.form.profile().Name, "", "Review the disk plan.", warningStyle.Render("Type " + m.expectedConfirmation() + " to acknowledge.")}
	case confirming:
		lines = []string{accentStyle.Render("Confirm 2/2"), "", "Host: " + m.form.profile().Name, "", "Type exactly to proceed:", warningStyle.Render(m.expectedConfirmation())}
	case replacingKey:
		lines = []string{accentStyle.Render("Replace age key"), "", warningStyle.Render("Type " + m.expectedConfirmation() + " to replace the key.")}
	default:
		lines = []string{accentStyle.Render("Options"), "", "Host"}
		count := min(len(m.form.profiles), m.panelHeight()-6)
		start := min(max(0, m.form.selected-count+1), len(m.form.profiles)-count)
		for i := start; i < start+count; i++ {
			name := ansi.Truncate(m.form.profiles[i].Name, m.leftWidth()-panelStyle.GetHorizontalFrameSize()-2, "…")
			line := "  " + name
			if i == m.form.selected {
				line = accentStyle.Render("› " + name)
			}
			lines = append(lines, line)
		}
		lines = append(lines, "", "age key path", m.form.keyPath.View())
	}
	if m.reviewingDisk() || m.phase == replacingKey {
		lines = append(lines, "", m.dialog.input.View())
		if m.dialog.incorrect {
			lines = append(lines, warningStyle.Render("Incorrect confirmation."))
		}
	}
	return m.renderPanel(m.leftWidth(), strings.Join(lines, "\n"))
}

func (m model) renderProgress() string {
	width := m.width - m.leftWidth()
	if m.reviewingDisk() {
		header, lines, visible := m.diskPlan()
		start := min(m.dialog.offset, max(0, len(lines)-visible))
		return m.renderPanel(width, header+"\n"+strings.Join(lines[start:min(start+visible, len(lines))], "\n"))
	}
	steps := make([]string, 0, len(m.log))
	for _, line := range m.log {
		steps = append(steps, renderLogLine(line))
	}
	if len(steps) == 0 {
		steps = []string{"Select a host and enter the key path."}
	}

	wrap := m.progressWrap()
	header := wrap.Render(accentStyle.Render("Progress") + "\n\n" + warningStyle.Render(m.form.profile().Action()) + "\n")
	logText := strings.Join(steps, "\n")
	logLines := strings.Split(wrap.Render(logText), "\n")
	visible := m.panelHeight() - lipgloss.Height(header)
	logLines = logLines[max(0, len(logLines)-visible):]
	return m.renderPanel(width, header+"\n"+strings.Join(logLines, "\n"))
}

func (m model) progressWrap() lipgloss.Style {
	return lipgloss.NewStyle().Width(m.width - m.leftWidth() - panelStyle.GetHorizontalFrameSize())
}

func (m model) diskPlan() (header string, lines []string, visible int) {
	wrap := m.progressWrap()
	header = wrap.Render(accentStyle.Render("Disk plan") + "\n\n" + warningStyle.Render(m.form.profile().Action()) + "\n\nCanonical targets:")
	if m.dialog.plan != nil {
		summary := strings.Join(m.dialog.plan.Summary, "\n")
		summary = ansi.Strip(summary)
		lines = strings.Split(wrap.Render(summary), "\n")
	}
	return header, lines, max(1, m.panelHeight()-lipgloss.Height(header))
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
		if m.catalog != nil {
			return "Installation running · Please wait"
		}
		return "Simulation running · Ctrl+C Quit"
	case reviewing, confirming:
		return "↑↓ Scroll plan · Enter Confirm · Esc Back"
	case replacingKey:
		return "Enter Confirm · Esc Stop"
	case finished:
		return "Enter or Esc to quit"
	default:
		return "↑↓ Host · Tab Switch field · Enter Next · Esc Quit"
	}
}

func (m model) canShowPlan() bool { return m.width >= minWidth && m.height >= minHeight }

func (m model) leftWidth() int { return min(47, max(32, m.width*2/5)) }

func (m model) panelHeight() int { return m.height - 4 }

func (m model) renderPanel(width int, body string) string {
	return panelStyle.Width(width - panelStyle.GetHorizontalBorderSize()).Height(m.panelHeight()).Render(body)
}
