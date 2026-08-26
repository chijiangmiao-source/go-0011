package evidence

import (
	"os"
	"path/filepath"
	"sort"

	"starshipbuoy/internal/rebuild"
)

type ExplainQuery struct {
	BuoyID          string
	SessionID       string
	LogicalSequence *int64
	RawSequence     *int64
}

func Explain(evidenceDir string, query ExplainQuery) ([]rebuild.DecisionLedgerEntry, error) {
	metadata, err := ReadStoreMetadata(evidenceDir)
	if err != nil {
		return nil, err
	}
	if metadata.Version != StoreVersion || metadata.LedgerPath == "" || metadata.IndexPath == "" {
		return nil, os.ErrInvalid
	}
	index, err := ReadIndex(evidenceDir)
	if err != nil {
		return nil, err
	}
	matchingIDs := matchingDecisionIDs(index, query)
	f, err := os.Open(filepath.Join(evidenceDir, "ledger.jsonl"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := ReadLedger(f)
	if err != nil {
		return nil, err
	}
	var out []rebuild.DecisionLedgerEntry
	for _, entry := range entries {
		if !matchingIDs[entry.DecisionID] {
			continue
		}
		group := entry.Group
		if group.BuoyID != query.BuoyID {
			continue
		}
		if query.SessionID != "" && group.SessionID != query.SessionID {
			continue
		}
		if query.LogicalSequence != nil && group.LogicalSequence != *query.LogicalSequence {
			continue
		}
		if query.RawSequence != nil && group.RawSequence != *query.RawSequence {
			continue
		}
		out = append(out, entry)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Group, out[j].Group
		if a.BuoyID != b.BuoyID {
			return a.BuoyID < b.BuoyID
		}
		if a.SessionID != b.SessionID {
			return a.SessionID < b.SessionID
		}
		return a.LogicalSequence < b.LogicalSequence
	})
	return out, nil
}

func matchingDecisionIDs(index StoreIndex, query ExplainQuery) map[string]bool {
	out := map[string]bool{}
	if index.Version != StoreVersion {
		return out
	}
	for _, entry := range index.Entries {
		if entry.BuoyID != query.BuoyID {
			continue
		}
		if query.SessionID != "" && entry.SessionID != query.SessionID {
			continue
		}
		if query.LogicalSequence != nil && entry.LogicalSequence != *query.LogicalSequence {
			continue
		}
		if query.RawSequence != nil && entry.RawSequence != *query.RawSequence {
			continue
		}
		out[entry.DecisionID] = true
	}
	return out
}
