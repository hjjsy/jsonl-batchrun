# jsonl-batchrun

Runs a command once per JSONL record with a bounded worker pool. Each record is passed to the command on stdin, which keeps the runner small and easy to pair with shell scripts, git hooks, or queue drains.

## What it does

- Reads one JSON object per line; blank lines are skipped.
- Validates each line before dispatching it.
- Keeps at most `--concurrency` commands in flight.
- Writes command stdout and stderr as jobs finish.
- Counts successes and failures and exits non-zero if any job fails.
- Sends SIGINT and SIGTERM through to running commands.

## Usage

go run . jobs.jsonl --concurrency 4 -- ./job.sh

Each job receives its JSON line on stdin:

printf '%s\n' '{"id":42,"path":"README.md"}' | ./job.sh

Options:

- `--concurrency N` maximum parallel jobs (default 4).
- `--timeout D` overall timeout, for example `30s`; zero disables it.

Example input:

{"id":1,"repo":"api"}
{"id":2,"repo":"worker"}

## Edge cases

- Invalid JSON is reported as a failed job and is not executed.
- Empty lines are ignored.
- A command exit error marks the job failed but does not stop other jobs.
- Output from concurrent jobs can interleave.

## Development

go test ./...
go vet ./...

The runner is stdlib only. The scanner buffer is raised to 1 MiB so larger records do not fail at the default token limit.
