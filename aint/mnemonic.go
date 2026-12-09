package aint

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"strings"
)

// The node's wallet works with a seed of arbitrary bytes; the window shows it as
// a standard 15 word BIP39 mnemonic, and the configuration holds the base58 form
// the node expects.
const (
	// mnemonicEntropyBytes is 160 bits, which gives 15 words with the checksum.
	mnemonicEntropyBytes = 20
	// mnemonicChecksumBits is entropy/32, the BIP39 checksum length.
	mnemonicChecksumBits = 5
	// mnemonicWords is the number of words of the generated seed.
	mnemonicWords = 15
)

// bip39Wordlist is the standard BIP39 English wordlist (2048 words).
//
//go:embed bip39_english.txt
var bip39Wordlist string

// bip39Words is the wordlist as a slice; the embedded text is one word per line.
var bip39Words = strings.Fields(bip39Wordlist)

// newMnemonic returns a fresh 15 word BIP39 mnemonic: 160 random bits followed by
// their 5 bit checksum, cut into 15 groups of 11 bits that index the wordlist.
func newMnemonic() (string, error) {
	entropy := make([]byte, mnemonicEntropyBytes)
	if _, err := rand.Read(entropy); err != nil {
		return "", fmt.Errorf("generate a seed: %w", err)
	}

	checksum := sha256.Sum256(entropy)

	bits := make([]byte, 0, mnemonicEntropyBytes*8+mnemonicChecksumBits)
	appendBits := func(value byte, count int) {
		for i := count - 1; i >= 0; i-- {
			bits = append(bits, (value>>uint(i))&1)
		}
	}
	for _, b := range entropy {
		appendBits(b, 8)
	}
	// The checksum is the first 5 bits of the hash, so shift the low bits away.
	appendBits(checksum[0]>>3, mnemonicChecksumBits)

	words := make([]string, 0, mnemonicWords)
	for i := 0; i < len(bits); i += 11 {
		index := 0
		for _, bit := range bits[i : i+11] {
			index = index<<1 | int(bit)
		}
		words = append(words, bip39Words[index])
	}

	return strings.Join(words, " "), nil
}
