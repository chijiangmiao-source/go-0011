package rebuild_test

import (
	"strconv"
	"strings"
	"testing"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

func TestBuildInterpolatesBetweenTwoSyncAnchors(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:00Z", "2026-08-26T00:00:00Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:10Z","uncertainty_ns":10}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:05Z", "2026-08-26T00:00:05Z", "satellite", "sample", `{"v":1}`),
		record(t, cfg, "a.jsonl", 3, "b1", "s1", 2, "2026-08-26T00:00:10Z", "2026-08-26T00:00:10Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:20Z","uncertainty_ns":10}`),
	})

	if got := result.Timeline[1].CorrectedTime; got == nil || *got != "2026-08-26T00:00:15Z" {
		t.Fatalf("corrected time = %v, want 2026-08-26T00:00:15Z", got)
	}
	if got := result.Timeline[1].TimeConfidence; got != "high" {
		t.Fatalf("confidence = %q, want high", got)
	}
}

func TestBuildMarksMissingSyncUntrusted(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:01Z", "satellite", "sample", `{"v":1}`),
	})

	if result.Timeline[0].CorrectedTime != nil {
		t.Fatalf("corrected time = %v, want nil", *result.Timeline[0].CorrectedTime)
	}
	if got := result.Timeline[0].TimeConfidence; got != "untrusted" {
		t.Fatalf("confidence = %q, want untrusted", got)
	}
}

func TestBuildMarksDriftExceededLow(t *testing.T) {
	cfg := rebuildConfig()
	cfg.Buoys[0].AllowedDriftPPM = 1
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:00Z", "2026-08-26T00:00:00Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:00Z","uncertainty_ns":10}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:05Z", "2026-08-26T00:00:05Z", "satellite", "sample", `{"v":1}`),
		record(t, cfg, "a.jsonl", 3, "b1", "s1", 2, "2026-08-26T00:00:10Z", "2026-08-26T00:00:10Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:11Z","uncertainty_ns":10}`),
	})

	if got := result.Timeline[1].TimeConfidence; got != "low" {
		t.Fatalf("confidence = %q, want low", got)
	}
	if !hasFlag(result.Timeline[1].Flags, "drift_exceeded") {
		t.Fatalf("flags = %v, want drift_exceeded", result.Timeline[1].Flags)
	}
}

func TestBuildConstantExtrapolationWithinAnchorDistance(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:00Z", "2026-08-26T00:00:00Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:10Z","uncertainty_ns":10}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:05Z", "2026-08-26T00:00:05Z", "satellite", "sample", `{"v":1}`),
	})

	if got := result.Timeline[1].TimeConfidence; got != "medium" {
		t.Fatalf("confidence = %q, want medium", got)
	}
	if got := result.Timeline[1].CorrectedTime; got == nil || !strings.HasSuffix(*got, "15Z") {
		t.Fatalf("corrected time = %v, want constant offset", got)
	}
}

func rebuildConfig() config.ConfigSet {
	cfg := config.ConfigSet{
		SchemaVersion: 1,
		RelayPriority: []string{"satellite", "rescue_vessel", "shore_station"},
		Buoys: []config.BuoyConfig{{
			ID:                   "b1",
			SequenceModulus:      8,
			MaxForwardJump:       3,
			ReorderWindow:        1,
			AllowedDriftPPM:      200000,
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

func record(t *testing.T, cfg config.ConfigSet, file string, line int, buoy, session string, seq int64, device, received, relay, event, payload string) ingest.RecordEnvelope {
	t.Helper()
	input := `{"buoy_id":"` + buoy + `","session_id":"` + session + `","sequence":` +
		strconv.FormatInt(seq, 10) + `,"device_time":"` + device + `","received_time":"` + received +
		`","relay_source":"` + relay + `","event_type":"` + event + `","payload":` + payload + `}`
	records, issues, err := ingest.DecodeReader(cfg, file, strings.NewReader(input+"\n"), 4096)
	if err != nil {
		t.Fatalf("decode record: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("issues: %+v", issues)
	}
	return records[0]
}

func hasFlag(flags []string, want string) bool {
	for _, flag := range flags {
		if flag == want {
			return true
		}
	}
	return false
}
