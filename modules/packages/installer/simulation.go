package main

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type tick struct{}

// The simulation advances on timers. It does not open the key path or invoke commands.
func advance() tea.Cmd {
	return tea.Tick(650*time.Millisecond, func(time.Time) tea.Msg { return tick{} })
}

func simulatedChecks() []string {
	return []string{
		"✓ Live ISO and disk checks simulated",
		"✓ SOPS decryption simulated",
		"Waiting for disk confirmation.",
	}
}

func simulatedInstall(h host) []string {
	return []string{
		"✓ Disko: " + h.action,
		"✓ Mount checks under /mnt simulated",
		"✓ Copying the age key (0600) simulated",
		"→ nixos-install --no-root-password",
		"✓ Simulation complete",
		"No disks or files were changed.",
	}
}
