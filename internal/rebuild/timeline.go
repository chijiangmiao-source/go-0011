package rebuild

import (
	"fmt"
	"sort"

	"starshipbuoy/internal/config"
	"starshipbuoy/internal/ingest"
)

func Build(cfg config.ConfigSet, records []ingest.RecordEnvelope) Result {
	ingest.SortEnvelopes(records, cfg.RelayRank)
	candidates := FoldDuplicates(records)
	sequenced := ExpandSequences(cfg, candidates)
	groups := GroupCandidates(cfg, sequenced)
	anchorsBySession := BuildAnchors(cfg, groups)
	report := newReport(records)
	var timeline []TimelineEntry
	var ledger []DecisionLedgerEntry
	for _, group := range groups {
		key := group.BuoyID + "\x00" + group.SessionID
		clock := CorrectClock(cfg, group, anchorsBySession[key])
		flags := mergeFlags(group.SequenceFlags, clock.Flags)
		if group.Conflict {
			flags = mergeFlags(flags, []string{"conflict"})
			report.ConflictCount++
		}
		entry := timelineFromGroup(group, clock, flags)
		timeline = append(timeline, entry)
		ledger = append(ledger, DecisionLedgerEntry{
			DecisionID:     group.DecisionID,
			Group:          group,
			ClockMethod:    clock.Method,
			ClockAnchors:   clock.Anchors,
			TimeConfidence: clock.Confidence,
			Flags:          flags,
		})
		report.SelectedBySource[group.Winner.Record.RelaySource]++
		report.TimeConfidence[clock.Confidence]++
		for _, flag := range flags {
			switch flag {
			case "wrap":
				report.WrapCount++
			case "late":
				report.LateCount++
			case "jump_exceeded":
				report.JumpCount++
			case "gap":
				report.Gaps = append(report.Gaps, GapRange{BuoyID: group.BuoyID, Session: group.SessionID, Start: group.LogicalSequence, End: group.LogicalSequence})
			}
		}
		for _, candidate := range group.Candidates {
			report.DuplicateExtraCount += candidate.DuplicateCount - 1
		}
	}
	sort.SliceStable(timeline, func(i, j int) bool {
		a, b := timeline[i], timeline[j]
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		return a.LogicalSequence < b.LogicalSequence
	})
	report.RunID = ingest.Digest("report", fmt.Sprint(report.InputRecords), fmt.Sprint(report.ValidRecords))
	return Result{Timeline: timeline, Ledger: ledger, Report: report}
}

func timelineFromGroup(group CandidateGroup, clock clockResult, flags []string) TimelineEntry {
	record := group.Winner.Record
	duplicateCount := 0
	for _, candidate := range group.Candidates {
		duplicateCount += candidate.DuplicateCount
	}
	return TimelineEntry{
		BuoyID:          record.BuoyID,
		SessionID:       record.SessionID,
		LogicalSequence: group.LogicalSequence,
		RawSequence:     record.Sequence,
		DeviceTime:      record.DeviceTime,
		ReceivedTime:    record.ReceivedTime,
		RelaySource:     record.RelaySource,
		EventType:       record.EventType,
		Payload:         record.CanonicalPayload,
		CorrectedTime:   clock.Corrected,
		TimeConfidence:  clock.Confidence,
		Flags:           flags,
		DuplicateCount:  duplicateCount,
		CandidateCount:  len(group.Candidates),
		DecisionID:      group.DecisionID,
	}
}

func newReport(records []ingest.RecordEnvelope) SummaryReport {
	report := SummaryReport{
		InputRecords:     len(records),
		ValidRecords:     len(records),
		ReceivedBySource: map[string]int{"satellite": 0, "rescue_vessel": 0, "shore_station": 0},
		SelectedBySource: map[string]int{"satellite": 0, "rescue_vessel": 0, "shore_station": 0},
		TimeConfidence:   map[string]int{"high": 0, "medium": 0, "low": 0, "untrusted": 0},
	}
	for _, record := range records {
		report.ReceivedBySource[record.RelaySource]++
	}
	return report
}
