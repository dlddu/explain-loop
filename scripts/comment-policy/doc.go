// Package commentpolicy wires the 주석 판정 원장 게이트 into CI.
//
// The gate logic lives in gate.sh (scope.sh applies the same scope rules as the
// reconciler as-is fingerprint); this package only runs it from `go test ./...`
// so the existing `pr-gate` workflow enforces the ledger without a new workflow file.
package commentpolicy
