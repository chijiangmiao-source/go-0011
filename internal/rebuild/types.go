package rebuild

import (
	"time"

	"starshipbuoy/internal/ingest"
)

type Candidate struct {
	Record         ingest.RecordEnvelope `json:"record"`
	Origins        []ingest.Origin       `json:"origins"`
	DuplicateCount int                   `json:"duplicate_count"`
}

type CandidateGroup struct {
	BuoyID          string      `json:"buoy_id"`
	SessionID       string      `json:"session_id"`
	RawSequence     int64       `json:"raw_sequence"`
	LogicalSequence int64       `json:"logical_sequence"`
	Candidates      []Candidate `json:"candidates"`
	Winner          Candidate   `json:"winner"`
	Conflict        bool        `json:"conflict"`
	ComparisonTuple []string    `json:"comparison_tuple"`
	SequenceFlags   []string    `json:"sequence_flags"`
	DecisionID      string      `json:"decision_id"`
}

type ClockAnchor struct {
	LogicalSequence int64         `json:"logical_sequence"`
	DeviceTime      time.Time     `json:"device_time"`
	ReferenceTime   time.Time     `json:"reference_time"`
	Offset          time.Duration `json:"offset"`
	UncertaintyNS   int64         `json:"uncertainty_ns"`
	Valid           bool          `json:"valid"`
	Reason          string        `json:"reason,omitempty"`
}

type TimelineEntry struct {
	BuoyID          string   `json:"buoy_id"`
	SessionID       string   `json:"session_id"`
	LogicalSequence int64    `json:"logical_sequence"`
	RawSequence     int64    `json:"raw_sequence"`
	DeviceTime      string   `json:"device_time"`
	ReceivedTime    string   `json:"received_time"`
	RelaySource     string   `json:"relay_source"`
	EventType       string   `json:"event_type"`
	Payload         string   `json:"payload"`
	CorrectedTime   *string  `json:"corrected_time"`
	TimeConfidence  string   `json:"time_confidence"`
	Flags           []string `json:"flags"`
	DuplicateCount  int      `json:"duplicate_count"`
	CandidateCount  int      `json:"candidate_count"`
	DecisionID      string   `json:"decision_id"`
}

type DecisionLedgerEntry struct {
	DecisionID      string             `json:"decision_id"`
	Group           CandidateGroup     `json:"group"`
	ClockMethod     string             `json:"clock_method"`
	ClockAnchors    []int64            `json:"clock_anchors"`
	TimeConfidence  string             `json:"time_confidence"`
	Flags           []string           `json:"flags"`
	ComparisonTrace []ComparisonResult `json:"comparison_trace"`
}

type ComparisonResult struct {
	Field  string `json:"field"`
	Winner string `json:"winner"`
	Loser  string `json:"loser"`
}

type GapRange struct {
	BuoyID  string `json:"buoy_id"`
	Session string `json:"session_id"`
	Start   int64  `json:"start"`
	End     int64  `json:"end"`
}

type SummaryReport struct {
	RunID               string         `json:"run_id"`
	InputRecords        int            `json:"input_records"`
	ValidRecords        int            `json:"valid_records"`
	ReceivedBySource    map[string]int `json:"received_by_source"`
	SelectedBySource    map[string]int `json:"selected_by_source"`
	DuplicateExtraCount int            `json:"duplicate_extra_count"`
	ConflictCount       int            `json:"conflict_count"`
	WrapCount           int            `json:"wrap_count"`
	LateCount           int            `json:"late_count"`
	JumpCount           int            `json:"jump_count"`
	Gaps                []GapRange     `json:"gaps"`
	TimeConfidence      map[string]int `json:"time_confidence"`
}

type Result struct {
	Timeline []TimelineEntry
	Ledger   []DecisionLedgerEntry
	Report   SummaryReport
}
