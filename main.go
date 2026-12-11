package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type config struct {
	jobsPath    string
	concurrency int
	timeout     time.Duration
	command     []string
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if cfg.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.timeout)
		defer cancel()
	}

	jobs, err := os.Open(cfg.jobsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(1)
	}
	defer jobs.Close()

	summary, err := NewRunner(cfg.concurrency).Run(ctx, jobs, cfg.command, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "batchrun:", err)
		os.Exit(1)
	}
	if summary.Failed > 0 {
		os.Exit(1)
	}
}

func parseConfig(argv []string) (config, error) {
	sep := -1
	for i, arg := range argv {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep < 0 {
		return config{}, errors.New("missing -- before command")
	}
	if sep == 0 {
		return config{}, errors.New("missing jobs file")
	}

	fs := flag.NewFlagSet("batchrun", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	concurrency := fs.Int("concurrency", 4, "maximum parallel jobs")
	timeout := fs.Duration("timeout", 0, "overall timeout, zero disables")
	if err := fs.Parse(argv[1:sep]); err != nil {
		return config{}, err
	}
	if fs.NArg() != 0 {
		return config{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	command := argv[sep+1:]
	if len(command) == 0 {
		return config{}, errors.New("missing command after --")
	}
	if *concurrency < 1 {
		return config{}, errors.New("concurrency must be at least 1")
	}
	if *timeout < 0 {
		return config{}, errors.New("timeout must not be negative")
	}
	return config{
		jobsPath:    argv[0],
		concurrency: *concurrency,
		timeout:     *timeout,
		command:     command,
	}, nil
}
