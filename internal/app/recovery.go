package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"starshipbuoy/internal/rebuild"
	"starshipbuoy/internal/spool"
)

func rebuildParams(opts Options) map[string]string {
	return map[string]string{
		"timeline":       opts.TimelinePath,
		"report":         opts.ReportPath,
		"evidence_dir":   opts.EvidenceDir,
		"memory_mib":     fmt.Sprint(opts.MemoryMiB),
		"workers":        fmt.Sprint(opts.Workers),
		"max_open_files": fmt.Sprint(opts.MaxOpenFiles),
		"max_line_bytes": fmt.Sprint(opts.MaxLineBytes),
	}
}

func checkRecoverableManifest(workDir string, identity spool.Identity) error {
	manifest, err := spool.LoadManifest(workDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("load manifest: %w", err)
	}
	if !spool.SameIdentity(manifest, identity) {
		return fmt.Errorf("work directory contains a manifest for different inputs or result parameters")
	}
	if spool.ManifestComplete(manifest, "merge") {
		if err := spool.VerifyArtifacts(manifest.Artifacts); err != nil {
			return fmt.Errorf("completed manifest cannot be reused: %w", err)
		}
	}
	return nil
}

func saveFoundationManifest(opts Options, identity spool.Identity, artifacts []spool.ArtifactSummary, stats spool.SortStats, result rebuild.Result) error {
	manifest := spool.NewManifest(identity.ConfigSHA256, identity.Inputs, identity.Parameters)
	spool.MarkComplete(&manifest, "ingest")
	spool.MarkComplete(&manifest, "merge")
	manifest.Artifacts = append(manifest.Artifacts, artifacts...)
	for _, artifact := range outputArtifacts(opts, result) {
		manifest.Artifacts = append(manifest.Artifacts, artifact)
	}
	if summary, err := marshalManifestSummary(stats, result); err == nil {
		manifest.Stats = map[string]string{"sort": summary}
	}
	spool.MarkComplete(&manifest, "evidence")
	return spool.SaveManifest(opts.WorkDir, manifest)
}

func outputArtifacts(opts Options, result rebuild.Result) []spool.ArtifactSummary {
	items := []struct {
		path  string
		count int
	}{
		{opts.TimelinePath, len(result.Timeline)},
		{opts.ReportPath, 1},
		{filepath.Join(opts.EvidenceDir, "ledger.jsonl"), len(result.Ledger)},
		{filepath.Join(opts.EvidenceDir, "index.json"), len(result.Ledger)},
		{filepath.Join(opts.EvidenceDir, "metadata.json"), 1},
	}
	var artifacts []spool.ArtifactSummary
	for _, item := range items {
		summary, err := spool.FileSummary(item.path)
		if err != nil {
			continue
		}
		artifacts = append(artifacts, spool.ArtifactSummary{Path: filepath.ToSlash(item.path), Count: item.count, SHA256: summary.SHA256})
	}
	return artifacts
}

func marshalManifestSummary(stats spool.SortStats, result rebuild.Result) (string, error) {
	data, err := json.Marshal(struct {
		Blocks     int `json:"blocks"`
		FanIn      int `json:"fan_in"`
		Decisions  int `json:"decisions"`
		Timeline   int `json:"timeline"`
		PerBlock   int `json:"per_block"`
		MergeCount int `json:"merge_count"`
	}{
		Blocks:     stats.BlockCount,
		FanIn:      stats.MaxFanIn,
		Decisions:  len(result.Ledger),
		Timeline:   len(result.Timeline),
		PerBlock:   stats.RecordsPerBlock,
		MergeCount: stats.MergedRecords,
	})
	if err != nil {
		return "", err
	}
	return string(data), nil
}
