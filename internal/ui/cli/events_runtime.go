package cli

import (
	"io"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
)

func (p *printer) now() time.Time {
	if p.d.Now != nil {
		return p.d.Now()
	}
	return time.Now()
}

func (r *runtime) events() *eventStream {
	p := r.printer()
	if p.events == nil {
		if r.d.HandleEventPipe != nil {
			r.eventPipeStop = r.d.HandleEventPipe()
		}
		p.events = newEventStream(p.out, r.cmd, p.now, r.eventCancel)
	}
	return p.events
}

func (r *runtime) validateEvents(c *cobra.Command) error {
	if !r.g.Events {
		return nil
	}
	if r.g.JSON {
		return usageErr(r.cmd, "--events cannot be combined with --json")
	}
	if r.g.Version || c.Name() != "search" && c.Name() != "download" {
		return usageErr(r.cmd, "--events is only supported by search and download")
	}
	return nil
}

func (r *runtime) startEvents(fields map[string]any) error {
	fields["cli_version"] = ""
	if r.d.Version != nil {
		fields["cli_version"] = r.d.Version().Version
	}
	if err := r.events().write("start", fields); err != nil {
		return eventWriteError(err)
	}
	return r.printer().flushEventWarnings()
}

func (p *printer) flushEventWarnings() error {
	if p.events == nil || !p.events.hasStarted() {
		return nil
	}
	for p.eventWarnings < len(p.warns) {
		message := p.warns[p.eventWarnings]
		p.eventWarnings++
		if err := p.events.write("warning", map[string]any{"message": message}); err != nil {
			return eventWriteError(err)
		}
	}
	return nil
}

func (r *runtime) finishEvents(data any, err error) error {
	p := r.printer()
	stream := r.events()
	if werr := p.flushEventWarnings(); werr != nil {
		return werr
	}
	e := p.envelope(r.cmd, data, err)
	fields := map[string]any{"exit_code": 0, "data": e.Data, "meta": e.Meta, "warnings": e.Warnings}
	kind := "done"
	if e.Error != nil {
		kind = "error"
		fields["error"] = e.Error
		fields["exit_code"] = e.Error.ExitCode
	}
	r.jsonDone = true
	if werr := stream.write(kind, fields); werr != nil {
		return eventWriteError(werr)
	}
	return nil
}

func eventWriteError(err error) error {
	return &app.Error{Code: app.CodeCanceled, Message: "event output closed", Cause: err}
}

func (r *runtime) closeEventPipe() {
	if r.eventPipeStop != nil {
		r.eventPipeStop()
	}
}

type outputModes struct{ events, json bool }

// Cobra can reject a command or a flag before it reaches --events or --json. Read the output mode
// independently, respecting known value-taking flags and --, so usage errors keep their framing.
func requestedOutputModes(root *cobra.Command, args []string) outputModes {
	command, _, err := root.Find(args)
	if err != nil {
		command = root
	}
	flags := pflag.NewFlagSet("event-output", pflag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.ParseErrorsAllowlist.UnknownFlags = true
	// Accept arbitrary values here only to select error framing. Cobra validates the real booleans.
	var events, jsonMode string
	flags.StringVar(&events, "events", "false", "")
	flags.StringVar(&jsonMode, "json", "false", "")
	flags.Lookup("events").NoOptDefVal = "true"
	flags.Lookup("json").NoOptDefVal = "true"
	add := func(f *pflag.Flag) {
		if flags.Lookup(f.Name) != nil {
			return
		}
		flags.StringP(f.Name, f.Shorthand, "", "")
		flags.Lookup(f.Name).NoOptDefVal = f.NoOptDefVal
	}
	command.Flags().VisitAll(add)
	command.InheritedFlags().VisitAll(add)
	root.PersistentFlags().VisitAll(add)
	_ = flags.Parse(args)
	requested := func(value string) bool {
		enabled, err := strconv.ParseBool(value)
		return err != nil || enabled
	}
	return outputModes{events: requested(events), json: requested(jsonMode)}
}
