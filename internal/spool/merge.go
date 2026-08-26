package spool

import (
	"container/heap"
	"fmt"
	"path/filepath"

	"starshipbuoy/internal/ingest"
)

type mergeCursor struct {
	records []ingest.RecordEnvelope
	index   int
	block   int
}

type recordHeap struct {
	cursors []mergeCursor
	rank    func(string) (int, bool)
}

func MergeArtifacts(blockDir string, artifacts []ArtifactSummary, rank func(string) (int, bool), maxOpenFiles int) ([]ingest.RecordEnvelope, []ArtifactSummary, error) {
	if len(artifacts) == 0 {
		return nil, nil, nil
	}
	sortArtifacts(artifacts)
	current := append([]ArtifactSummary(nil), artifacts...)
	var mergeArtifacts []ArtifactSummary
	round := 0
	for len(current) > 1 {
		fanIn := boundedFanIn(len(current), maxOpenFiles)
		var next []ArtifactSummary
		for start, group := 0, 0; start < len(current); start, group = start+fanIn, group+1 {
			end := start + fanIn
			if end > len(current) {
				end = len(current)
			}
			merged, err := mergeGroup(current[start:end], rank)
			if err != nil {
				return nil, nil, err
			}
			name := fmt.Sprintf("merge-%02d-%06d.jsonl", round, group)
			artifact, err := writeBlock(filepath.Join(blockDir, name), merged)
			if err != nil {
				return nil, nil, err
			}
			next = append(next, artifact)
			mergeArtifacts = append(mergeArtifacts, artifact)
		}
		current = next
		round++
	}
	records, err := readBlock(filepath.FromSlash(current[0].Path))
	if err != nil {
		return nil, nil, err
	}
	return records, mergeArtifacts, nil
}

func mergeGroup(artifacts []ArtifactSummary, rank func(string) (int, bool)) ([]ingest.RecordEnvelope, error) {
	h := &recordHeap{rank: rank}
	for i, artifact := range artifacts {
		records, err := readBlock(filepath.FromSlash(artifact.Path))
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			continue
		}
		h.cursors = append(h.cursors, mergeCursor{records: records, block: i})
	}
	heap.Init(h)
	var out []ingest.RecordEnvelope
	for h.Len() > 0 {
		cursor := heap.Pop(h).(mergeCursor)
		out = append(out, cursor.records[cursor.index])
		cursor.index++
		if cursor.index < len(cursor.records) {
			heap.Push(h, cursor)
		}
	}
	return out, nil
}

func (h recordHeap) Len() int {
	return len(h.cursors)
}

func (h recordHeap) Less(i, j int) bool {
	a := h.cursors[i]
	b := h.cursors[j]
	cmp := compareEnvelope(a.records[a.index], b.records[b.index], h.rank)
	if cmp != 0 {
		return cmp < 0
	}
	if a.block != b.block {
		return a.block < b.block
	}
	return a.index < b.index
}

func (h recordHeap) Swap(i, j int) {
	h.cursors[i], h.cursors[j] = h.cursors[j], h.cursors[i]
}

func (h *recordHeap) Push(x any) {
	h.cursors = append(h.cursors, x.(mergeCursor))
}

func (h *recordHeap) Pop() any {
	old := h.cursors
	n := len(old)
	item := old[n-1]
	h.cursors = old[:n-1]
	return item
}

func compareEnvelope(a, b ingest.RecordEnvelope, rank func(string) (int, bool)) int {
	if a.BuoyID != b.BuoyID {
		return compareString(a.BuoyID, b.BuoyID)
	}
	if a.SessionID != b.SessionID {
		return compareString(a.SessionID, b.SessionID)
	}
	if !a.ReceivedTimeUTC.Equal(b.ReceivedTimeUTC) {
		if a.ReceivedTimeUTC.Before(b.ReceivedTimeUTC) {
			return -1
		}
		return 1
	}
	ar, _ := rank(a.RelaySource)
	br, _ := rank(b.RelaySource)
	if ar != br {
		if ar < br {
			return -1
		}
		return 1
	}
	if !a.DeviceTimeUTC.Equal(b.DeviceTimeUTC) {
		if a.DeviceTimeUTC.Before(b.DeviceTimeUTC) {
			return -1
		}
		return 1
	}
	if a.Sequence != b.Sequence {
		if a.Sequence < b.Sequence {
			return -1
		}
		return 1
	}
	if a.EventType != b.EventType {
		return compareString(a.EventType, b.EventType)
	}
	if a.PayloadDigest != b.PayloadDigest {
		return compareString(a.PayloadDigest, b.PayloadDigest)
	}
	return compareString(a.ContentDigest, b.ContentDigest)
}

func compareString(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
