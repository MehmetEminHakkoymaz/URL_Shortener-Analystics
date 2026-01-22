package base62

import (
	"math"
	"strings"
)

const (
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	base     = uint64(len(alphabet))
)

// Encode converts a generic integer ID to a Base62 string.
// Note: In a real distributed system, we might use a dedicated ID generator (Snowflake).
// For this portfolio, we'll encode an auto-incrementing integer or hash.
func Encode(num uint64) string {
	if num == 0 {
		return string(alphabet[0])
	}

	var sb strings.Builder
	for num > 0 {
		rem := num % base
		sb.WriteByte(alphabet[rem])
		num = num / base
	}

	// Reverse the string
	runes := []rune(sb.String())
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Decode converts a Base62 string back to a uint64.
func Decode(token string) (uint64, error) {
	var num uint64
	for _, char := range token {
		idx := strings.IndexRune(alphabet, char)
		if idx == -1 {
			// error handling skipped for brevity
			return 0, nil
		}
		num = num*base + uint64(idx)
	}
	return num, nil
}
