// Package install implements the PM01 Node Layout & Installer slice (module N00,
// Function IDs N00-F01..N00-F06).
//
// It provides the bootstrap foundation for an XUI node: host environment
// detection, FHS-style directory layout creation, xnode-agent binary
// installation, minimal systemd unit installation with an injectable
// daemon-reload, idempotent InitNode orchestration, and atomic binary upgrade
// with rollback on failure.
//
// # Ownership
//
//   - PM owner: PM01 (Node Platform Foundation).
//   - Paths: cmd/xnode, internal/node/install.
//
// # Dependencies
//
// The package depends only on the Go standard library and the PM00 shared
// contracts:
//
//   - github.com/wcyws/xui/internal/contracts/errors
//   - github.com/wcyws/xui/internal/contracts/result
//
// The dependency direction is single: install -> contracts. The contracts
// packages never import install.
//
// # Side-effect isolation
//
// All file system, process execution, version-reading and clock side effects are
// funneled through four small interfaces (Filesystem, CommandRunner,
// VersionReader, Clock) defined in this package. Production code uses the
// operating-system default implementations; tests inject fakes operating on
// t.TempDir and an in-memory runner. This is deliberately NOT a general-purpose
// dependency-injection framework — only constructor-time field injection is used.
//
// # Error contract
//
// Failures are returned as PM00 *DomainError values (via result.Result[T] or
// plain error) using the namespaced PM01 codes declared in [errors.go]. Codes
// carry an Op naming the failed step and Context with the offending path where
// applicable, so a failure pinpoints both the step and the path.
package install
