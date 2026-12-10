package aint

import (
	"fmt"
	"math/big"
	"strings"
)

// base58Alphabet is the Bitcoin base58 alphabet, which is what the node uses for
// seeds: its wallet keeps the seed as a base58 ByteStr.
const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// base58Encode encodes b the way the node writes seeds.
func base58Encode(b []byte) string {
	value := new(big.Int).SetBytes(b)

	base := big.NewInt(58)
	zero := big.NewInt(0)
	remainder := new(big.Int)

	var encoded []byte
	for value.Cmp(zero) > 0 {
		value.DivMod(value, base, remainder)
		encoded = append(encoded, base58Alphabet[remainder.Int64()])
	}

	// Every leading zero byte is a leading '1'.
	for _, c := range b {
		if c != 0 {
			break
		}
		encoded = append(encoded, base58Alphabet[0])
	}

	// The digits above were produced least significant first.
	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}

	return string(encoded)
}

// base58Decode decodes s, failing on characters outside the alphabet.
func base58Decode(s string) ([]byte, error) {
	value := new(big.Int)

	for _, c := range s {
		index := strings.IndexRune(base58Alphabet, c)
		if index < 0 {
			return nil, fmt.Errorf("base58: %q is not in the alphabet", c)
		}
		value.Mul(value, big.NewInt(58))
		value.Add(value, big.NewInt(int64(index)))
	}

	decoded := value.Bytes()
	// Every leading '1' is a leading zero byte.
	for _, c := range s {
		if c != rune(base58Alphabet[0]) {
			break
		}
		decoded = append([]byte{0}, decoded...)
	}

	return decoded, nil
}
