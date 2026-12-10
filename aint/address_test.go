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
