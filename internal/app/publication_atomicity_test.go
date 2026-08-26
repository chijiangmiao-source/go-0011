package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"starshipbuoy/internal/app"
)

func TestModel_RebuildPublicationIsAtomic(t *testing.T) {
	tests := []struct {
		name       string
		blockedTmp string
	}{
		{name: "index staging failure preserves previous generation", blockedTmp: "index.json.tmp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeConfig(t, dir)
			timeline := filepath.Join(dir, "timeline.jsonl")
			report := filepath.Join(dir, "report.json")
			evidenceDir := filepath.Join(dir, "evidence")
			oldLog := filepath.Join(dir, "old.jsonl")
			newLog := filepath.Join(dir, "new.jsonl")
			if err := os.WriteFile(oldLog, []byte(appLine("b1", "s1", 1, "satellite", `{"generation":"old"}`)+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(newLog, []byte(appLine("b1", "s1", 1, "satellite", `{"generation":"new"}`)+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}

			runRebuild := func(work, log string) (int, string) {
				var stdout, stderr bytes.Buffer
				code := app.Run([]string{"rebuild", "--config", cfg, "--timeline", timeline, "--report", report, "--evidence-dir", evidenceDir, "--work-dir", work, log}, &stdout, &stderr)
				return code, stderr.String()
			}
			if code, stderr := runRebuild(filepath.Join(dir, "old-work"), oldLog); code != app.ExitAudit {
				t.Fatalf("initial rebuild exit = %d, want %d; stderr=%s", code, app.ExitAudit, stderr)
			}

			paths := []string{
				timeline,
				report,
				filepath.Join(evidenceDir, "metadata.json"),
				filepath.Join(evidenceDir, "index.json"),
				filepath.Join(evidenceDir, "ledger.jsonl"),
			}
			before := make(map[string][]byte, len(paths))
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read initial artifact %s: %v", filepath.Base(path), err)
				}
				before[path] = data
			}

			var oldExplain, explainErr bytes.Buffer
			if code := app.Run([]string{"explain", "--evidence-dir", evidenceDir, "--buoy", "b1", "--sequence", "1"}, &oldExplain, &explainErr); code != app.ExitOK {
				t.Fatalf("initial explain exit = %d, want %d; stderr=%s", code, app.ExitOK, explainErr.String())
			}
			if err := os.Mkdir(filepath.Join(evidenceDir, tt.blockedTmp), 0o755); err != nil {
				t.Fatal(err)
			}

			if code, _ := runRebuild(filepath.Join(dir, "new-work"), newLog); code != app.ExitInvalid {
				t.Fatalf("failed publication exit = %d, want %d", code, app.ExitInvalid)
			}
			for _, path := range paths {
				after, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("read artifact after failed publication %s: %v", filepath.Base(path), err)
				}
				if !bytes.Equal(after, before[path]) {
					t.Errorf("%s changed after publication failed", filepath.Base(path))
				}
			}

			var newExplain, newExplainErr bytes.Buffer
			if code := app.Run([]string{"explain", "--evidence-dir", evidenceDir, "--buoy", "b1", "--sequence", "1"}, &newExplain, &newExplainErr); code != app.ExitOK {
				t.Fatalf("explain after failed publication exit = %d, want %d; stderr=%s", code, app.ExitOK, newExplainErr.String())
			}
			if !bytes.Equal(newExplain.Bytes(), oldExplain.Bytes()) {
				t.Errorf("explain result changed after publication failed")
			}
		})
	}
}
