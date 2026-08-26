package config_test

import (
	"testing"

	"starshipbuoy/internal/config"
)

func TestValidateRequiresCompleteRelayPriority(t *testing.T) {
	cfg := validConfig()
	cfg.RelayPriority = []string{config.RelaySatellite, config.RelaySatellite, config.RelayShoreStation}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected duplicate relay priority to be rejected")
	}
}

func TestValidateIndexesBuoysAndRelays(t *testing.T) {
	cfg := validConfig()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate config: %v", err)
	}
	if rank, ok := cfg.RelayRank(config.RelayRescueVessel); !ok || rank != 1 {
		t.Fatalf("relay rank = %d, %v; want 1, true", rank, ok)
	}
	if buoy, ok := cfg.Buoy("buoy-1"); !ok || buoy.SequenceModulus != 8 {
		t.Fatalf("buoy lookup = %+v, %v; want configured buoy", buoy, ok)
	}
}

func validConfig() config.ConfigSet {
	return config.ConfigSet{
		SchemaVersion: 1,
		RelayPriority: []string{
			config.RelaySatellite,
			config.RelayRescueVessel,
			config.RelayShoreStation,
		},
		Buoys: []config.BuoyConfig{{
			ID:                   "buoy-1",
			SequenceModulus:      8,
			MaxForwardJump:       3,
			ReorderWindow:        1,
			AllowedDriftPPM:      20,
			MaxAnchorDistanceNS:  int64(10 * 1e9),
			MaxAnchorGapNS:       int64(60 * 1e9),
			MaxSyncUncertaintyNS: 1000,
		}},
	}
}
