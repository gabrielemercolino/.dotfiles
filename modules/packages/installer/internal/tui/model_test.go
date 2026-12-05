package tui

import (
	"strings"
	"testing"

	"dotfiles/installer/internal/installer"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func send(m *model, msg tea.Msg) tea.Cmd {
	next, cmd := m.Update(msg)
	*m = next.(model)
	return cmd
}

func press(m *model, key tea.KeyType) tea.Cmd {
	return send(m, tea.KeyMsg{Type: key})
}

func answer(m *model, value string) tea.Cmd {
	m.dialog.input.SetValue(value)
	return press(m, tea.KeyEnter)
}

func minimumSize(m *model) {
	send(m, tea.WindowSizeMsg{Width: minWidth, Height: minHeight})
}

func assertViewFits(t *testing.T, m model) string {
	t.Helper()
	view := m.View()
	if lipgloss.Width(view) > m.width || lipgloss.Height(view) > m.height {
		t.Fatalf("view is %d×%d, terminal is %d×%d:\n%s", lipgloss.Width(view), lipgloss.Height(view), m.width, m.height, view)
	}
	return view
}

func TestSimulation(t *testing.T) {
	for selected, profile := range simulatedProfiles() {
		t.Run(profile.Name, func(t *testing.T) {
			m := newModel(nil)
			minimumSize(&m)
			m.form.selected = selected
			press(&m, tea.KeyEnter) // focus the path field
			press(&m, tea.KeyEnter) // refuse empty input
			if m.phase != options {
				t.Fatal("accepted an empty key path")
			}
			m.form.keyPath.SetValue("/nonexistent/simulated-age-key.txt")
			press(&m, tea.KeyEnter)
			send(&m, tick{})

			answer(&m, profile.Confirmation()) // final phrase cannot skip the review
			if m.phase != reviewing || m.dialog.review != "" || len(m.steps) != 0 {
				t.Fatal("simulation skipped review")
			}
			answer(&m, installer.ReviewConfirmation)
			send(&m, tick{})
			if m.phase != confirming || len(m.steps) != 0 || m.dialog.input.Value() != "" {
				t.Fatal("review started the simulation or pre-filled final confirmation")
			}
			for _, wrong := range []string{"", installer.ReviewConfirmation, profile.Confirmation() + " "} {
				answer(&m, wrong)
				if m.phase != confirming || len(m.steps) != 0 {
					t.Fatalf("simulation accepted the wrong final confirmation %q", wrong)
				}
			}
			answer(&m, profile.Confirmation())
			for range m.steps {
				send(&m, tick{})
			}
			if m.phase != finished || !strings.Contains(strings.Join(m.log, "\n"), "nixos-install --no-root-password") {
				t.Fatal("simulation did not complete the expected steps")
			}
			assertViewFits(t, m)
		})
	}
}

func TestLiveDiskConfirmation(t *testing.T) {
	for _, mode := range []installer.Mode{installer.Partitions, installer.WholeDisk} {
		profile := installer.Profile{Name: "test-catalog-host", Mode: mode}
		targets := []string{"/dev/example0"}
		name := "whole-disk"
		if mode == installer.Partitions {
			targets = []string{"/dev/example0p1", "/dev/example0p2"}
			name = "partitions"
		}
		t.Run(name, func(t *testing.T) {
			m := newModel(&installer.Catalog{Profiles: []installer.Profile{profile}})
			minimumSize(&m)
			if !strings.Contains(m.View(), profile.Name) {
				t.Fatal("live options did not use the catalog profile")
			}
			plan := &installer.Plan{Confirmation: profile.Confirmation()}
			for _, target := range targets {
				plan.Summary = append(plan.Summary, target+" · 64 GiB Example NVMe device")
			}
			m.phase = checking
			send(&m, prepared{plan: plan})
			assertPlan := func(phaseLabel string) {
				t.Helper()
				view := assertViewFits(t, m)
				if !strings.Contains(view, phaseLabel) {
					t.Fatalf("missing %s:\n%s", phaseLabel, view)
				}
				for _, target := range targets {
					if !strings.Contains(view, target) {
						t.Fatalf("missing target %s:\n%s", target, view)
					}
				}
			}
			assertPlan("Confirm 1/2")
			for _, wrong := range []string{"", "Y", plan.Confirmation} {
				answer(&m, wrong)
				if m.phase != reviewing || m.events != nil || m.dialog.review != "" {
					t.Fatalf("live flow accepted the wrong review %q", wrong)
				}
			}
			answer(&m, installer.ReviewConfirmation)
			if m.phase != confirming || m.events != nil {
				t.Fatal("review did not reach phase 2 without mounting")
			}
			assertPlan("Confirm 2/2")
			answer(&m, "ERASE different-host")
			if m.phase != confirming || m.events != nil {
				t.Fatal("live flow accepted a different host's confirmation")
			}
			send(&m, tea.WindowSizeMsg{Width: minWidth - 1, Height: minHeight})
			answer(&m, plan.Confirmation)
			if m.phase != confirming || m.events != nil {
				t.Fatal("live flow mounted while the plan was not visible")
			}
			minimumSize(&m)
			if cmd := answer(&m, plan.Confirmation); cmd == nil || m.phase != installing || m.events == nil {
				t.Fatal("live flow did not schedule mounting after both confirmations")
			}
			// Do not run cmd: this test must never invoke live installation commands.
		})
	}
}

func TestEscCancelsDiskConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		review bool
	}{
		{name: "first confirmation"},
		{name: "second confirmation", review: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModel(nil)
			minimumSize(&m)
			m.phase = checking
			send(&m, tick{})
			if tc.review {
				answer(&m, installer.ReviewConfirmation)
			}
			press(&m, tea.KeyEsc)
			if m.phase != options || m.dialog.plan != nil || m.dialog.review != "" || len(m.steps) != 0 {
				t.Fatal("Esc did not clear the pending plan without installing")
			}
			m.phase = checking
			send(&m, tick{})
			answer(&m, m.dialog.plan.Confirmation)
			if m.phase != reviewing {
				t.Fatal("retry skipped review after cancellation")
			}
		})
	}
}

func TestAgeKeyReplacement(t *testing.T) {
	for _, confirm := range []bool{false, true} {
		m := newModel(&installer.Catalog{Profiles: simulatedProfiles()})
		minimumSize(&m)
		m.phase = installing
		send(&m, mounted{replaceKey: true})
		if m.phase != replacingKey {
			t.Fatal("different key did not prompt for replacement")
		}
		answer(&m, "ERASE sample-disk")
		if m.phase != replacingKey || m.events != nil {
			t.Fatal("disk confirmation was accepted as key replacement consent")
		}
		if confirm {
			if cmd := answer(&m, "y"); cmd == nil || m.phase != installing || m.events == nil {
				t.Fatal("valid consent did not schedule key replacement")
			}
		} else {
			press(&m, tea.KeyEsc)
			if m.phase != finished || m.events != nil || !strings.Contains(strings.Join(m.log, "\n"), "No key was replaced") {
				t.Fatal("Esc did not cancel age key replacement")
			}
		}
	}
}
