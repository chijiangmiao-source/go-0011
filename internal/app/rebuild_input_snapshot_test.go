package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"starshipbuoy/internal/app"
)

func TestModel_RebuildRejectsInputChangedDuringRead(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "changed log is rejected before outputs are published"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeConfig(t, dir)
			stableLog := filepath.Join(dir, "a-stable.jsonl")
			changingLog := filepath.Join(dir, "z-changing.jsonl")
			stableLine := appLine("b1", "stable", 0, "satellite", `{"v":0}`) + "\n"
			if err := os.WriteFile(stableLog, []byte(strings.Repeat(stableLine, 20000)), 0o644); err != nil {
				t.Fatal(err)
			}
			variants := [][]byte{
				[]byte(appLine("b1", "changing", 1, "satellite", `{"v":1}`) + "\n"),
				[]byte(appLine("b1", "changing", 2, "satellite", `{"v":2}`) + "\n"),
			}
			if err := os.WriteFile(changingLog, variants[0], 0o644); err != nil {
				t.Fatal(err)
			}

			timeline := filepath.Join(dir, "timeline.jsonl")
			report := filepath.Join(dir, "report.json")
			evidenceDir := filepath.Join(dir, "evidence")
			workDir := filepath.Join(dir, "work")
			var stdout, stderr bytes.Buffer
			done := make(chan int, 1)
			go func() {
				done <- app.Run([]string{
					"rebuild", "--config", cfg,
					"--timeline", timeline,
					"--report", report,
					"--evidence-dir", evidenceDir,
					"--work-dir", workDir,
					stableLog, changingLog,
				}, &stdout, &stderr)
			}()

			writes := 0
			var code int
		writeLoop:
			for {
				select {
				case code = <-done:
					break writeLoop
				default:
					if err := os.WriteFile(changingLog, variants[writes%len(variants)], 0o644); err != nil {
						t.Fatalf("change input during rebuild: %v", err)
					}
					writes++
				}
			}
			if writes < 2 {
				t.Fatalf("test did not change the input while rebuild was running (writes=%d)", writes)
			}
			if code != app.ExitInvalid {
				t.Fatalf("rebuild exit = %d, want invalid for an input changed during reading; stderr=%s", code, stderr.String())
			}
			for _, path := range []string{timeline, report, evidenceDir} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("published %s after detecting an unstable input; stat error=%v", path, err)
				}
			}
		})
	}
}
