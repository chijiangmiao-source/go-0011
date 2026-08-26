package spool

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"starshipbuoy/internal/ingest"
)

type SortOptions struct {
	WorkDir      string
	MemoryMiB    int
	MaxOpenFiles int
}

type SortStats struct {
	BlockCount      int `json:"block_count"`
	MergedRecords   int `json:"merged_records"`
	MaxFanIn        int `json:"max_fan_in"`
	RecordsPerBlock int `json:"records_per_block"`
}

func SortAndPersist(records []ingest.RecordEnvelope, rank func(string) (int, bool), opts SortOptions) ([]ingest.RecordEnvelope, []ArtifactSummary, SortStats, error) {
	if opts.WorkDir == "" {
		return nil, nil, SortStats{}, fmt.Errorf("work directory is required")
	}
	if opts.MaxOpenFiles <= 1 {
		opts.MaxOpenFiles = 2
	}
	recordsPerBlock := recordsPerMemory(opts.MemoryMiB)
	blockDir := filepath.Join(opts.WorkDir, "blocks")
	if err := os.MkdirAll(blockDir, 0o755); err != nil {
		return nil, nil, SortStats{}, err
	}
	artifacts, err := writeSortedBlocks(blockDir, records, rank, recordsPerBlock)
	if err != nil {
		return nil, nil, SortStats{}, err
	}
	merged, mergeArtifacts, err := MergeArtifacts(blockDir, artifacts, rank, opts.MaxOpenFiles)
	if err != nil {
		return nil, nil, SortStats{}, err
	}
	allArtifacts := append([]ArtifactSummary(nil), artifacts...)
	allArtifacts = append(allArtifacts, mergeArtifacts...)
	stats := SortStats{
		BlockCount:      len(artifacts),
		MergedRecords:   len(merged),
		MaxFanIn:        boundedFanIn(len(artifacts), opts.MaxOpenFiles),
		RecordsPerBlock: recordsPerBlock,
	}
	return merged, allArtifacts, stats, nil
}

func writeSortedBlocks(dir string, records []ingest.RecordEnvelope, rank func(string) (int, bool), recordsPerBlock int) ([]ArtifactSummary, error) {
	if recordsPerBlock <= 0 {
		recordsPerBlock = len(records)
	}
	var artifacts []ArtifactSummary
	for start, index := 0, 0; start < len(records); start, index = start+recordsPerBlock, index+1 {
		end := start + recordsPerBlock
		if end > len(records) {
			end = len(records)
		}
		block := append([]ingest.RecordEnvelope(nil), records[start:end]...)
		ingest.SortEnvelopes(block, rank)
		name := fmt.Sprintf("block-%06d.jsonl", index)
		artifact, err := writeBlock(filepath.Join(dir, name), block)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, artifact)
	}
	if len(records) == 0 {
		artifact, err := writeBlock(filepath.Join(dir, "block-000000.jsonl"), nil)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, artifact)
	}
	return artifacts, nil
}

func writeBlock(path string, records []ingest.RecordEnvelope) (ArtifactSummary, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return ArtifactSummary{}, err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return ArtifactSummary{}, err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	for _, record := range records {
		if err := enc.Encode(record); err != nil {
			f.Close()
			return ArtifactSummary{}, err
		}
	}
	if err := f.Close(); err != nil {
		return ArtifactSummary{}, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return ArtifactSummary{}, err
	}
	sum, err := FileSummary(path)
	if err != nil {
		return ArtifactSummary{}, err
	}
	return ArtifactSummary{Path: filepath.ToSlash(path), Count: len(records), SHA256: sum.SHA256}, nil
}

func readBlock(path string) ([]ingest.RecordEnvelope, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var records []ingest.RecordEnvelope
	for {
		var record ingest.RecordEnvelope
		if err := dec.Decode(&record); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		records = append(records, record)
	}
	return records, nil
}

func recordsPerMemory(memoryMiB int) int {
	if memoryMiB <= 0 {
		memoryMiB = 1
	}
	bytes := memoryMiB * 1024 * 1024
	perRecord := 2048
	n := bytes / perRecord
	if n < 1 {
		return 1
	}
	if n > 50000 {
		return 50000
	}
	return n
}

func boundedFanIn(blocks, maxOpenFiles int) int {
	if blocks == 0 {
		return 0
	}
	if maxOpenFiles <= 0 || maxOpenFiles > blocks {
		return blocks
	}
	return maxOpenFiles
}

func sortArtifacts(artifacts []ArtifactSummary) {
	sort.SliceStable(artifacts, func(i, j int) bool {
		return artifacts[i].Path < artifacts[j].Path
	})
}
