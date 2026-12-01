package cli

import (
	"context"
	"strconv"
	"strings"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
)

// outcome is what a command produced: the --json data, the human renderer, and where the answer
// came from. A command that fails after producing partial data (a batch download) returns both.
type outcome struct {
	data  any
	meta  *app.ResultMeta
	human func(p *printer)
	warn  func(p *printer) // reports warnings in both modes (stderr, and warnings[] with --json)
	// follow runs after the outcome was printed, in a Shell with a person at the terminal: it may ask
	// something and return the outcome of what it started (the "Download anyway" question). Its error
	// replaces the one of the outcome it follows.
	follow func() (outcome, error)
}

// exec opens the service, runs fn, and prints the result in the mode the flags select.
func (r *runtime) exec(fn func(ctx context.Context, s *Session) (outcome, error)) error {
	s, err := r.open()
	if err != nil {
		return err
	}
	out, ferr := fn(r.ctx, s)
	p := r.printer()
	if ferr != nil && out.data == nil {
		return ferr
	}
	for {
		p.meta = out.meta
		if out.warn != nil {
			out.warn(p)
		}
		if p.g.Events {
			if err := r.finishEvents(out.data, ferr); err != nil {
				return err
			}
		} else if p.g.JSON {
			r.jsonDone = true
			if werr := p.writeJSON(r.cmd, out.data, ferr); werr != nil {
				return werr
			}
		} else if out.human != nil {
			out.human(p)
		}
		if out.follow == nil || p.g.JSON || p.g.Events {
			return ferr
		}
		if out, ferr = out.follow(); ferr != nil && out.data == nil {
			return ferr
		}
	}
}

// noSession is for commands that never need the service (version, shell, tui, gui).
func (r *runtime) local(fn func(p *printer) (any, func(p *printer), error)) error {
	p := r.printer()
	data, human, err := fn(p)
	if err != nil {
		return err
	}
	if p.g.JSON {
		r.jsonDone = true
		return p.writeJSON(r.cmd, data, nil)
	}
	if human != nil {
		human(p)
	}
	return nil
}

// parseRef reads <#|slug>: all digits is a 1-based index of the last search, anything else a slug.
// --slug forces the slug reading (a numeric slug is possible).
func parseRef(command, arg string, forceSlug bool) (app.Ref, error) {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return app.Ref{}, usageKey(command, "ref_required", nil)
	}
	if !forceSlug {
		if n, err := strconv.Atoi(arg); err == nil {
			if n < 1 {
				return app.Ref{}, usageKey(command, "ref_index", nil)
			}
			return app.Ref{Index: n}, nil
		}
	}
	return app.Ref{Slug: arg}, nil
}

// splitList flattens repeated and comma-separated flag values.
func splitList(in []string) []string {
	var out []string
	for _, v := range in {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}
