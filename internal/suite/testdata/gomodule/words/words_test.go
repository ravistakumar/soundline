package words

import "testing"

// TestPass passes.
func TestPass(t *testing.T) {
	if got := Count("one two three"); got != 3 {
		t.Errorf("Count = %d, want 3", got)
	}
}

// TestFail fails on purpose: Count does not treat a tab as a separator.
func TestFail(t *testing.T) {
	if got := Count("one\ttwo"); got != 2 {
		t.Errorf("Count = %d, want 2", got)
	}
}

// TestSkip is skipped.
func TestSkip(t *testing.T) {
	t.Skip("needs a large text file")
}

// TestTable has a subtest that runs and a subtest that is skipped.
func TestTable(t *testing.T) {
	t.Run("runs", func(t *testing.T) {
		if got := Count("a b"); got != 2 {
			t.Errorf("Count = %d, want 2", got)
		}
	})
	t.Run("skipped", func(t *testing.T) {
		t.Skip("not on this system")
	})
}
