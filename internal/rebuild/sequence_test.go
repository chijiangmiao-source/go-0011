package rebuild_test

import (
	"testing"

	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

func TestBuildContinuousSequencesHaveNoSequenceFlags(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:00Z", "2026-08-26T00:00:00Z", "satellite", "sample", `{"v":0}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:01Z", "satellite", "sample", `{"v":1}`),
	})

	for _, entry := range result.Timeline {
		if hasFlag(entry.Flags, "gap") || hasFlag(entry.Flags, "late") || hasFlag(entry.Flags, "jump_exceeded") || hasFlag(entry.Flags, "wrap") {
			t.Fatalf("flags = %v, want no sequence anomaly flags", entry.Flags)
		}
	}
}

func TestBuildWrapsModulusEndToZero(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 7, "2026-08-26T00:00:07Z", "2026-08-26T00:00:07Z", "satellite", "sample", `{"v":7}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 0, "2026-08-26T00:00:08Z", "2026-08-26T00:00:08Z", "satellite", "sample", `{"v":0}`),
	})

	if got := result.Timeline[1].LogicalSequence; got != 8 {
		t.Fatalf("logical sequence = %d, want 8", got)
	}
	if !hasFlag(result.Timeline[1].Flags, "wrap") {
		t.Fatalf("flags = %v, want wrap", result.Timeline[1].Flags)
	}
}

func TestBuildFlagsGapAndJumpExceeded(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 0, "2026-08-26T00:00:00Z", "2026-08-26T00:00:00Z", "satellite", "sample", `{"v":0}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 5, "2026-08-26T00:00:05Z", "2026-08-26T00:00:05Z", "satellite", "sample", `{"v":5}`),
	})

	if !hasFlag(result.Timeline[1].Flags, "gap") || !hasFlag(result.Timeline[1].Flags, "jump_exceeded") {
		t.Fatalf("flags = %v, want gap and jump_exceeded", result.Timeline[1].Flags)
	}
}

func TestBuildFlagsLateWithoutRetreatingHighWater(t *testing.T) {
	cfg := rebuildConfig()
	result := rebuild.Build(cfg, []ingest.RecordEnvelope{
		record(t, cfg, "a.jsonl", 1, "b1", "s1", 4, "2026-08-26T00:00:04Z", "2026-08-26T00:00:04Z", "satellite", "sample", `{"v":4}`),
		record(t, cfg, "a.jsonl", 2, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:05Z", "satellite", "sample", `{"v":1}`),
		record(t, cfg, "a.jsonl", 3, "b1", "s1", 5, "2026-08-26T00:00:05Z", "2026-08-26T00:00:06Z", "satellite", "sample", `{"v":5}`),
	})

	if !hasFlag(result.Timeline[0].Flags, "late") {
		t.Fatalf("late entry flags = %v, want late", result.Timeline[0].Flags)
	}
	if got := result.Timeline[2].LogicalSequence; got != 5 {
		t.Fatalf("final logical sequence = %d, want high water to continue at 5", got)
	}
}
