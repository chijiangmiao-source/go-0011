package rebuild_test

import (
	"testing"

	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

func TestModel_SessionSequenceStateIsolation(t *testing.T) {
	tests := []struct {
		name      string
		sequences []int64
	}{
		{name: "prior session wrapped", sequences: []int64{7, 0}},
		{name: "prior session received a late record", sequences: []int64{7, 3}},
		{name: "prior session jumped forward", sequences: []int64{0, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := rebuildConfig()
			records := make([]ingest.RecordEnvelope, 0, len(tt.sequences)+1)
			for i, sequence := range tt.sequences {
				records = append(records, record(t, cfg, "s1.jsonl", i+1, "b1", "s1", sequence,
					"2026-08-26T00:00:00Z", "2026-08-26T00:00:0"+string(rune('1'+i))+"Z",
					"satellite", "sample", `{"session":"s1"}`))
			}
			records = append(records, record(t, cfg, "s2.jsonl", 1, "b1", "s2", 0,
				"2026-08-26T00:01:00Z", "2026-08-26T00:01:00Z",
				"satellite", "sample", `{"session":"s2"}`))

			result := rebuild.Build(cfg, records)
			var got *rebuild.TimelineEntry
			for i := range result.Timeline {
				if result.Timeline[i].SessionID == "s2" {
					got = &result.Timeline[i]
					break
				}
			}
			if got == nil {
				t.Fatal("new session s2 is missing from the timeline")
			}
			if got.LogicalSequence != 0 {
				t.Errorf("s2 first logical sequence = %d, want its raw sequence 0", got.LogicalSequence)
			}
			for _, flag := range []string{"wrap", "gap", "jump_exceeded", "late"} {
				if hasFlag(got.Flags, flag) {
					t.Errorf("s2 first record flags = %v, want no inherited %q flag", got.Flags, flag)
				}
			}
		})
	}
}
