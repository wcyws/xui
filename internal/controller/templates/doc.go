// Package templates manages independent snapshots of explicitly saved inbound,
// outbound and complete node configurations. Instantiation uses the existing
// Draft transaction; node snapshots require an unconfigured target unless the
// caller explicitly selects whole-document replacement. Both require no bindings.
// Definition changes never update instances or apply configuration to a running node.
// Node clone creates a fresh Node, an independent complete saved Draft and an
// optional A policy in one caller transaction, without copying membership.
package templates
