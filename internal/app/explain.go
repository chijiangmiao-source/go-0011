package app

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strconv"

	"starshipbuoy/internal/evidence"
)

func runExplain(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	_ = ctx
	fs := flag.NewFlagSet("explain", flag.ContinueOnError)
	fs.SetOutput(stderr)
	opts := Options{}
	fs.StringVar(&opts.EvidenceDir, "evidence-dir", "", "evidence directory")
	fs.StringVar(&opts.BuoyID, "buoy", "", "buoy id")
	fs.StringVar(&opts.SessionID, "session", "", "session id")
	var logical string
	var raw string
	fs.StringVar(&logical, "sequence", "", "logical sequence")
	fs.StringVar(&raw, "raw-sequence", "", "raw sequence")
	if err := fs.Parse(args); err != nil {
		return ExitInvalid
	}
	if opts.EvidenceDir == "" || opts.BuoyID == "" || (logical == "" && raw == "") || (logical != "" && raw != "") {
		fmt.Fprintln(stderr, "explain requires --evidence-dir, --buoy, and exactly one of --sequence or --raw-sequence")
		return ExitInvalid
	}
	query := evidence.ExplainQuery{BuoyID: opts.BuoyID, SessionID: opts.SessionID}
	if logical != "" {
		v, err := strconv.ParseInt(logical, 10, 64)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return ExitInvalid
		}
		query.LogicalSequence = &v
	}
	if raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return ExitInvalid
		}
		query.RawSequence = &v
	}
	entries, err := evidence.Explain(opts.EvidenceDir, query)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitInvalid
	}
	if len(entries) == 0 {
		return ExitAudit
	}
	enc := json.NewEncoder(stdout)
	enc.SetEscapeHTML(false)
	for _, entry := range entries {
		if err := enc.Encode(entry); err != nil {
			fmt.Fprintln(stderr, err)
			return ExitInvalid
		}
	}
	return ExitOK
}
