package app

import (
	"context"
	"flag"
	"fmt"
	"io"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/evidence"
	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
	"starshipbuoy/internal/spool"
)

func runRebuild(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	_ = ctx
	_ = stdout
	fs := flag.NewFlagSet("rebuild", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := Options{}
	fs.StringVar(&opts.ConfigPath, "config", "", "config JSON")
	fs.StringVar(&opts.TimelinePath, "timeline", "", "timeline JSONL")
	fs.StringVar(&opts.ReportPath, "report", "", "report JSON")
	fs.StringVar(&opts.EvidenceDir, "evidence-dir", "", "evidence directory")
	fs.StringVar(&opts.WorkDir, "work-dir", "", "work directory")
	fs.IntVar(&opts.MemoryMiB, "memory-mib", 128, "memory budget")
	fs.IntVar(&opts.Workers, "workers", 1, "workers")
	fs.IntVar(&opts.MaxOpenFiles, "max-open-files", 64, "maximum open files")
	fs.IntVar(&opts.MaxLineBytes, "max-line-bytes", ingest.DefaultMaxLineBytes, "maximum JSONL line length")
	if err := fs.Parse(args); err != nil {
		return ExitInvalid
	}
	opts.Logs = fs.Args()
	if opts.ConfigPath == "" || opts.TimelinePath == "" || opts.ReportPath == "" || opts.EvidenceDir == "" || opts.WorkDir == "" || len(opts.Logs) == 0 {
		fmt.Fprintln(stderr, "rebuild requires --config, --timeline, --report, --evidence-dir, --work-dir and logs")
		return ExitInvalid
	}
	cfg, configDigest, err := config.LoadWithDigest(opts.ConfigPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	uniqueLogs, _ := ingest.NormalizeInputPaths(opts.Logs)
	inputs, err := spool.InputSummaries(uniqueLogs)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	records, issues, err := ingest.DecodeFiles(cfg, opts.Logs, opts.MaxLineBytes, opts.Workers)
	if err != nil || len(records) == 0 {
		writeIssues(stderr, issues)
		return ExitInvalid
	}
	params := rebuildParams(opts)
	identity := spool.Identity{ConfigSHA256: configDigest, Inputs: inputs, Parameters: params}
	if err := checkRecoverableManifest(opts.WorkDir, identity); err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	stable, artifacts, stats, err := spool.SortAndPersist(records, cfg.RelayRank, spool.SortOptions{WorkDir: opts.WorkDir, MemoryMiB: opts.MemoryMiB, MaxOpenFiles: opts.MaxOpenFiles})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	result := rebuild.Build(cfg, stable)
	if err := evidence.Publish(opts.TimelinePath, opts.ReportPath, opts.EvidenceDir, result); err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	if err := saveFoundationManifest(opts, identity, artifacts, stats, result); err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	if len(issues) > 0 || hasAuditFlags(result) {
		writeIssues(stderr, issues)
		return ExitAudit
	}
	return ExitOK
}

func hasAuditFlags(result rebuild.Result) bool {
	for _, entry := range result.Timeline {
		if len(entry.Flags) > 0 || entry.DuplicateCount > 1 || entry.CandidateCount > 1 || entry.TimeConfidence != "high" {
			return true
		}
	}
	return false
}
