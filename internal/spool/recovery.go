package spool

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

func SaveManifest(workDir string, manifest RunManifest) error {
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(filepath.Join(workDir, "manifest.json"), data, 0o644)
}

func LoadManifest(workDir string) (RunManifest, error) {
	data, err := os.ReadFile(filepath.Join(workDir, "manifest.json"))
	if err != nil {
		return RunManifest{}, err
	}
	var manifest RunManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return RunManifest{}, err
	}
	if manifest.FormatVersion == "" || manifest.ConfigSHA256 == "" {
		return RunManifest{}, errors.New("manifest is missing required identity fields")
	}
	return manifest, nil
}
