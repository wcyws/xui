package command

// AgentHealth is the read-only health view returned by the Node agent.
// Fields and JSON names are core-neutral so the N02-F07 command handler can
// consume this DTO without importing the N01 implementation package.
type AgentHealth struct {
	UptimeSeconds     int64  `json:"uptime_seconds"`
	GoroutineCount    int    `json:"goroutine_count"`
	DBHealthy         bool   `json:"db_healthy"`
	CoreType          string `json:"core_type"`
	CoreHealthy       bool   `json:"core_healthy"`
	PersistentTraffic bool   `json:"persistent_traffic,omitempty"`
}
