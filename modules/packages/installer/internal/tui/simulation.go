package tui

import (
	"time"

	"dotfiles/installer/internal/installer"

	tea "github.com/charmbracelet/bubbletea"
)

type tick struct{}

// The simulation advances on timers. It does not open the key path or invoke commands.
func advance() tea.Cmd {
	return tea.Tick(650*time.Millisecond, func(time.Time) tea.Msg { return tick{} })
}

func simulatedProfiles() []installer.Profile {
	return []installer.Profile{
		{Name: "sample-partitions", Mode: installer.Partitions},
		{Name: "sample-disk", Mode: installer.WholeDisk},
	}
}

func simulatedPlan(p installer.Profile) *installer.Plan {
	summary := []string{"/dev/sample0 · 64 GiB (simulated disk)"}
	if p.Mode == installer.Partitions {
		summary = []string{
			"/dev/sample0p1 · 1 GiB (simulated boot partition)",
			"/dev/sample0p2 · 63 GiB (simulated root partition)",
		}
	}
	return &installer.Plan{Confirmation: p.Confirmation(), Summary: summary}
}

func simulatedChecks() []string {
	return []string{
		"✓ Live ISO and disk checks simulated",
		"✓ SOPS decryption simulated",
	}
}

func simulatedInstall(p installer.Profile) []string {
	return []string{
		"✓ " + p.Action() + " (simulated)",
		"✓ Mount checks under /mnt simulated",
		"✓ Copying the age key (0600) simulated",
		"→ nixos-install --no-root-password",
		"✓ Simulation complete",
		"No disks or files were changed.",
	}
}

func (m model) updateProgress() (tea.Model, tea.Cmd) {
	switch m.phase {
	case checking:
		m.log = append(m.log, simulatedChecks()...)
		return m.reviewPlan(simulatedPlan(m.form.profile()))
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
