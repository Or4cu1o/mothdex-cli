package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	mlog "github.com/Or4cu1o/mothdex-cli/internal/log"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
)

type goMsg struct{}

// crashing is a model that panics in a command two batches deep, from Init or from Update, or in Update itself.
type crashing struct{ where string }

func (c crashing) boom() tea.Cmd {
	quiet := func() tea.Msg { return nil }
	return tea.Batch(quiet, tea.Batch(quiet, func() tea.Msg { panic("boom in a command") }))
}

func (c crashing) Init() tea.Cmd {
	if c.where == "Init" {
		return c.boom()
	}
	return func() tea.Msg { return goMsg{} }
}

func (c crashing) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(goMsg); ok {
		if c.where == "Update itself" {
			panic("boom in a command")
		}
		return c, c.boom()
	}
	return c, nil
}

func (c crashing) View() tea.View { return tea.NewView("") }

// Bubble Tea runs each command on a goroutine of its own and recovers a panic there: the crash file and its log
// line must be written on the way, as for a panic in Update. Either way the run exits 1 and shows the ref that the
// crash file holds, not an interrupt (logs.md section 5, T-123).
func TestAPanicLeavesACrashFileAndShowsItsRef(t *testing.T) {
	for _, where := range []string{"Init", "Update", "Update itself"} {
		t.Run(where, func(t *testing.T) {
			dir := t.TempDir()
			logs := mlog.StartSession(mlog.SessionOptions{Binary: "cli"})
			if err := logs.Attach(mlog.AttachOptions{Dir: dir}); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = logs.Close() }()
			e := testEnv(t, &fakeSvc{})
			e.rep = &cli.Reporter{Logs: logs}

			p := tea.NewProgram(guard{crashing{where}, e}, tea.WithContext(context.Background()), tea.WithInput(nil),
				tea.WithOutput(io.Discard), tea.WithoutSignalHandler())
			_, runErr := p.Run()
			if !errors.Is(runErr, tea.ErrProgramPanic) {
				t.Fatalf("Run: %v, want the panic Bubble Tea recovered", runErr)
			}
			var shown strings.Builder
			if code := e.finish(context.Background(), &shown, runErr); code != 1 {
				t.Errorf("exit %d, want 1", code)
			}

			files, err := filepath.Glob(filepath.Join(dir, mlog.CrashDir, "*.txt"))
			if err != nil || len(files) != 1 {
				t.Fatalf("crash files %v (%v), want one", files, err)
			}
			text, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(text), "panic: boom in a command") || !strings.Contains(string(text), "tui.crashing.") {
				t.Errorf("the crash file lacks the value or the stack:\n%s", text)
			}
			ref := regexp.MustCompile(`(?m)^ref: (\S+)$`).FindStringSubmatch(string(text))
			if ref == nil || !strings.Contains(shown.String(), "code: internal - ref: "+ref[1]) {
				t.Errorf("the ref shown is not the one of the crash file %v:\n%s", ref, shown.String())
			}
		})
	}
}

// A program that was killed with no panic is an interrupt.
func TestAKilledProgramIsAnInterrupt(t *testing.T) {
	var shown strings.Builder
	if code := testEnv(t, &fakeSvc{}).finish(context.Background(), &shown, tea.ErrProgramKilled); code != exitInterrupted || shown.Len() != 0 {
		t.Errorf("exit %d, stderr %q", code, shown.String())
	}
}
