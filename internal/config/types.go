package config

const (
	RelaySatellite    = "satellite"
	RelayRescueVessel = "rescue_vessel"
	RelayShoreStation = "shore_station"
)

var RequiredRelays = []string{RelaySatellite, RelayRescueVessel, RelayShoreStation}

type ConfigSet struct {
	SchemaVersion int          `json:"schema_version"`
	RelayPriority []string     `json:"relay_priority"`
	Buoys         []BuoyConfig `json:"buoys"`

	relayRank map[string]int
	buoyByID  map[string]BuoyConfig
}

type BuoyConfig struct {
	ID                   string  `json:"id"`
	SequenceModulus      int64   `json:"sequence_modulus"`
	MaxForwardJump       int64   `json:"max_forward_jump"`
	ReorderWindow        int64   `json:"reorder_window"`
	AllowedDriftPPM      float64 `json:"allowed_drift_ppm"`
	MaxAnchorDistanceNS  int64   `json:"max_anchor_distance"`
	MaxAnchorGapNS       int64   `json:"max_anchor_gap"`
	MaxSyncUncertaintyNS int64   `json:"max_sync_uncertainty_ns"`
}

func (c ConfigSet) RelayRank(source string) (int, bool) {
	rank, ok := c.relayRank[source]
	return rank, ok
}

func (c ConfigSet) Buoy(id string) (BuoyConfig, bool) {
	buoy, ok := c.buoyByID[id]
	return buoy, ok
}
