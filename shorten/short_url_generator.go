package shorten

import (
	"crypto/sha256"
	"fmt"
	"math/big"
	"os"

	"github.com/itchyny/base58-go"
)

func sha256hash(input string) []byte {
	sha := sha256.New()
	sha.Write([]byte(input))
	return sha.Sum(nil)
}

func base58encode(bytes []byte) string {
	encoder := base58.BitcoinEncoding
	encoded, err := encoder.Encode(bytes)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
	return string(encoded)
}

func ShortenURL(original, userID string) string {
	urlHash := sha256hash((original + userID))
	generatedNum := new(big.Int).SetBytes(urlHash).Uint64()
	finalStr := base58encode([]byte(fmt.Sprintf("%d", generatedNum)))
	return finalStr[:8]
}
