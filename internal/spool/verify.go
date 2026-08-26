package spool

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Identity struct {
	ConfigSHA256 string
	Inputs       []InputSummary
	Parameters   map[string]string
}

func InputSummaries(paths []string) ([]InputSummary, error) {
	out := make([]InputSummary, 0, len(paths))
	for _, path := range paths {
		summary, err := FileSummary(path)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return filepath.ToSlash(out[i].Path) < filepath.ToSlash(out[j].Path)
	})
	return out, nil
}

func SameIdentity(manifest RunManifest, identity Identity) bool {
	if manifest.ConfigSHA256 != identity.ConfigSHA256 {
		return false
	}
	if !sameInputs(manifest.Inputs, identity.Inputs) {
		return false
	}
	return sameParameters(manifest.Parameters, identity.Parameters)
}

func VerifyArtifacts(artifacts []ArtifactSummary) error {
	for _, artifact := range artifacts {
		summary, err := FileSummary(filepath.FromSlash(artifact.Path))
		if err != nil {
			return fmt.Errorf("verify artifact %s: %w", artifact.Path, err)
		}
		if summary.SHA256 != artifact.SHA256 {
			return fmt.Errorf("verify artifact %s: checksum mismatch", artifact.Path)
		}
	}
	return nil
}

func ManifestComplete(manifest RunManifest, stages ...string) bool {
	for _, stage := range stages {
		if manifest.Stages[stage] != StageComplete {
			return false
		}
	}
	return true
}

func WriteRecoveryMarker(workDir, stage string) error {
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(map[string]string{"stage": stage})
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(workDir, "recovery-marker.json"), append(data, '\n'), 0o644)
}

func sameInputs(a, b []InputSummary) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if filepath.ToSlash(a[i].Path) != filepath.ToSlash(b[i].Path) || a[i].Size != b[i].Size || a[i].SHA256 != b[i].SHA256 {
			return false
		}
	}
	return true
}

func sameParameters(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, av := range a {
		if b[key] != av {
			return false
		}
	}
	return true
}
