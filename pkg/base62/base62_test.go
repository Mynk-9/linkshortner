package base62

import (
	"testing"
)

func TestRandom(t *testing.T) {
	s, err := Random(8)
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 8 {
		t.Errorf("len(Random(8)) = %d", len(s))
	}
	for _, c := range s {
		if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			continue
		}
		t.Errorf("invalid char %q in %q", c, s)
	}
}
