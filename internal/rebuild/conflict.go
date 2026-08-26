package rebuild

import (
	"fmt"
	"sort"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

func GroupCandidates(cfg config.ConfigSet, sequenced []sequencedCandidate) []CandidateGroup {
	grouped := make(map[string]*CandidateGroup)
	for _, item := range sequenced {
		key := fmt.Sprintf("%s\x00%s\x00%d", item.Record.BuoyID, item.Record.SessionID, item.LogicalSequence)
		group := grouped[key]
		if group == nil {
			group = &CandidateGroup{
				BuoyID:          item.Record.BuoyID,
				SessionID:       item.Record.SessionID,
				RawSequence:     item.Record.Sequence,
				LogicalSequence: item.LogicalSequence,
				SequenceFlags:   append([]string(nil), item.Flags...),
			}
			grouped[key] = group
		}
		group.Candidates = append(group.Candidates, item.Candidate)
		group.SequenceFlags = mergeFlags(group.SequenceFlags, item.Flags)
	}
	out := make([]CandidateGroup, 0, len(grouped))
	for _, group := range grouped {
		chooseWinner(cfg, group)
		out = append(out, *group)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		return a.LogicalSequence < b.LogicalSequence
	})
	return out
}

func chooseWinner(cfg config.ConfigSet, group *CandidateGroup) {
	sort.SliceStable(group.Candidates, func(i, j int) bool {
		return compareRecord(group.Candidates[i].Record, group.Candidates[j].Record, cfg) < 0
	})
	group.Winner = group.Candidates[0]
	group.RawSequence = group.Winner.Record.Sequence
	group.ComparisonTuple = comparisonTuple(group.Winner.Record, cfg)
	contents := map[string]bool{}
	for _, candidate := range group.Candidates {
		contents[candidate.Record.EventType+"\x00"+candidate.Record.CanonicalPayload] = true
	}
	group.Conflict = len(contents) > 1
	group.DecisionID = ingest.Digest(group.BuoyID, group.SessionID, fmt.Sprint(group.LogicalSequence), group.Winner.Record.ContentDigest)
}

func comparisonTuple(record ingest.RecordEnvelope, cfg config.ConfigSet) []string {
	rank, _ := cfg.RelayRank(record.RelaySource)
	return []string{
		record.ReceivedTime,
		fmt.Sprint(rank),
		record.DeviceTime,
		record.EventType,
		record.PayloadDigest,
		record.ContentDigest,
	}
}

func mergeFlags(base, next []string) []string {
	seen := make(map[string]bool, len(base)+len(next))
	for _, flag := range base {
		seen[flag] = true
	}
	for _, flag := range next {
		seen[flag] = true
	}
	order := []string{"wrap", "gap", "jump_exceeded", "late", "conflict", "extrapolated", "drift_exceeded", "anchor_gap_exceeded", "no_valid_anchor"}
	var out []string
	for _, flag := range order {
		if seen[flag] {
			out = append(out, flag)
		}
	}
	return out
}
