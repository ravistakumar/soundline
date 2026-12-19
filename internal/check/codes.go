package check

// The codes of failed checks. They are stable: skills, scripts and people look them up, so a code
// is never renamed or reused for another failure. docs/checks.md lists each one with its remedy,
// and a test checks that the two lists agree.
const (
	// CodeClaimFailed: a claim's command exited with a status other than 0.
	CodeClaimFailed = "E-CLAIM-FAILED"
	// CodeClaimOutput: a claim's command exited 0, but its output lacks a passes-with text.
	CodeClaimOutput = "E-CLAIM-OUTPUT"
	// CodeLimitPassed: a limit's case exited 0. The limit no longer holds: delete the limit
	// and its case.
	CodeLimitPassed = "E-LIMIT-PASSED"
	// CodeLimitReason: a limit's case failed for another reason than the one the file names:
	// its output lacks a fails-with text, or it ended with another exit status.
	CodeLimitReason = "E-LIMIT-REASON"
	// CodeCountMismatch: a number in a document differs from the number the command printed.
	CodeCountMismatch = "E-COUNT-MISMATCH"
	// CodeCountMissing: an in value's text does not occur in its document, or the document
	// does not exist.
	CodeCountMissing = "E-COUNT-MISSING"
	// CodeCountOutput: a count's command failed, or did not print one whole number.
	CodeCountOutput = "E-COUNT-OUTPUT"
	// CodeSuiteFailed: a suite's command exited with a status other than 0.
	CodeSuiteFailed = "E-SUITE-FAILED"
	// CodeSuiteOutput: a suite's results could not be read, or its report was not written by
	// this run.
	CodeSuiteOutput = "E-SUITE-OUTPUT"
	// CodeSuiteEmpty: in a go-test-json or junit-xml suite, no test passed or failed.
	CodeSuiteEmpty = "E-SUITE-EMPTY"
	// CodeSkipNoEntry: a suite skipped a test that no skip names.
	CodeSkipNoEntry = "E-SKIP-NO-ENTRY"
	// CodeSkipStale: no suite skipped the test a skip names, and the skip is not optional.
	CodeSkipStale = "E-SKIP-STALE"
	// CodeReadStale: a read claim's files changed since they were read.
	CodeReadStale = "E-READ-STALE"
	// CodeReadUnstamped: a read claim has no digest yet.
	CodeReadUnstamped = "E-READ-UNSTAMPED"
	// CodeReadMissing: a file or folder in a read claim's files does not exist.
	CodeReadMissing = "E-READ-MISSING"
	// CodeArguedMissing: an argued claim's file, or its heading, does not exist.
	CodeArguedMissing = "E-ARGUED-MISSING"
	// CodeLimitsDoc: the list in limits-doc and the limits disagree, or the section is missing.
	CodeLimitsDoc = "E-LIMITS-DOC"
	// CodeTrustedMissing: a trusted file does not exist.
	CodeTrustedMissing = "E-TRUSTED-MISSING"
	// CodePageStale: the page is missing, or differs from what soundline page writes.
	CodePageStale = "E-PAGE-STALE"
	// CodeCannotRun: a command could not run: /bin/sh could not start it, or it exited with
	// status 126 or 127 (not executable, or not found).
	CodeCannotRun = "E-CANNOT-RUN"
	// CodeTimeout: a command ran past its timeout and was stopped.
	CodeTimeout = "E-TIMEOUT"
	// CodeInterrupted: soundline was interrupted while a command ran, or before it ran. The
	// command was stopped with its process group, and nothing after it ran.
	CodeInterrupted = "E-INTERRUPTED"
	// CodeUnknownID: Options.Only names an entry the file does not have.
	CodeUnknownID = "E-UNKNOWN-ID"
)

// Codes lists every check code, in the order docs/checks.md lists them.
var Codes = []string{
	CodeClaimFailed, CodeClaimOutput,
	CodeLimitPassed, CodeLimitReason,
	CodeCountMismatch, CodeCountMissing, CodeCountOutput,
	CodeSuiteFailed, CodeSuiteOutput, CodeSuiteEmpty,
	CodeSkipNoEntry, CodeSkipStale,
	CodeReadStale, CodeReadUnstamped, CodeReadMissing,
	CodeArguedMissing,
	CodeLimitsDoc, CodeTrustedMissing, CodePageStale,
	CodeCannotRun, CodeTimeout, CodeInterrupted, CodeUnknownID,
}
