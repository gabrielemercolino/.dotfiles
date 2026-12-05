package main

import (
	"context"
	"strings"

	"dotfiles/installer/internal/installer"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type liveLog string

type prepared struct {
	plan *installer.Plan
	err  error
}

type mounted struct {
	replaceKey bool
	err        error
}

type installed struct{ err error }

func (m model) prepareLive() (tea.Model, tea.Cmd) {
	m.log = []string{"→ Running preflight checks…"}
	repo, host, path := m.flakeDir, hosts[m.selected].name, m.keyPath.Value()
	return m.startJob(func(ctx context.Context, log func(string)) tea.Msg {
		plan, err := installer.Prepare(ctx, repo, host, path, log)
		return prepared{plan: plan, err: err}
	})
}

func (m model) mountLive(confirmation string) (tea.Model, tea.Cmd) {
	return m.startJob(func(ctx context.Context, log func(string)) tea.Msg {
		replace, err := m.plan.Mount(ctx, confirmation, log)
		return mounted{replaceKey: replace, err: err}
	})
}

func (m model) installLive(replaceKey bool) (tea.Model, tea.Cmd) {
	return m.startJob(func(ctx context.Context, log func(string)) tea.Msg {
		return installed{err: m.plan.Install(ctx, replaceKey, log)}
	})
}

func (m model) startJob(run func(context.Context, func(string)) tea.Msg) (tea.Model, tea.Cmd) {
	events := make(chan tea.Msg, 64)
	m.events = events
	ctx := m.ctx
	return m, func() tea.Msg {
		go func() {
			defer close(events)
			send := func(msg tea.Msg) {
				select {
				case events <- msg:
				case <-ctx.Done():
				}
			}
			send(run(ctx, func(line string) { send(liveLog(line)) }))
		}()
		return <-events
	}
}

func (m model) updateLive(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case liveLog:
		m.addLog(string(msg))
		events := m.events
		return m, func() tea.Msg { return <-events }
	case prepared:
		if msg.err != nil {
			m.addLog("! " + msg.err.Error())
			m.phase = options
			return m.focusPath(true)
		}
		m.plan = msg.plan
		for _, line := range m.plan.Summary {
			m.addLog(line)
		}
		m.addLog("Waiting for disk confirmation.")
		return m.promptConfirmation(confirming)
	case mounted:
		if msg.err != nil {
			return m.finishLive(msg.err)
		}
		if msg.replaceKey {
			m.addLog("! A different age key already exists at the destination.")
			m.addLog("Confirm replacement or press Esc to stop.")
			return m.promptConfirmation(replacingKey)
		}
		return m.installLive(false)
	case installed:
		return m.finishLive(msg.err)
	}
	return m, nil
}

func (m *model) addLog(line string) {
	m.log = append(m.log, strings.Split(ansi.Strip(line), "\n")...)
	const limit = 200
	if len(m.log) > limit {
		m.log = m.log[len(m.log)-limit:]
	}
}

func (m model) finishLive(err error) (tea.Model, tea.Cmd) {
	m.phase = finished
	m.failed = err != nil
	m.plan = nil
	if err != nil {
		m.addLog("! " + err.Error())
		m.addLog("Installation stopped. Check the target mounts before retrying.")
	} else {
		m.addLog("✓ Installation complete. Reboot manually when ready.")
	}
	return m, nil
}
