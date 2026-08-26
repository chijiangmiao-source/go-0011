package config

import "fmt"

func (c *ConfigSet) Validate() error {
	if c.SchemaVersion <= 0 {
		return fmt.Errorf("schema_version must be positive")
	}
	if len(c.RelayPriority) != len(RequiredRelays) {
		return fmt.Errorf("relay_priority must contain satellite, rescue_vessel, shore_station")
	}
	c.relayRank = make(map[string]int, len(c.RelayPriority))
	required := make(map[string]bool, len(RequiredRelays))
	for _, relay := range RequiredRelays {
		required[relay] = true
	}
	for rank, relay := range c.RelayPriority {
		if !required[relay] {
			return fmt.Errorf("relay_priority contains unsupported relay %q", relay)
		}
		if _, exists := c.relayRank[relay]; exists {
			return fmt.Errorf("relay_priority contains duplicate relay %q", relay)
		}
		c.relayRank[relay] = rank
	}
	for _, relay := range RequiredRelays {
		if _, ok := c.relayRank[relay]; !ok {
			return fmt.Errorf("relay_priority missing relay %q", relay)
		}
	}
	if len(c.Buoys) == 0 {
		return fmt.Errorf("buoys must not be empty")
	}
	c.buoyByID = make(map[string]BuoyConfig, len(c.Buoys))
	for _, buoy := range c.Buoys {
		if !validID(buoy.ID) {
			return fmt.Errorf("buoy id must be a non-empty identifier of at most 128 bytes")
		}
		if _, exists := c.buoyByID[buoy.ID]; exists {
			return fmt.Errorf("duplicate buoy id %q", buoy.ID)
		}
		if buoy.SequenceModulus <= 0 {
			return fmt.Errorf("buoy %q sequence_modulus must be positive", buoy.ID)
		}
		if buoy.MaxForwardJump < 0 || buoy.ReorderWindow < 0 ||
			buoy.MaxAnchorDistanceNS < 0 || buoy.MaxAnchorGapNS < 0 ||
			buoy.MaxSyncUncertaintyNS < 0 || buoy.AllowedDriftPPM < 0 {
			return fmt.Errorf("buoy %q numeric limits must be non-negative", buoy.ID)
		}
		c.buoyByID[buoy.ID] = buoy
	}
	return nil
}

func validID(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if r == '\uFFFD' || r < 0x20 {
			return false
		}
	}
	return true
}
