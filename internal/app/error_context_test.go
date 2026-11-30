package app

import (
	"errors"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/config"
	"github.com/Or4cu1o/mothdex-cli/pkg/mothdex"
)

func TestAPIErrorCarriesDisplayContext(t *testing.T) {
	for _, kind := range []mothdex.Kind{mothdex.KindUpstream, mothdex.KindAPI} {
		var e *Error
		err := wrap(&mothdex.Error{Kind: kind, HTTPStatus: 503})
		if !errors.As(err, &e) || e.Args["status"] != 503 {
			t.Fatalf("missing display status: %+v", e)
		}
	}
}
func TestConfigFileErrorUsesFileGuidance(t *testing.T) {
	var e *Error
	err := ConfigError(&config.Error{Kind: config.KindUnreadable, Source: config.SourceFile, Reason: "invalid YAML"})
	if !errors.As(err, &e) || e.Args["message_key"] != "errors.invalid_config.file_message" || e.Args["hint_key"] != "errors.invalid_config.file_hint" {
		t.Fatalf("not a file error: %+v", e)
	}
}

func TestOnlyRedirectErrorsExposeTargetHost(t *testing.T) {
	for _, kind := range []mothdex.Kind{mothdex.KindUntrustedRedirect, mothdex.KindNetwork} {
		var e *Error
		if !errors.As(wrap(&mothdex.Error{Kind: kind, Host: "outside.example"}), &e) {
			t.Fatal("missing app error")
		}
		_, hasHost := e.Args["host"]
		if hasHost != (kind == mothdex.KindUntrustedRedirect) {
			t.Fatalf("host for kind %v: %+v", kind, e.Args)
		}
	}
}
