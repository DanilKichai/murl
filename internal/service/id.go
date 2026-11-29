package service

import (
	"crypto/rand"
	"math/big"
)

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	idLength = 8
)

func generateID() (string, error) {
	result := make([]byte, idLength)
	maxIdx := big.NewInt(int64(len(alphabet)))

	for i := 0; i < idLength; i++ {
		num, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", ErrRandomID
		}
		result[i] = alphabet[num.Int64()]
	}

	return string(result), nil
}
