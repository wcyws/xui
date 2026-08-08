// Package credentials owns the PM02 credential codec and the small in-memory
// authentication boundary consumed by PM03.
//
// SecretCodec is deliberately limited to standard-library AES-256-GCM with
// PM00 DomainError/Result contracts. Repository access, key management,
// credential CRUD, and SSH transport remain outside this package's C04-F06/
// C04-F07 worker slice.
package credentials
