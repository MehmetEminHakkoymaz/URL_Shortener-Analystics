package base62

import (
	"math"
	"testing"
)

func TestEncode(t *testing.T) {
	for num, want := range map[uint64]string{0: "0", 9: "9", 10: "A", 61: "z", 62: "10", 3843: "zz"} {
		if got := Encode(num); got != want {
			t.Errorf("Encode(%d) = %q, want %q", num, got, want)
		}
	}
}

func TestDecodeReversesEncode(t *testing.T) {
	for _, num := range []uint64{0, 1, 61, 62, 123456789, math.MaxUint64 - 1, math.MaxUint64} {
		got, err := Decode(Encode(num))
		if err != nil || got != num {
			t.Errorf("Decode(Encode(%d)) = %d, %v", num, got, err)
		}
	}
}

func TestDecodeRejectsInvalidInput(t *testing.T) {
	for _, token := range []string{"", "favicon.ico", "a b", "ş", "zzzzzzzzzzzz"} {
		if got, err := Decode(token); err == nil {
			t.Errorf("Decode(%q) = %d, want an error", token, got)
		}
	}
}
