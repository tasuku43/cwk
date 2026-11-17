// Command cwk is the executable entry point for Chatwork CLI.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/tasuku43/cwk/internal/cli"
)

// Release builds inject both values with -ldflags.
var (
	version = "dev"
	commit  = ""
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	command := cli.New(os.Stdin, os.Stdout, os.Stderr)
	command.Version = cli.ResolveVersion(version)
	command.Commit = commit
	return command.RunContext(ctx, os.Args[1:])
}
