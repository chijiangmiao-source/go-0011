package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"starshipbuoy/internal/app"
)

func TestValidateExitCodesForAuditAndFatalInputs(t *testing.T) {
	dir := t.TempDir()
	cfg := writeConfig(t, dir)
	log := filepath.Join(dir, "log.jsonl")
	content := "{bad json}\n" + appLine("b1", "s1", 1, "satellite", `{"v":1}`) + "\n"
	if err := os.WriteFile(log, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := app.Run([]string{"validate", "--config", cfg, log}, &stdout, &stderr)
	if code != app.ExitAudit {
		t.Fatalf("exit = %d, want audit; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"line":1`) {
		t.Fatalf("stdout = %s, want line 1 issue", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = app.Run([]string{"validate", "--config", cfg, filepath.Join(dir, "missing.jsonl")}, &stdout, &stderr)
	if code != app.ExitInvalid {
		t.Fatalf("exit = %d, want invalid for unreadable input", code)
	}
}

func TestRebuildAndExplainKeepBuoySessionsIsolated(t *testing.T) {
	dir := t.TempDir()
	cfg := writeConfig(t, dir)
	log := filepath.Join(dir, "log.jsonl")
	lines := strings.Join([]string{
		appLine("b1", "s1", 1, "satellite", `{"v":1}`),
		appLine("b2", "s1", 1, "shore_station", `{"v":2}`),
		appLine("b1", "s2", 1, "rescue_vessel", `{"v":3}`),
	}, "\n") + "\n"
	if err := os.WriteFile(log, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	timeline := filepath.Join(dir, "timeline.jsonl")
	report := filepath.Join(dir, "report.json")
	evidenceDir := filepath.Join(dir, "evidence")
	work := filepath.Join(dir, "work")

	var stdout, stderr bytes.Buffer
	code := app.Run([]string{"rebuild", "--config", cfg, "--timeline", timeline, "--report", report, "--evidence-dir", evidenceDir, "--work-dir", work, log}, &stdout, &stderr)
	if code != app.ExitAudit {
		t.Fatalf("rebuild exit = %d, want audit from missing sync anchors; stderr=%s", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = app.Run([]string{"explain", "--evidence-dir", evidenceDir, "--buoy", "b1", "--sequence", "1"}, &stdout, &stderr)
	if code != app.ExitOK {
		t.Fatalf("explain exit = %d, stderr=%s", code, stderr.String())
	}
	if got := bytes.Count(stdout.Bytes(), []byte{'\n'}); got != 2 {
		t.Fatalf("explain output lines = %d, want two b1 sessions; output=%s", got, stdout.String())
	}
}

func writeConfig(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "config.json")
	data := `{
		"schema_version":1,
		"relay_priority":["satellite","rescue_vessel","shore_station"],
		"buoys":[
			{"id":"b1","sequence_modulus":8,"max_forward_jump":3,"reorder_window":1,"allowed_drift_ppm":20,"max_anchor_distance":10000000000,"max_anchor_gap":60000000000,"max_sync_uncertainty_ns":1000},
			{"id":"b2","sequence_modulus":8,"max_forward_jump":3,"reorder_window":1,"allowed_drift_ppm":20,"max_anchor_distance":10000000000,"max_anchor_gap":60000000000,"max_sync_uncertainty_ns":1000}
		]
	}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func appLine(buoy, session string, sequence int, relay, payload string) string {
	return `{"buoy_id":"` + buoy + `","session_id":"` + session + `","sequence":` +
		strconv.Itoa(sequence) + `,"device_time":"2026-08-26T00:00:01Z","received_time":"2026-08-26T00:00:02Z","relay_source":"` +
		relay + `","event_type":"sample","payload":` + payload + `}`
}
