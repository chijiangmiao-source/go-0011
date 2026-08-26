package app_test

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"starshipbuoy/internal/app"
)

func TestModel_ExplainRejectsEvidenceIntegrityFailures(t *testing.T) {
	type mutation func(*testing.T, string)
	replace := func(name, old, new string) mutation {
		return func(t *testing.T, evidenceDir string) {
			t.Helper()
			path := filepath.Join(evidenceDir, name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			changed := bytes.Replace(data, []byte(old), []byte(new), 1)
			if bytes.Equal(changed, data) {
				t.Fatalf("%s did not contain %q", name, old)
			}
			if err := os.WriteFile(path, changed, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	remove := func(name string) mutation {
		return func(t *testing.T, evidenceDir string) {
			t.Helper()
			if err := os.Remove(filepath.Join(evidenceDir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	truncateLedger := func(t *testing.T, evidenceDir string) {
		t.Helper()
		path := filepath.Join(evidenceDir, "ledger.jsonl")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		last := bytes.LastIndexByte(bytes.TrimSuffix(data, []byte{'\n'}), '\n')
		if last < 0 {
			t.Fatal("ledger did not contain multiple entries")
		}
		if err := os.WriteFile(path, data[:last+1], 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mismatchReference := func(t *testing.T, evidenceDir string) {
		t.Helper()
		indexPath := filepath.Join(evidenceDir, "index.json")
		oldIndex, err := os.ReadFile(indexPath)
		if err != nil {
			t.Fatal(err)
		}
		marker := []byte(`"decision_id":"`)
		start := bytes.Index(oldIndex, marker)
		if start < 0 {
			t.Fatal("index did not contain a decision reference")
		}
		start += len(marker)
		end := bytes.IndexByte(oldIndex[start:], '"')
		if end < 0 {
			t.Fatal("index decision reference was unterminated")
		}
		newIndex := append([]byte(nil), oldIndex...)
		newIndex = append(newIndex[:start], append([]byte(strings.Repeat("f", end)), newIndex[start+end:]...)...)
		if err := os.WriteFile(indexPath, newIndex, 0o644); err != nil {
			t.Fatal(err)
		}

		metadataPath := filepath.Join(evidenceDir, "metadata.json")
		metadata, err := os.ReadFile(metadataPath)
		if err != nil {
			t.Fatal(err)
		}
		oldDigest := fmt.Sprintf("%x", sha256.Sum256(oldIndex))
		newDigest := fmt.Sprintf("%x", sha256.Sum256(newIndex))
		metadata = bytes.ReplaceAll(metadata, []byte(oldDigest), []byte(newDigest))
		if err := os.WriteFile(metadataPath, metadata, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name         string
		query        []string
		mutate       mutation
		wantExit     int
		wantSessions []string
	}{
		{name: "intact logical query", query: []string{"--sequence", "1"}, wantExit: app.ExitOK, wantSessions: []string{"s1", "s2"}},
		{name: "intact raw query", query: []string{"--raw-sequence", "1"}, wantExit: app.ExitOK, wantSessions: []string{"s1", "s2"}},
		{name: "modified ledger", query: []string{"--sequence", "1", "--session", "s1"}, mutate: replace("ledger.jsonl", `"time_confidence":"untrusted"`, `"time_confidence":"low"`), wantExit: app.ExitInvalid},
		{name: "cleanly truncated ledger", query: []string{"--sequence", "1", "--session", "s1"}, mutate: truncateLedger, wantExit: app.ExitInvalid},
		{name: "missing ledger", query: []string{"--sequence", "1"}, mutate: remove("ledger.jsonl"), wantExit: app.ExitInvalid},
		{name: "modified index lookup", query: []string{"--sequence", "1", "--session", "s1"}, mutate: replace("index.json", `"logical_sequence":1`, `"logical_sequence":99`), wantExit: app.ExitInvalid},
		{name: "index references absent ledger decision", query: []string{"--sequence", "1", "--session", "s1"}, mutate: mismatchReference, wantExit: app.ExitInvalid},
		{name: "index generation mismatch", query: []string{"--sequence", "1"}, mutate: replace("index.json", `"version":"1"`, `"version":"unexpected"`), wantExit: app.ExitInvalid},
		{name: "missing index", query: []string{"--sequence", "1"}, mutate: remove("index.json"), wantExit: app.ExitInvalid},
		{name: "metadata count mismatch", query: []string{"--sequence", "1"}, mutate: replace("metadata.json", `"decision_count":3`, `"decision_count":99`), wantExit: app.ExitInvalid},
		{name: "metadata generation mismatch", query: []string{"--sequence", "1"}, mutate: replace("metadata.json", `"version":"1"`, `"version":"unexpected"`), wantExit: app.ExitInvalid},
		{name: "missing metadata", query: []string{"--sequence", "1"}, mutate: remove("metadata.json"), wantExit: app.ExitInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := writeConfig(t, dir)
			logPath := filepath.Join(dir, "log.jsonl")
			logData := strings.Join([]string{
				appLine("b1", "s2", 1, "shore_station", `{"v":3}`),
				appLine("b1", "s1", 2, "rescue_vessel", `{"v":2}`),
				appLine("b1", "s1", 1, "satellite", `{"v":1}`),
			}, "\n") + "\n"
			if err := os.WriteFile(logPath, []byte(logData), 0o644); err != nil {
				t.Fatal(err)
			}
			evidenceDir := filepath.Join(dir, "evidence")
			var stdout, stderr bytes.Buffer
			code := app.Run([]string{
				"rebuild", "--config", cfg,
				"--timeline", filepath.Join(dir, "timeline.jsonl"),
				"--report", filepath.Join(dir, "report.json"),
				"--evidence-dir", evidenceDir,
				"--work-dir", filepath.Join(dir, "work"),
				logPath,
			}, &stdout, &stderr)
			if code != app.ExitAudit {
				t.Fatalf("rebuild exit = %d, want %d; stderr=%s", code, app.ExitAudit, stderr.String())
			}

			if tt.mutate != nil {
				tt.mutate(t, evidenceDir)
			}
			stdout.Reset()
			stderr.Reset()
			args := append([]string{"explain", "--evidence-dir", evidenceDir, "--buoy", "b1"}, tt.query...)
			code = app.Run(args, &stdout, &stderr)
			if code != tt.wantExit {
				t.Fatalf("explain exit = %d, want %d; stdout=%s stderr=%s", code, tt.wantExit, stdout.String(), stderr.String())
			}
			if tt.wantExit == app.ExitInvalid {
				if stdout.Len() != 0 {
					t.Fatalf("invalid evidence produced decision output: %s", stdout.String())
				}
				return
			}

			var sessions []string
			scanner := bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
			for scanner.Scan() {
				var entry struct {
					Group struct {
						SessionID string `json:"session_id"`
					} `json:"group"`
				}
				if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
					t.Fatalf("explain emitted invalid JSONL: %v", err)
				}
				sessions = append(sessions, entry.Group.SessionID)
			}
			if err := scanner.Err(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(sessions, tt.wantSessions) {
				t.Fatalf("sessions = %v, want %v", sessions, tt.wantSessions)
			}
		})
	}
}
