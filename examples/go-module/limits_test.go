//go:build limits

package wordcount

import "testing"

// TestTabs is the case for the limit "tabs" in CLAIMS. It asks for something wordcount does not
// do, so it fails for as long as the limit holds. The build tag keeps it out of a plain go test;
// soundline check runs it with -tags limits and expects it to fail with this message.
func TestTabs(t *testing.T) {
	switch got := Count("one\ttwo"); got {
	case 2:
	case 1:
		t.Errorf("tabs are not separators: Count(%q) = 1, want 2", "one\ttwo")
	default:
		t.Errorf("Count(%q) = %d, want 2", "one\ttwo", got)
	}
}
