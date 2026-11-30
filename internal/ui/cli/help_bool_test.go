package cli

import (
	"context"
	"strings"
	"testing"
)

func TestHelpBooleanDisplayKeepsNonBooleanValuesAndParsing(t *testing.T) {
	for _, locale := range []string{"en_us", "pt_br"} {
		for _, mode := range []string{"root", "command", "shell"} {
			t.Run(locale+"/"+mode, func(t *testing.T) {
				d, out := helpDeps(t)
				d.ProgramName = "mothdex"
				tr := d.Translator(locale)
				r := &runtime{d: d, ctx: context.Background()}
				args := []string{"--lang", locale, "--help"}
				if mode == "command" {
					args = []string{"--lang", locale, "help", "download"}
				}
				if mode == "shell" {
					r.run = NewRunner(d, &Session{T: tr}, false)
					args = []string{"help", "download"}
				}
				root := r.rootCommand()
				root.SetOut(out)
				root.SetErr(out)
				root.SetArgs(args)
				if err := root.ExecuteContext(r.ctx); err != nil {
					t.Fatal(err)
				}
				var booleanLine, stringLine string
				for _, line := range strings.Split(out.String(), "\n") {
					if strings.Contains(line, "--json") {
						booleanLine = line
					}
					if strings.Contains(line, "--lang string") {
						stringLine = line
					}
				}
				booleanUsage := tr.T("ui.cli.flags.json", nil)
				stringUsage := tr.T("ui.cli.flags.lang", nil)
				booleanColumn, stringColumn := strings.Index(booleanLine, booleanUsage), strings.Index(stringLine, stringUsage)
				if strings.Contains(out.String(), "[=true|false]") || booleanColumn < 0 || stringColumn < 0 || booleanColumn != stringColumn {
					t.Fatalf("flag display or alignment changed:\n%s\n%s", booleanLine, stringLine)
				}
				if err := root.PersistentFlags().Parse([]string{"--json"}); err != nil || !r.g.JSON {
					t.Fatalf("bare boolean parsing changed: %v", err)
				}
				if err := root.PersistentFlags().Parse([]string{"--json=false"}); err != nil || r.g.JSON {
					t.Fatalf("explicit false parsing changed: %v", err)
				}
			})
		}
	}
}
