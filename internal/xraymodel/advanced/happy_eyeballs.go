package advanced

// HappyEyeballsConfig is the typed Happy Eyeballs configuration surface
// mirrored from pinned Xray.
type HappyEyeballsConfig struct {
	PrioritizeIPv6   bool   `json:"prioritizeIPv6"`
	TryDelayMs       uint64 `json:"tryDelayMs"`
	Interleave       uint32 `json:"interleave"`
	MaxConcurrentTry uint32 `json:"maxConcurrentTry"`
}

// NormalizeHappyEyeballs returns a normalized copy with pinned Xray defaults.
func NormalizeHappyEyeballs(config HappyEyeballsConfig) HappyEyeballsConfig {
	normalized := config
	if normalized.Interleave == 0 {
		normalized.Interleave = 1
	}
	if normalized.MaxConcurrentTry == 0 {
		normalized.MaxConcurrentTry = 4
	}
	return normalized
}
