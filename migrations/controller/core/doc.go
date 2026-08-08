// Package core contains the Controller-owned migration metadata schema.
//
// Domain migration packages contribute migration definitions to the runner in
// internal/controller/store/core; they do not own or recreate this metadata
// table.
package core
