package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"starshipbuoy/internal/app"
)

func TestModel_InterruptedManifestDoesNotPoisonRebuild(t *testing.T) {
	tests := []struct {
		name        string
		alter       func(t *testing.T, manifestPath, timelinePath string)
		wantInvalid bool
	}{
		{
			name: "truncated manifest is recoverable",
			alter: func(t *testing.T, manifestPath, _ string) {
				t.Helper()
				if err := os.WriteFile(manifestPath, []byte(`{"format_version":"1","algorithm":"foundation",`), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "complete manifest with different identity is rejected",
			alter: func(t *testing.T, manifestPath, _ string) {
				t.Helper()
				data, err := os.ReadFile(manifestPath)
				if err != nil {
					t.Fatal(err)
				}
				var manifest map[string]any
				if err := json.Unmarshal(data, &manifest); err != nil {
					t.Fatal(err)
				}
				manifest["config_sha256"] = "different-identity"
				data, err = json.Marshal(manifest)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantInvalid: true,
		},
		{
			name: "complete manifest with incompatible format is rejected",
			alter: func(t *testing.T, manifestPath, _ string) {
				t.Helper()
				data, err := os.ReadFile(manifestPath)
				if err != nil {
					t.Fatal(err)
				}
				var manifest map[string]any
				if err := json.Unmarshal(data, &manifest); err != nil {
					t.Fatal(err)
				}
				manifest["format_version"] = "future-version"
				data, err = json.Marshal(manifest)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantInvalid: true,
		},
		{
			name: "complete manifest with damaged artifact is rejected",
			alter: func(t *testing.T, _, timelinePath string) {
				t.Helper()
				if err := os.WriteFile(timelinePath, []byte("damaged\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantInvalid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeConfig(t, dir)
			logPath := filepath.Join(dir, "log.jsonl")
			if err := os.WriteFile(logPath, []byte(appLine("b1", "s1", 1, "satellite", `{"v":1}`)+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			timelinePath := filepath.Join(dir, "timeline.jsonl")
			reportPath := filepath.Join(dir, "report.json")
			evidenceDir := filepath.Join(dir, "evidence")
			workDir := filepath.Join(dir, "work")
			args := []string{"rebuild", "--config", cfg, "--timeline", timelinePath, "--report", reportPath, "--evidence-dir", evidenceDir, "--work-dir", workDir, logPath}

			var stdout, stderr bytes.Buffer
			firstCode := app.Run(args, &stdout, &stderr)
			if firstCode == app.ExitInvalid {
				t.Fatalf("initial rebuild exit = %d, want successful or audit result; stderr=%s", firstCode, stderr.String())
			}

			tt.alter(t, filepath.Join(workDir, "manifest.json"), timelinePath)
			stdout.Reset()
			stderr.Reset()
			got := app.Run(args, &stdout, &stderr)
			if tt.wantInvalid {
				if got != app.ExitInvalid {
					t.Fatalf("rebuild exit = %d, want %d; stderr=%s", got, app.ExitInvalid, stderr.String())
				}
			} else if got == app.ExitInvalid {
				t.Fatalf("rebuild after interrupted manifest write exit = %d, want reusable work directory; stderr=%s", got, stderr.String())
			}
		})
	}
}
