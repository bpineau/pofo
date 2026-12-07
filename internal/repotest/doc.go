// Package repotest holds repository-wide verification tests: the godoc bar
// over pkg/ (godoc_test.go), documentation snippet and units-table parity
// against runnable examples and doc.go (snippets_test.go), the external module
// consumer and bundle-scan checks (consumer_test.go), and the FIRE holdout
// example contract (fireholdout_test.go).
//
// It carries only tests and lives under internal/ so cross-cutting repository
// invariants stay out of the public module root, where only doc.go and its
// package example_test.go belong.
package repotest
