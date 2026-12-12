package main

import (
	"context"
	"fmt"
	"github.com/stiffis/sidraCLI/internal/backend/sidra"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"

	"github.com/stiffis/sidraCLI/internal/clock"
	"github.com/stiffis/sidraCLI/internal/secret"
	"github.com/stiffis/sidraCLI/internal/term/kitty"
	"github.com/stiffis/sidraCLI/internal/term/probe"
	"github.com/stiffis/sidraCLI/internal/term/ttyin"
	"github.com/stiffis/sidraCLI/internal/tui"
)

const (
	schemeReportsOff = "\x1b[?2031l"
	exposedWarning   = "sidraCLI: the Cider token was readable by other users; regenerate it in Cider\n"
)

type session struct {
	stores stores
	probe  probe.Result
	in     *ttyin.Filter
}

func prepare(getenv func(string) string) session {
	s := session{stores: loadStores(getenv)}
	s.probe = probe.Run(getenv, probe.Budget)
	lipgloss.SetHasDarkBackground(s.probe.Dark)
	s.in = ttyin.New(os.Stdin, nil)
	return s
}

func finish(out io.Writer, s session, tty bool) {
	_ = kitty.Clear()
	if tty {
		_, _ = io.WriteString(out, schemeReportsOff)
	}
}

func warnings(errOut io.Writer, s session) {
	if s.stores.secrets.Has(secret.ProblemExposed) {
		_, _ = io.WriteString(errOut, exposedWarning)
	}
}

func main() { os.Exit(run(nil)) }

func run(bridge *sidra.Bridge) int {
	s := prepare(os.Getenv)
	s.stores.bridge = bridge
	tty := term.IsTerminal(os.Stdout.Fd())
	defer finish(os.Stdout, s, tty)
	defer warnings(os.Stderr, s)
	defer s.stores.config.Close()
	d, err := compose(context.Background(), os.Getenv, s.stores, s.probe, lipgloss.ColorProfile(), clock.Real{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if d.State != nil {
		defer d.State.Close()
	}
	if tty {
		d.Clipboard = func(seq string) { _, _ = io.WriteString(os.Stdout, seq) }
	}
	model := tui.New(d)
	defer model.Close()
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithReportFocus(), tea.WithInput(s.in))
	s.in.OnScheme(func(dark bool) { p.Send(probe.SchemeChanged{Dark: dark}) })
	if tty && s.probe.SchemeNotify {
		_, _ = io.WriteString(os.Stdout, "\x1b[?2031h")
	}
	_, err = p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	return 0
}
