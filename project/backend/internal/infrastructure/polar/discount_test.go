package polar

import "testing"

func TestNormalizeDiscountCode(t *testing.T) {
	if got := NormalizeDiscountCode("EARLY50"); got != "EARLY50" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeDiscountCode("  abc123  "); got != "abc123" {
		t.Fatalf("trim = %q", got)
	}
	longOK := make([]byte, 32)
	for i := range longOK {
		longOK[i] = 'A'
	}
	if got := NormalizeDiscountCode(string(longOK)); got != string(longOK) {
		t.Fatalf("32-char = %q", got)
	}
	for _, bad := range []string{"", "   ", "EARLY-50", "code_1", "has space", string(append(longOK, 'B'))} {
		if got := NormalizeDiscountCode(bad); got != "" {
			t.Fatalf("NormalizeDiscountCode(%q) = %q want empty", bad, got)
		}
	}
}
