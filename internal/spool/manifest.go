package spool

import "starshipbuoy/internal/ingest"

type StageStatus string

const (
	StagePending  StageStatus = "pending"
	StageComplete StageStatus = "complete"
)

type RunManifest struct {
	FormatVersion string                 `json:"format_version"`
	Algorithm     string                 `json:"algorithm"`
	ConfigSHA256  string                 `json:"config_sha256"`
	Inputs        []InputSummary         `json:"inputs"`
	Parameters    map[string]string      `json:"parameters"`
	Stages        map[string]StageStatus `json:"stages"`
	Artifacts     []ArtifactSummary      `json:"artifacts"`
	Stats         map[string]string      `json:"stats,omitempty"`
}

type InputSummary struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type ArtifactSummary struct {
	Path   string `json:"path"`
	Count  int    `json:"count"`
	SHA256 string `json:"sha256"`
}

func NewManifest(configDigest string, inputs []InputSummary, params map[string]string) RunManifest {
	return RunManifest{
		FormatVersion: "1",
		Algorithm:     "foundation",
		ConfigSHA256:  configDigest,
		Inputs:        inputs,
		Parameters:    params,
		Stages:        map[string]StageStatus{"ingest": StagePending, "merge": StagePending, "evidence": StagePending},
	}
}

func MarkComplete(m *RunManifest, stage string) {
	m.Stages[stage] = StageComplete
}

func StableRecords(records []ingest.RecordEnvelope, rank func(string) (int, bool)) []ingest.RecordEnvelope {
	out := append([]ingest.RecordEnvelope(nil), records...)
	ingest.SortEnvelopes(out, rank)
	return out
}
