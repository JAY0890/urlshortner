package randomgenerator

import (
	"math/rand/v2"
)

// charset contains lowercase letters (a-z) and digits (0-9).
const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

const codeLength = 6

// GetRandom generates a random short code of length codeLength.
func GetRandom() string {
	code := make([]byte, codeLength)
	for i := range code {
		code[i] = charset[rand.IntN(len(charset))]
	}
	return string(code)
}