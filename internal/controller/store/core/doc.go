// Package core provides the shared Controller SQLite migration seam.
//
// It accepts an explicitly opened database and a list of domain-owned
// migration definitions. The package owns the migration metadata table and
// transaction runner, but does not import any domain package.
package core
