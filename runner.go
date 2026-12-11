package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

type Summary struct {
	Total     int
	Succeeded int
	Failed    int
}

type job struct {
	index int
	line  string
	err   error
}

type result struct {
	index  int
	stdout []byte
	stderr []byte
	err    error
}

type Runner struct {
	concurrency int
	execute     func(context.Context, []string, string) ([]byte, []byte, error)
}

func NewRunner(concurrency int) *Runner {
	return &Runner{concurrency: concurrency, execute: runCommand}
}

func runCommand(ctx context.Context, command []string, input string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

func (r *Runner) Run(ctx context.Context, jobs io.Reader, command []string, stdout, stderr io.Writer) (Summary, error) {
	if r.concurrency < 1 {
		return Summary{}, errors.New("concurrency must be at least 1")
	}
	if len(command) == 0 {
		return Summary{}, errors.New("command is required")
	}

	work := make(chan job)
	results := make(chan result)
	var workers sync.WaitGroup
	for i := 0; i < r.concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := range work {
				if j.err != nil {
					results <- result{index: j.index, err: j.err}
					continue
				}
				out, errOut, err := r.execute(ctx, command, j.line+"\n")
				if err != nil {
					err = fmt.Errorf("job %d: %w", j.index, err)
				}
				results <- result{index: j.index, stdout: out, stderr: errOut, err: err}
			}
		}()
	}

	collected := make(chan Summary, 1)
	go func() {
		var summary Summary
		for res := range results {
			summary.Total++
			if res.err != nil {
				summary.Failed++
				fmt.Fprintf(stderr, "batchrun: job %d failed: %v\n", res.index, res.err)
			} else {
				summary.Succeeded++
			}
			if len(res.stdout) > 0 {
				_, _ = stdout.Write(res.stdout)
			}
			if len(res.stderr) > 0 {
				_, _ = stderr.Write(res.stderr)
			}
		}
		collected <- summary
	}()

	scanner := bufio.NewScanner(jobs)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	var scanErr error
	index := 0
scanLoop:
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		index++
		var jobErr error
		if !json.Valid([]byte(line)) {
			jobErr = errors.New("invalid json")
		}
		select {
		case work <- job{index: index, line: line, err: jobErr}:
		case <-ctx.Done():
			scanErr = ctx.Err()
			break scanLoop
		}
	}
	if err := scanner.Err(); err != nil && scanErr == nil {
		scanErr = err
	}
	close(work)
	workers.Wait()
	close(results)
	summary := <-collected
	return summary, scanErr
}
