package rebuild_test

import (
	"testing"

	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

func TestModel_InvalidAnchorDoesNotAdvanceDeviceTime(t *testing.T) {
	tests := []struct {
		name           string
		invalidPayload string
		invalidReason  string
	}{
		{
			name:           "uncertainty exceeded",
			invalidPayload: `{"reference_time":"2026-08-26T00:00:15Z","uncertainty_ns":1001}`,
			invalidReason:  "uncertainty_exceeded",
		},
		{
			name:           "invalid reference time",
			invalidPayload: `{"reference_time":"not-a-time","uncertainty_ns":10}`,
			invalidReason:  "invalid_reference_time",
		},
		{
			name:           "invalid sync payload",
			invalidPayload: `"not-an-object"`,
			invalidReason:  "invalid_sync_payload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := rebuildConfig()
			records := []ingest.RecordEnvelope{
				record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:10Z", "2026-08-26T00:00:10Z", "satellite", "time_sync", tt.invalidPayload),
				record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:09Z", "2026-08-26T00:00:11Z", "satellite", "time_sync", `{"reference_time":"2026-08-26T00:00:14Z","uncertainty_ns":10}`),
				record(t, cfg, "a.jsonl", 3, "b1", "s1", 2, "2026-08-26T00:00:11Z", "2026-08-26T00:00:12Z", "satellite", "sample", `{"v":1}`),
			}

			result := rebuild.Build(cfg, append([]ingest.RecordEnvelope(nil), records...))
			sample := result.Timeline[2]
			if sample.CorrectedTime == nil || *sample.CorrectedTime != "2026-08-26T00:00:16Z" {
				t.Errorf("sample corrected time = %v, want 2026-08-26T00:00:16Z", sample.CorrectedTime)
			}
			if sample.TimeConfidence != "medium" {
				t.Errorf("sample confidence = %q, want medium", sample.TimeConfidence)
			}

			groups := []rebuild.CandidateGroup{
				{BuoyID: "b1", SessionID: "s1", LogicalSequence: 0, Winner: rebuild.Candidate{Record: records[0]}},
				{BuoyID: "b1", SessionID: "s1", LogicalSequence: 1, Winner: rebuild.Candidate{Record: records[1]}},
			}
			anchors := rebuild.BuildAnchors(cfg, groups)["b1\x00s1"]
			if len(anchors) != 2 {
				t.Fatalf("anchor count = %d, want 2", len(anchors))
			}
			if anchors[1].Reason != tt.invalidReason {
				t.Errorf("invalid anchor reason = %q, want %q", anchors[1].Reason, tt.invalidReason)
			}
			if !anchors[0].Valid {
				t.Errorf("later valid anchor rejected: reason = %q", anchors[0].Reason)
			}
		})
	}
}
