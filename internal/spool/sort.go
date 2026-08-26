package spool

import (
	"sort"

	"starshipbuoy/internal/ingest"
)

type PartitionKey struct {
	BuoyID    string
	SessionID string
}

func Partition(records []ingest.RecordEnvelope) map[PartitionKey][]ingest.RecordEnvelope {
	out := make(map[PartitionKey][]ingest.RecordEnvelope)
	for _, record := range records {
		key := PartitionKey{BuoyID: record.BuoyID, SessionID: record.SessionID}
		out[key] = append(out[key], record)
	}
	return out
}

func SortedPartitionKeys(partitions map[PartitionKey][]ingest.RecordEnvelope) []PartitionKey {
	keys := make([]PartitionKey, 0, len(partitions))
	for key := range partitions {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].BuoyID != keys[j].BuoyID {
			return keys[i].BuoyID < keys[j].BuoyID
		}
		return keys[i].SessionID < keys[j].SessionID
	})
	return keys
}
