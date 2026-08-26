package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

type DigestSummary struct {
	SchemaVersion int             `json:"schema_version"`
	RelayPriority []string        `json:"relay_priority"`
	Buoys         []BuoyDigestRow `json:"buoys"`
}

type BuoyDigestRow struct {
	ID                   string  `json:"id"`
	SequenceModulus      int64   `json:"sequence_modulus"`
	MaxForwardJump       int64   `json:"max_forward_jump"`
	ReorderWindow        int64   `json:"reorder_window"`
	AllowedDriftPPM      float64 `json:"allowed_drift_ppm"`
	MaxAnchorDistanceNS  int64   `json:"max_anchor_distance"`
	MaxAnchorGapNS       int64   `json:"max_anchor_gap"`
	MaxSyncUncertaintyNS int64   `json:"max_sync_uncertainty_ns"`
}

func LoadWithDigest(path string) (ConfigSet, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ConfigSet{}, "", fmt.Errorf("read config: %w", err)
	}
	var cfg ConfigSet
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ConfigSet{}, "", fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return ConfigSet{}, "", err
	}
	digest, err := cfg.Digest()
	if err != nil {
		return ConfigSet{}, "", err
	}
	return cfg, digest, nil
}

func (c ConfigSet) Digest() (string, error) {
	summary := DigestSummary{
		SchemaVersion: c.SchemaVersion,
		RelayPriority: append([]string(nil), c.RelayPriority...),
		Buoys:         make([]BuoyDigestRow, 0, len(c.Buoys)),
	}
	for _, buoy := range c.Buoys {
		summary.Buoys = append(summary.Buoys, BuoyDigestRow{
			ID:                   buoy.ID,
			SequenceModulus:      buoy.SequenceModulus,
			MaxForwardJump:       buoy.MaxForwardJump,
			ReorderWindow:        buoy.ReorderWindow,
			AllowedDriftPPM:      buoy.AllowedDriftPPM,
			MaxAnchorDistanceNS:  buoy.MaxAnchorDistanceNS,
			MaxAnchorGapNS:       buoy.MaxAnchorGapNS,
			MaxSyncUncertaintyNS: buoy.MaxSyncUncertaintyNS,
		})
	}
	sort.Slice(summary.Buoys, func(i, j int) bool {
		return summary.Buoys[i].ID < summary.Buoys[j].ID
	})
	data, err := json.Marshal(summary)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
