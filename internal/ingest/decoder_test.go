package ingest_test

import (
	"strconv"
	"strings"
	"testing"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

func TestDecodeReaderNormalizesUTCAndPayload(t *testing.T) {
	cfg := testConfig()
	line := `{"buoy_id":"b1","session_id":"s1","sequence":2,"device_time":"2026-08-26T01:02:03.000000004+08:00","received_time":"2026-08-26T01:02:04+08:00","relay_source":"satellite","event_type":"sample","payload":{"z":1.0,"a":-0}}`

	records, issues, err := ingest.DecodeReader(cfg, "log.jsonl", strings.NewReader(line+"\n"), 1024)
	if err != nil {
		t.Fatalf("decode reader: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("issues = %+v, want none", issues)
	}
	if got := records[0].DeviceTime; got != "2026-08-25T17:02:03.000000004Z" {
		t.Fatalf("device time = %q", got)
	}
	if got := records[0].CanonicalPayload; got != `{"a":0,"z":1}` {
		t.Fatalf("canonical payload = %q", got)
	}
}

func TestDecodeReaderReportsBadLineAndContinues(t *testing.T) {
	cfg := testConfig()
	input := "{bad json}\n" + validLine("b1", "s1", 1, "satellite", `{"ok":true}`) + "\n"

	records, issues, err := ingest.DecodeReader(cfg, "relay.jsonl", strings.NewReader(input), 1024)
	if err != nil {
		t.Fatalf("decode reader: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %d, want 1", len(records))
	}
	if len(issues) != 1 || issues[0].Code != "malformed_json" || issues[0].Line != 1 {
		t.Fatalf("issues = %+v, want malformed_json at line 1", issues)
	}
}

func TestDecodeReaderStableValidationIssueCodes(t *testing.T) {
	cfg := testConfig()
	input := strings.Join([]string{
		validLine("b1", "s1", 10, "satellite", `{"ok":true}`),
		validLine("b1", "s1", 1, "bad", `{"ok":true}`),
		`{"buoy_id":"b1","session_id":"s1","sequence":1,"device_time":"not-time","received_time":"2026-08-26T00:00:02Z","relay_source":"satellite","event_type":"sample","payload":{}}`,
	}, "\n")

	_, issues, err := ingest.DecodeReader(cfg, "relay.jsonl", strings.NewReader(input), 2048)
	if err != nil {
		t.Fatalf("decode reader: %v", err)
	}
	codes := []string{issues[0].Code, issues[1].Code, issues[2].Code}
	want := []string{"sequence_out_of_range", "invalid_relay_source", "invalid_device_time"}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("codes = %v, want %v", codes, want)
		}
	}
}

func TestCanonicalJSONEquivalentNumbersAndObjectOrderDigestTheSame(t *testing.T) {
	a, err := ingest.CanonicalJSON([]byte(`{"b":1.0,"a":[-0,2.5000]}`))
	if err != nil {
		t.Fatalf("canonical a: %v", err)
	}
	b, err := ingest.CanonicalJSON([]byte(`{"a":[0,2.5],"b":1}`))
	if err != nil {
		t.Fatalf("canonical b: %v", err)
	}
	if a != b {
		t.Fatalf("canonical JSON differs: %q != %q", a, b)
	}
	if ingest.Digest(a) != ingest.Digest(b) {
		t.Fatal("equivalent canonical payloads should digest identically")
	}
}

func testConfig() config.ConfigSet {
	cfg := config.ConfigSet{
		SchemaVersion: 1,
		RelayPriority: []string{"satellite", "rescue_vessel", "shore_station"},
		Buoys: []config.BuoyConfig{{
			ID:                   "b1",
			SequenceModulus:      10,
			MaxForwardJump:       3,
			ReorderWindow:        1,
			AllowedDriftPPM:      20,
			MaxAnchorDistanceNS:  int64(10 * 1e9),
			MaxAnchorGapNS:       int64(60 * 1e9),
			MaxSyncUncertaintyNS: 1000,
		}},
	}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	return cfg
}

func validLine(buoy, session string, sequence int, relay, payload string) string {
	return `{"buoy_id":"` + buoy + `","session_id":"` + session + `","sequence":` +
		strconv.Itoa(sequence) + `,"device_time":"2026-08-26T00:00:01Z","received_time":"2026-08-26T00:00:02Z","relay_source":"` +
		relay + `","event_type":"sample","payload":` + payload + `}`
}
