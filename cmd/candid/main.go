package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"candid/internal/run"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := execute(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "candid:", err)
		os.Exit(1)
	}
}

func execute(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("candid", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: candid")
		fmt.Fprintln(flags.Output(), "Run from the project root to generate a synthetic comparison in runs/.")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("expected no arguments, got %d", flags.NArg())
	}

	gallery, err := run.Fixture(ctx, "runs", filepath.Join("skills", "candid-selection", "SKILL.md"))
	if err != nil {
		return err
	}
	fmt.Println(gallery)
	return nil
}
