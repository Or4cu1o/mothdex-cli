package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/ui/cli"
)

// The child writes to descriptor 1, so this detects an accidental SIGPIPE exit (141 on Unix).
func TestEventOutputClosedPipeChild(_ *testing.T) {
	if os.Getenv("MOTHDEX_EVENT_PIPE_CHILD") != "1" {
		return
	}
	d := deps(nil, os.Stdout, io.Discard, nil)
	os.Exit(cli.Execute(context.Background(), d, []string{"version", "--events"}))
}

func TestEventOutputClosedPipeReturns130(t *testing.T) {
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := read.Close(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = write.Close() }()
	child := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestEventOutputClosedPipeChild$") //nolint:gosec // Runs this test executable only.
	child.Env = append(os.Environ(), "MOTHDEX_EVENT_PIPE_CHILD=1")
	child.Stdout = write
	err = child.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 130 {
		t.Fatalf("child exit: %v", err)
	}
}
