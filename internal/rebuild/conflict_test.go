package rebuild_test

import (
	"testing"

	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

func TestBuildFoldsCrossFileDuplicates(t *testing.T) {
	cfg := rebuildConfig()
	a := record(t, cfg, "a.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:02Z", "satellite", "sample", `{"v":1}`)
	b := record(t, cfg, "b.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:02Z", "satellite", "sample", `{"v":1.0}`)

	result := rebuild.Build(cfg, []ingest.RecordEnvelope{b, a})

	if len(result.Timeline) != 1 {
		t.Fatalf("timeline entries = %d, want 1", len(result.Timeline))
	}
	if got := result.Timeline[0].DuplicateCount; got != 2 {
		t.Fatalf("duplicate count = %d, want 2", got)
	}
	if got := result.Report.DuplicateExtraCount; got != 1 {
		t.Fatalf("duplicate extra count = %d, want 1", got)
	}
}

func TestBuildMarksPayloadConflictAndChoosesEarliestReceived(t *testing.T) {
	cfg := rebuildConfig()
	late := record(t, cfg, "late.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:04Z", "satellite", "sample", `{"v":2}`)
	early := record(t, cfg, "early.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:03Z", "shore_station", "sample", `{"v":1}`)

	result := rebuild.Build(cfg, []ingest.RecordEnvelope{late, early})

	if got := result.Timeline[0].Payload; got != `{"v":1}` {
		t.Fatalf("winner payload = %q, want earliest received payload", got)
	}
	if !hasFlag(result.Timeline[0].Flags, "conflict") {
		t.Fatalf("flags = %v, want conflict", result.Timeline[0].Flags)
	}
}

func TestBuildTieBreaksByRelayPriority(t *testing.T) {
	cfg := rebuildConfig()
	shore := record(t, cfg, "shore.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:01Z", "2026-08-26T00:00:03Z", "shore_station", "sample", `{"v":1}`)
	satellite := record(t, cfg, "sat.jsonl", 1, "b1", "s1", 1, "2026-08-26T00:00:02Z", "2026-08-26T00:00:03Z", "satellite", "sample", `{"v":1}`)

	result := rebuild.Build(cfg, []ingest.RecordEnvelope{shore, satellite})

	if got := result.Timeline[0].RelaySource; got != "satellite" {
		t.Fatalf("winner relay = %q, want satellite", got)
	}
}
