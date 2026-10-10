// Package templates manages independent snapshots of explicitly saved inbound,
// outbound and complete node configurations. Instantiation uses the existing
// Draft transaction; node snapshots require an unconfigured target. Definition
// changes never update instances or apply configuration to a running node.
package templates
