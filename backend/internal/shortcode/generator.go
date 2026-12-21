package shortcode

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
)

const (
	alphabet      = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	DefaultLength = 8
	MaxLength     = 32
)

type RandomGenerator struct{}

func (g RandomGenerator) Generate(
	length int,
) (string, error) {
	if length < 1 {
		return "", errors.New("Length must be at least 1")
	}

	if length > MaxLength {
		return "", fmt.Errorf("Length must be less than %d", MaxLength)
	}

	code := make([]byte, length)
	characterNamespaceSize := big.NewInt(int64(len(alphabet)))

	for idx := range code {
		value, err := rand.Int(rand.Reader, characterNamespaceSize)

		if err != nil {
			return "", fmt.Errorf("Generate random index error: %w", err)
		}

		charIdx := value.Int64()
		code[idx] = alphabet[charIdx]
	}

	return string(code), nil
}
