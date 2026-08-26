package evidence

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"

	"starshipbuoy/internal/ingest"
	"starshipbuoy/internal/rebuild"
)

const StoreVersion = "1"

type StoreMetadata struct {
	Version       string `json:"version"`
	LedgerPath    string `json:"ledger_path"`
	IndexPath     string `json:"index_path"`
	DecisionCount int    `json:"decision_count"`
	RunID         string `json:"run_id"`
}

type IndexEntry struct {
	DecisionID      string `json:"decision_id"`
	BuoyID          string `json:"buoy_id"`
	SessionID       string `json:"session_id"`
	LogicalSequence int64  `json:"logical_sequence"`
	RawSequence     int64  `json:"raw_sequence"`
	Bucket          string `json:"bucket"`
}

type StoreIndex struct {
	Version string       `json:"version"`
	Entries []IndexEntry `json:"entries"`
}

func WriteStoreMetadata(w io.Writer, metadata StoreMetadata) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(metadata)
}

func WriteIndex(w io.Writer, index StoreIndex) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(index)
}

func ReadStoreMetadata(evidenceDir string) (StoreMetadata, error) {
	f, err := os.Open(filepath.Join(evidenceDir, "metadata.json"))
	if err != nil {
		return StoreMetadata{}, err
	}
	defer f.Close()
	var metadata StoreMetadata
	if err := json.NewDecoder(f).Decode(&metadata); err != nil {
		return StoreMetadata{}, err
	}
	return metadata, nil
}

func ReadIndex(evidenceDir string) (StoreIndex, error) {
	f, err := os.Open(filepath.Join(evidenceDir, "index.json"))
	if err != nil {
		return StoreIndex{}, err
	}
	defer f.Close()
	var index StoreIndex
	if err := json.NewDecoder(f).Decode(&index); err != nil {
		return StoreIndex{}, err
	}
	return index, nil
}

func BuildIndex(entries []rebuild.DecisionLedgerEntry) StoreIndex {
	index := StoreIndex{Version: StoreVersion}
	for _, entry := range entries {
		group := entry.Group
		index.Entries = append(index.Entries, IndexEntry{
			DecisionID:      entry.DecisionID,
			BuoyID:          group.BuoyID,
			SessionID:       group.SessionID,
			LogicalSequence: group.LogicalSequence,
			RawSequence:     group.RawSequence,
			Bucket:          bucketName(entry.DecisionID),
		})
	}
	sort.SliceStable(index.Entries, func(i, j int) bool {
		a, b := index.Entries[i], index.Entries[j]
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		if a.LogicalSequence != b.LogicalSequence {
			return a.LogicalSequence < b.LogicalSequence
		}
		return a.DecisionID < b.DecisionID
	})
	return index
}

func BuildMetadata(result rebuild.Result) StoreMetadata {
	return StoreMetadata{
		Version:       StoreVersion,
		LedgerPath:    "ledger.jsonl",
		IndexPath:     "index.json",
		DecisionCount: len(result.Ledger),
		RunID:         result.Report.RunID,
	}
}

func bucketName(decisionID string) string {
	if len(decisionID) < 2 {
		return "bucket-00.jsonl"
	}
	return "bucket-" + decisionID[:2] + ".jsonl"
}

func decorateLedger(entries []rebuild.DecisionLedgerEntry) []rebuild.DecisionLedgerEntry {
	out := append([]rebuild.DecisionLedgerEntry(nil), entries...)
	for i := range out {
		out[i].ComparisonTrace = comparisonTrace(out[i].Group)
	}
	return out
}

func comparisonTrace(group rebuild.CandidateGroup) []rebuild.ComparisonResult {
	if len(group.Candidates) <= 1 {
		return nil
	}
	winner := group.Winner.Record
	var trace []rebuild.ComparisonResult
	for _, candidate := range group.Candidates {
		loser := candidate.Record
		if loser.ContentDigest == winner.ContentDigest {
			continue
		}
		field := firstWinningField(winner, loser)
		trace = append(trace, rebuild.ComparisonResult{Field: field, Winner: winner.ContentDigest, Loser: loser.ContentDigest})
	}
	return trace
}

func firstWinningField(winner, loser ingest.RecordEnvelope) string {
	if !winner.ReceivedTimeUTC.Equal(loser.ReceivedTimeUTC) {
		return "received_time"
	}
	if winner.RelaySource != loser.RelaySource {
		return "relay_source"
	}
	if !winner.DeviceTimeUTC.Equal(loser.DeviceTimeUTC) {
		return "device_time"
	}
	if winner.EventType != loser.EventType {
		return "event_type"
	}
	if winner.PayloadDigest != loser.PayloadDigest {
		return "payload_digest"
	}
	return "record_digest"
}
