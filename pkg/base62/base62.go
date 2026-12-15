package base62

import (
	"errors"
	"math"
	"slices"
	"strings"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = uint64(len(alphabet))
)

var ErrInvalid = errors.New("invalid base62 string")

// Encode converts a number to a Base62 string.
func Encode(num uint64) string {
	if num == 0 {
		return alphabet[:1]
	}

	var digits []byte
	for num > 0 {
		digits = append(digits, alphabet[num%base])
		num /= base
	}
	slices.Reverse(digits)
	return string(digits)
}

// Decode converts a Base62 string back to a number. It returns ErrInvalid for an
// empty string, a character outside the alphabet, or a value that does not fit in uint64.
func Decode(token string) (uint64, error) {
	if token == "" {
		return 0, ErrInvalid
	}

	var num uint64
	for _, char := range token {
		idx := strings.IndexRune(alphabet, char)
		if idx == -1 || num > (math.MaxUint64-uint64(idx))/base {
			return 0, ErrInvalid
		}
		num = num*base + uint64(idx)
	}
	return num, nil
}
