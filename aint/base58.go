package aint

import "math/big"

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
