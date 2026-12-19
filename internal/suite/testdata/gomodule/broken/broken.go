// Package broken does not compile, on purpose: go test reports a build failure for it. The error
// is a type error, not a syntax error, so gofmt still reads the file.
package broken

// Count is declared as an int but given a string.
var Count int = "three"
