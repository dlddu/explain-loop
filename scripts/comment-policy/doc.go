// Package commentpolicy wires the 주석 판정 원장 게이트 into CI.
//
// The gate logic lives in gate.sh (it reuses scope.sh, which applies the same
// scope rules as the reconciler as-is fingerprint). This package only runs it
// from `go test ./...`, so the repository's existing `pr-gate` workflow enforces
// the ledger invariants without adding a workflow file.
package commentpolicy
