package app

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

func runValidate(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	_ = ctx
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := Options{}
	fs.StringVar(&opts.ConfigPath, "config", "", "config JSON")
	fs.StringVar(&opts.WorkDir, "work-dir", "", "work directory")
	fs.IntVar(&opts.MemoryMiB, "memory-mib", 128, "memory budget")
	fs.IntVar(&opts.Workers, "workers", 1, "workers")
	fs.IntVar(&opts.MaxLineBytes, "max-line-bytes", ingest.DefaultMaxLineBytes, "maximum JSONL line length")
	if err := fs.Parse(args); err != nil {
		return ExitInvalid
	}
	opts.Logs = fs.Args()
	if opts.ConfigPath == "" || len(opts.Logs) == 0 {
		fmt.Fprintln(stderr, "validate requires --config and at least one log")
		return ExitInvalid
	}
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	records, issues, err := ingest.DecodeFiles(cfg, opts.Logs, opts.MaxLineBytes, opts.Workers)
	writeIssues(stdout, issues)
	if err != nil || len(records) == 0 {
		return ExitInvalid
	}
	if len(issues) > 0 {
		return ExitAudit
	}
	return ExitOK
}

func writeIssues(w io.Writer, issues []ingest.Issue) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, issue := range issues {
		_ = enc.Encode(issue)
	}
}
