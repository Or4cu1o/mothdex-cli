package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	mlog "github.com/Or4cu1o/mothdex-cli/internal/log"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
)

type goMsg struct{}

// crashing is a model whose command panics two batches deep, from Init or from Update.
type crashing struct{ fromInit bool }

func (c crashing) boom() tea.Cmd {
	quiet := func() tea.Msg { return nil }
	return tea.Batch(quiet, tea.Batch(quiet, func() tea.Msg { panic("boom in a command") }))
}

func (c crashing) Init() tea.Cmd {
	if c.fromInit {
		return c.boom()
	}
	return func() tea.Msg { return goMsg{} }
}

func (c crashing) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(goMsg); ok {
		return c, c.boom()
	}
	return c, nil
}

func (c crashing) View() tea.View { return tea.NewView("") }

// Bubble Tea runs each command on a goroutine of its own and recovers a panic there: the crash file and its log
// line must be written on the way, as for a panic in Update (logs.md section 5, T-123).
func TestAPanicInACommandWritesACrashFile(t *testing.T) {
	for name, fromInit := range map[string]bool{"from Init": true, "from Update": false} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			logs := mlog.StartSession(mlog.SessionOptions{Binary: "cli"})
			if err := logs.Attach(mlog.AttachOptions{Dir: dir}); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = logs.Close() }()
			e := testEnv(t, &fakeSvc{})
			e.rep = &cli.Reporter{Logs: logs}

			p := tea.NewProgram(guard{crashing{fromInit}, e}, tea.WithContext(context.Background()), tea.WithInput(nil),
				tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
			if _, err := p.Run(); !errors.Is(err, tea.ErrProgramPanic) {
				t.Fatalf("Run: %v, want the panic Bubble Tea recovered", err)
			}

			files, err := filepath.Glob(filepath.Join(dir, mlog.CrashDir, "*.txt"))
			if err != nil || len(files) != 1 {
				t.Fatalf("crash files %v (%v), want one", files, err)
			}
			text, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(text), "panic: boom in a command") || !strings.Contains(string(text), "crashing.boom") {
				t.Errorf("the crash file lacks the value or the stack:\n%s", text)
			}
		})
	}
}
