// Package goleak is a stand-in for go.uber.org/goleak: the analyzer reads
// syntax and import paths, so the fixtures need only the signatures.
package goleak

// TestingM is what VerifyTestMain runs.
type TestingM interface{ Run() int }

// TestingT is what VerifyNone reports to.
type TestingT interface{ Error(args ...any) }

// VerifyTestMain runs the tests and then looks for leaks.
func VerifyTestMain(m TestingM) { m.Run() }

// VerifyNone looks for leaks at the end of one test.
func VerifyNone(t TestingT) { _ = t }
