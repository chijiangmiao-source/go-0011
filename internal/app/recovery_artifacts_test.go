package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"starshipbuoy/internal/app"
)

func TestModel_RebuildValidatesCompletedManifestArtifactsBeforeReuse(t *testing.T) {
	tests := []struct {
		name       string
		mutation   string
		wantCode   int
		wantStderr string
	}{
		{name: "unchanged artifacts permit deterministic rerun", wantCode: app.ExitAudit},
		{name: "modified timeline is rejected", mutation: "modify_timeline", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "modified report is rejected", mutation: "modify_report", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "modified ledger is rejected", mutation: "modify_ledger", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "modified evidence index is rejected", mutation: "modify_index", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "modified evidence metadata is rejected", mutation: "modify_metadata", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "modified registered spool block is rejected", mutation: "modify_block", wantCode: app.ExitInvalid, wantStderr: "checksum mismatch"},
		{name: "missing registered artifact is rejected", mutation: "remove_report", wantCode: app.ExitInvalid, wantStderr: "verify artifact"},
		{name: "different result identity remains rejected", mutation: "different_timeline", wantCode: app.ExitInvalid, wantStderr: "different inputs or result parameters"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeConfig(t, dir)
			logPath := filepath.Join(dir, "log.jsonl")
			if err := os.WriteFile(logPath, []byte(appLine("b1", "s1", 1, "satellite", `{"v":1}`)+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			timeline := filepath.Join(dir, "timeline.jsonl")
			report := filepath.Join(dir, "report.json")
			evidenceDir := filepath.Join(dir, "evidence")
			workDir := filepath.Join(dir, "work")
			args := []string{"rebuild", "--config", cfg, "--timeline", timeline, "--report", report, "--evidence-dir", evidenceDir, "--work-dir", workDir, logPath}

			var stdout, stderr bytes.Buffer
			if code := app.Run(args, &stdout, &stderr); code != app.ExitAudit {
				t.Fatalf("initial rebuild exit = %d, want %d; stderr=%s", code, app.ExitAudit, stderr.String())
			}
			originalTimeline, err := os.ReadFile(timeline)
			if err != nil {
				t.Fatal(err)
			}
			originalReport, err := os.ReadFile(report)
			if err != nil {
				t.Fatal(err)
			}

			const tampered = "tampered completed artifact\n"
			var tamperedPath string
			switch tt.mutation {
			case "modify_timeline":
				tamperedPath = timeline
			case "modify_report":
				tamperedPath = report
			case "modify_ledger":
				tamperedPath = filepath.Join(evidenceDir, "ledger.jsonl")
			case "modify_index":
				tamperedPath = filepath.Join(evidenceDir, "index.json")
			case "modify_metadata":
				tamperedPath = filepath.Join(evidenceDir, "metadata.json")
			case "modify_block":
				tamperedPath = filepath.Join(workDir, "blocks", "block-000000.jsonl")
			case "remove_report":
				if err := os.Remove(report); err != nil {
					t.Fatal(err)
				}
			case "different_timeline":
				args = append([]string(nil), args...)
				args[4] = filepath.Join(dir, "other-timeline.jsonl")
			}
			if tamperedPath != "" {
				if err := os.WriteFile(tamperedPath, []byte(tampered), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			stdout.Reset()
			stderr.Reset()
			if code := app.Run(args, &stdout, &stderr); code != tt.wantCode {
				t.Fatalf("rebuild exit = %d, want %d; stderr=%s", code, tt.wantCode, stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Fatalf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}

			if tamperedPath != "" {
				got, err := os.ReadFile(tamperedPath)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != tampered {
					t.Fatalf("rebuild overwrote the mismatched artifact before rejecting it: got %q", got)
				}
			} else if tt.mutation == "remove_report" {
				if _, err := os.Stat(report); !os.IsNotExist(err) {
					t.Fatalf("rebuild recreated the missing artifact before rejecting it: stat error=%v", err)
				}
			} else {
				gotTimeline, err := os.ReadFile(timeline)
				if err != nil {
					t.Fatal(err)
				}
				gotReport, err := os.ReadFile(report)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(gotTimeline, originalTimeline) || !bytes.Equal(gotReport, originalReport) {
					t.Fatal("rerun changed deterministic outputs")
				}
			}
		})
	}
}
