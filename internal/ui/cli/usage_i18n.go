package cli

import (
	"sync"

	"github.com/Or4cu1o/mothdex-cli/internal/app"
	"github.com/Or4cu1o/mothdex-cli/internal/i18n"
	"github.com/Or4cu1o/mothdex-cli/locales"
)

// Embedded English is the single source for stable JSON text; human output uses
// the same key with the selected language.
var englishErrors = sync.OnceValue(func() *i18n.Translator {
	b, err := i18n.Load(locales.FS)
	if err != nil {
		return nil
	}
	return b.New(i18n.Fallback)
})

func usageKey(command, key string, args map[string]any) *app.Error {
	return usageDetail(command, "ui.cli.usage_details."+key, args)
}

func usageDetail(command, key string, args map[string]any) *app.Error {
	if args == nil {
		args = map[string]any{}
	}
	args["command"] = command
	args["detail_key"] = key
	detail := "invalid command options"
	if tr := englishErrors(); tr != nil && tr.Has(key) {
		detail = tr.T(args["detail_key"].(string), i18n.Args(args))
	}
	args["detail"] = detail
	return &app.Error{Code: app.CodeUsage, Message: detail, Args: args}
}
