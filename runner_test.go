package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig([]string{"jobs.jsonl", "--concurrency", "3", "--timeout", "2s", "--", "sh", "-c", "cat"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.jobsPath != "jobs.jsonl" || cfg.concurrency != 3 || cfg.timeout != 2*time.Second {
		t.Fatalf("config = %+v", cfg)
	}
	if len(cfg.command) != 3 || cfg.command[0] != "sh" {
		t.Fatalf("command = %#v", cfg.command)
	}
}

func TestParseConfigRejectsBadInput(t *testing.T) {
	cases := [][]string{
		{"jobs.jsonl", "sh"},
		{"--", "sh"},
		{"jobs.jsonl", "--concurrency", "0", "--", "sh"},
		{"jobs.jsonl", "--timeout", "-1s", "--", "sh"},
		{"jobs.jsonl", "--"},
		{"jobs.jsonl", "extra", "--", "sh"},
	}
	for _, argv := range cases {
		if _, err := parseConfig(argv); err == nil {
			t.Errorf("parseConfig(%#v) succeeded", argv)
		}
	}
}

func TestRunnerCountsAndPassesInput(t *testing.T) {
	input := "{\"id\":1}\n{\"id\":2}\n\n"
	var stdout, stderr bytes.Buffer
	r := NewRunner(2)
	r.execute = func(ctx context.Context, command []string, input string) ([]byte, []byte, error) {
		return []byte(input), nil, nil
	}
	summary, err := r.Run(context.Background(), strings.NewReader(input), []string{"echo"}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 2 || summary.Succeeded != 2 || summary.Failed != 0 {
		t.Fatalf("summary = %+v", summary)
	}
	if strings.Count(stdout.String(), "\"id\"") != 2 {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunnerReportsInvalidJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	called := false
	r := NewRunner(1)
	r.execute = func(ctx context.Context, command []string, input string) ([]byte, []byte, error) {
		called = true
		return nil, nil, nil
	}
	summary, err := r.Run(context.Background(), strings.NewReader("not json\n"), []string{"echo"}, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("invalid job was executed")
	}
	if summary.Total != 1 || summary.Failed != 1 {
		t.Fatalf("summary = %+v", summary)
	}
	if !strings.Contains(stderr.String(), "invalid json") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunnerRejectsBadConcurrency(t *testing.T) {
	r := NewRunner(0)
	_, err := r.Run(context.Background(), strings.NewReader(""), []string{"echo"}, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error")
	}
}
