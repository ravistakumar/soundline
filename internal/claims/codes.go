package claims

// The codes of the problems Parse reports. They are stable: skills, scripts and people look them
// up, so a code is never renamed or reused for another problem. docs/checks.md lists each one with
// its remedy, and a test checks that the two lists agree.
const (
	// CodeRead: the file could not be read.
	CodeRead = "E-FILE-READ"
	// CodeFormat: the format key is missing, or its value is not 1.
	CodeFormat = "E-FILE-FORMAT"
	// CodeLine: a line that is not blank, a comment, a key, a block line or a heading; a line
	// that ends with a carriage return; a block indented with a tab.
	CodeLine = "E-FILE-LINE"
	// CodeKey: an unknown key, a key that this kind or level does not take, a key given twice
	// that may appear once, or a required key that is missing.
	CodeKey = "E-FILE-KEY"
	// CodeEntry: a heading with an unknown kind or without a name.
	CodeEntry = "E-FILE-ENTRY"
	// CodeID: an ID that breaks the rule for IDs, or an ID or skip name used twice.
	CodeID = "E-FILE-ID"
	// CodeValue: a value that is not allowed: an unknown level or format, a bad timeout, exit
	// status, optional or digest, an in value without exactly one "{}", an empty value.
	CodeValue = "E-FILE-VALUE"
	// CodePath: a path that is absolute, or that leaves the folder of the CLAIMS file.
	CodePath = "E-FILE-PATH"
	// CodeReason: a skip whose because is not a reason.
	CodeReason = "E-FILE-REASON"
	// CodeEmpty: a file with no claim.
	CodeEmpty = "E-FILE-EMPTY"
	// CodeNoSuite: a file with a skip and no suite.
	CodeNoSuite = "E-FILE-NO-SUITE"
)

// Codes lists every problem code, in the order docs/checks.md lists them.
var Codes = []string{
	CodeRead, CodeFormat, CodeLine, CodeKey, CodeEntry, CodeID,
	CodeValue, CodePath, CodeReason, CodeEmpty, CodeNoSuite,
}
