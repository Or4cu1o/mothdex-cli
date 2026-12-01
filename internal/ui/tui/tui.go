// Package tui is the full-screen terminal UI (docs/ux/tui.md) on Bubble Tea v2. It is a thin layer
// over the app service: the screens draw and map keys, and every rule that is not about that lives
// below it (docs/contracts/cli/ui.md section 3).
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
)

const exitInterrupted = 130

// Run is the launcher the composition root injects as cli.Deps.TUI.
func Run(ctx context.Context, tenv cli.TUIEnv) int {
	e := newEnvFrom(ctx, tenv.Session)
	e.updateNotice = tenv.UpdateNotice
	m := newModel(e, newSearch(readState(e.dataDir)))
	p := tea.NewProgram(guard{m, e}, tea.WithContext(ctx), tea.WithInput(tenv.Stdin), tea.WithOutput(tenv.Stdout), tea.WithoutSignalHandler())
	if tenv.Interrupts != nil {
		// Ctrl+C is a key in raw mode. A SIGINT sent from outside (kill -INT, a timeout wrapper) takes
		// the same road, so it asks to quit like Ctrl+C does instead of being swallowed.
		sig, release := tenv.Interrupts()
		defer release()
		stop := make(chan struct{})
		defer close(stop)
		go func() {
			for {
				select {
				case <-sig:
					p.Send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
				case <-stop:
					return
				}
			}
		}()
	}
	_, err := p.Run()
	return e.finish(ctx, tenv.Stderr, err)
}

// finish is the exit code of a run that ended with err, after saying on stderr what a person needs for it.
func (e *env) finish(ctx context.Context, stderr io.Writer, err error) int {
	if err == nil {
		return 0
	}
	// A panic comes first: Bubble Tea reports one as a killed program too, which alone means an interrupt.
	ref := e.panicRef.Load()
	if ref == nil && !errors.Is(err, tea.ErrProgramPanic) && (ctx.Err() != nil || errors.Is(err, tea.ErrProgramKilled)) {
		return exitInterrupted
	}
	_, _ = fmt.Fprintln(stderr, "mothdex:", err)
	var f failure
	if ref != nil { // guard already logged it: the ref shown is the one of the crash file
		f = failure{code: app.CodeInternal, ref: *ref, log: e.rep.LogPath()}
	} else {
		f = e.failureOf(&app.Error{Code: app.CodeInternal, Message: "the TUI stopped", Cause: err})
	}
	_, _ = fmt.Fprintln(stderr, " ", cli.CodeLine(e.tr(), e.st.utf8, f.code, f.ref))
	if f.log != "" {
		_, _ = fmt.Fprintln(stderr, " ", cli.LogLine(e.tr(), f.log))
	}
	return 1
}

// guard writes the crash file of a panic in Init, Update, View or a command while the stack is still there, and
// lets Bubble Tea recover and restore the terminal.
type guard struct {
	m tea.Model
	e *env
}

func (g guard) Init() tea.Cmd {
	defer g.crash()
	return g.command(g.m.Init())
}

func (g guard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer g.crash()
	next, cmd := g.m.Update(msg)
	return guard{next, g.e}, g.command(cmd)
}

func (g guard) View() tea.View {
	defer g.crash()
	return g.m.View()
}

// command is cmd under the same guard. Bubble Tea runs each command on a goroutine of its own and recovers a panic
// there, and runs the commands of a batch on further ones, so those are guarded too. A tea.Sequence would not be:
// its message type is not exported, and no screen uses one.
func (g guard) command(cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		defer g.crash()
		msg := cmd()
		batch, ok := msg.(tea.BatchMsg)
		if !ok {
			return msg
		}
		guarded := make(tea.BatchMsg, len(batch))
		for i, c := range batch {
			guarded[i] = g.command(c)
		}
		return guarded
	}
}

func (g guard) crash() {
	v := recover()
	if v == nil {
		return
	}
	if g.e.rep != nil && g.e.rep.Logs != nil {
		ref := g.e.rep.Ref("tui", &app.Error{Code: app.CodeInternal, Message: "panic", Cause: fmt.Errorf("%v", v)},
			slog.String("stack", string(debug.Stack())))
		_, _ = g.e.rep.Logs.WriteCrash(v, debug.Stack(), ref) // the log line already holds the stack
		g.e.panicRef.CompareAndSwap(nil, &ref)
	}
	panic(v)
}

func newEnvFrom(ctx context.Context, s *cli.Session) *env {
	return &env{
		ctx: ctx, svc: s.Svc, t: s.T, translate: s.Translate, colorOff: s.ColorOff, st: newStyles(s.NoColor, s.UTF8), prefer: s.Prefer, confirm: s.Confirm, boxart: s.Boxart, pageSize: s.PageSize,
		dataDir: s.DataDir, logPath: s.LogPath, log: s.Log, rep: &cli.Reporter{Logs: s.Logs}, now: time.Now, after: realAfter, seq: &atomic.Int64{}, num: printer(s.T),
	}
}
