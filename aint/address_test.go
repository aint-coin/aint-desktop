package aint

import "testing"

// TestNodeAddress checks the address derivation against a pair taken from a real
// node: the seed it generated and the address it served on /addresses.
func TestNodeAddress(t *testing.T) {
	const (
		seed = "4e1j978b41M8WeVtpGAzhzHQ3Vx9evTQiU6EkXuHhaCTvqAi431T9UnYsK2X8s5iMxjVZJbTuJFed8gvJCB3V9q"
		want = "3ABfNNZSgcVCn6ZsyvHmGijezPH6yofQvAL"
	)

	address, err := nodeAddress(seed, '7')
	if err != nil {
		t.Fatalf("nodeAddress: %v", err)
	}
	if address != want {
		t.Errorf("address = %q, want %q", address, want)
	}

	// The chain id is part of the address: another network gives another prefix.
	other, err := nodeAddress(seed, 'T')
	if err != nil {
		t.Fatalf("nodeAddress: %v", err)
	}
	if other == want {
		t.Error("a different chain id gave the same address")
	}

	if _, err := nodeAddress("", '7'); err == nil {
		t.Error("an empty seed was accepted")
	}
}

// TestChainIDFromConfig checks the chain id is read from the node configuration.
func TestChainIDFromConfig(t *testing.T) {
	chainID, err := chainIDFromConfig(sampleNodeConf)
	if err != nil {
		t.Fatalf("chainIDFromConfig: %v", err)
	}
	if chainID != '7' {
		t.Errorf("chain id = %d, want %d", chainID, '7')
	}

	if _, err := chainIDFromConfig("aint { }"); err == nil {
		t.Error("a configuration without an address scheme character was accepted")
	}
}

// TestSeedFromConfig checks the seed is read from the wallet section — the exact
// value the node runs with — and that the template's commented placeholder is
// not mistaken for it.
func TestSeedFromConfig(t *testing.T) {
	const conf = `aint {
  wallet {
    seed = "BASE58SEED"
    # seed = ""
    password = ""
  }
}`

	seed, err := seedFromConfig(conf)
	if err != nil {
		t.Fatalf("seedFromConfig: %v", err)
	}
	if seed != "BASE58SEED" {
		t.Errorf("seed = %q, want %q", seed, "BASE58SEED")
	}

	if _, err := seedFromConfig(sampleNodeConf); err == nil {
		t.Error("a configuration with only the commented placeholder was accepted")
	}
	if _, err := seedFromConfig("aint {\n  wallet {\n    seed = \"\"\n  }\n}"); err == nil {
		t.Error("an empty seed was accepted")
	}

	// HOCON does not require the value to be quoted.
	const bareConf = `aint {
  wallet {
    seed = BASE58SEED
  }
}`
	bare, err := seedFromConfig(bareConf)
	if err != nil {
		t.Fatalf("seedFromConfig with a bare seed: %v", err)
	}
	if bare != "BASE58SEED" {
		t.Errorf("bare seed = %q, want %q", bare, "BASE58SEED")
	}
}
