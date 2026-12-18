package aint

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"regexp"

	"github.com/cloudflare/circl/sign/mldsa/mldsa87"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/sha3"
)

// The node's addresses are built the way its own Address/PublicKey code does it:
// the account key is an ML-DSA-87 key pair derived from the seed, and the address
// is version 1, the chain id, the first 20 bytes of the public key's hash and a 4
// byte checksum, base58 encoded.
const (
	addressVersion = 1
	addressHashLen = 20
	addressSumLen  = 4
)

// secureHash is the node's crypto.secureHash: Keccak-256 over BLAKE2b-256.
func secureHash(message []byte) []byte {
	sum := blake2b.Sum256(message)
	hash := sha3.NewLegacyKeccak256()
	hash.Write(sum[:])
	return hash.Sum(nil)
}

// nodeAddress returns the address the node will use for the given seed — the
// base58 value of seedN.txt that its configuration holds — on the chain with the
// given id, so the window can show it without asking the node.
func nodeAddress(seed string, chainID byte) (string, error) {
	if seed == "" {
		return "", fmt.Errorf("no seed to derive an address from")
	}

	// The configuration holds the seed base58 encoded, like the node's wallet.
	seedBytes, err := base58Decode(seed)
	if err != nil {
		return "", err
	}

	// The wallet derives an account seed from the wallet seed and the account
	// nonce, which is 0 for the first account, and takes an ML-DSA private key
	// from that.
	var nonce [4]byte
	binary.BigEndian.PutUint32(nonce[:], 0)

	accountSeed := secureHash(append(nonce[:], seedBytes...))
	privateKey := sha256.Sum256(accountSeed)

	publicKey, _ := mldsa87.NewKeyFromSeed(&privateKey)
	publicKeyBytes, err := publicKey.MarshalBinary()
	if err != nil {
		return "", fmt.Errorf("encode the public key: %w", err)
	}

	body := make([]byte, 0, 2+addressHashLen+addressSumLen)
	body = append(body, addressVersion, chainID)
	body = append(body, secureHash(publicKeyBytes)[:addressHashLen]...)
	body = append(body, secureHash(body)[:addressSumLen]...)

	return base58Encode(body), nil
}

// addressScheme matches the address scheme character in the node configuration.
var addressScheme = regexp.MustCompile(`(?m)^\s*address-scheme-character\s*=\s*"?([^"\s]+)"?`)

// chainIDFromConfig reads the chain id the addresses are built for: the node uses
// the address-scheme-character of its configuration, as a character code ('7' is
// the byte 55).
func chainIDFromConfig(conf string) (byte, error) {
	match := addressScheme.FindStringSubmatch(conf)
	if match == nil {
		return 0, fmt.Errorf("the node configuration has no address-scheme-character")
	}
	if len(match[1]) != 1 {
		return 0, fmt.Errorf("the address scheme character %q is not a single character", match[1])
	}
	return match[1][0], nil
}

// walletSeed matches the seed line of the wallet section in the node
// configuration. The seed may be quoted or bare, as HOCON allows; the
// commented-out placeholders of the template start with a '#', so they are not
// taken for the seed.
var walletSeed = regexp.MustCompile(`(?m)^[ \t]*seed[ \t]*=[ \t]*"?([^"\s#]+)"?`)

// seedFromConfig reads the seed the node itself uses: its configuration holds it
// base58 encoded, the way the node's wallet expects it. A configuration without
// a seed (the node generates one on its first start and keeps it in
// wallet/wallet.dat) is an error, since its address cannot be known from the
// files then.
func seedFromConfig(conf string) (string, error) {
	match := walletSeed.FindStringSubmatch(conf)
	if match == nil || match[1] == "" {
		return "", fmt.Errorf("the node configuration has no wallet seed")
	}
	return match[1], nil
}
