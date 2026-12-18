package aint

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// sampleNodeConf mirrors the shape of the aint.conf the node ships with.
const sampleNodeConf = `aint {
  # directory = "/var/lib/aint"

  wallet {
    # seed = ""
    password = ""
  }

  blockchain {
    type = CUSTOM
    custom {
      address-scheme-character = "7"
    }
  }

  miner {
    enable = yes
  }

  network {
    port = 7331
    known-peers = ["89.167.121.238:7331"]
  }

  rest-api {
    enable = yes
    bind-address = "127.0.0.1"
    port = 1337

    cors-headers {
      access-control-allow-origin = "origin-from-request"
    }
  }
}
`

// TestBase58Encode checks the encoding against known vectors, since the seed has
// to be the base58 form the node expects.
func TestBase58Encode(t *testing.T) {
	for _, test := range []struct {
		in   []byte
		want string
	}{
		{in: nil, want: ""},
		{in: []byte{0}, want: "1"},
		{in: []byte{0, 0}, want: "11"},
		{in: []byte("abc"), want: "ZiCa"},
		{in: []byte{0xff}, want: "5Q"},
	} {
		if got := base58Encode(test.in); got != test.want {
			t.Errorf("base58Encode(%v) = %q, want %q", test.in, got, test.want)
		}
	}
}

// TestConfigureNode checks the per-node settings: its own directory and seed, a
// peer port stepped up per node, and the REST API left on for the first node only.
func TestConfigureNode(t *testing.T) {
	tests := []struct {
		index     int
		port      string
		restState string
	}{
		{index: 1, port: "7331", restState: "enable = yes"},
		{index: 2, port: "7332", restState: "enable = no"},
		{index: 3, port: "7333", restState: "enable = no"},
	}

	for _, test := range tests {
		conf, err := configureNode(sampleNodeConf, "/data/node1", "SEED", test.index)
		if err != nil {
			t.Fatalf("node %d: %v", test.index, err)
		}

		for _, want := range []string{
			`directory = "/data/node1"`,
			`seed = "SEED"`,
			"port = " + test.port,
			test.restState,
		} {
			if !strings.Contains(conf, want) {
				t.Errorf("node %d: configuration does not contain %q:\n%s", test.index, want, conf)
			}
		}

		// The REST API port is not stepped up: only the first node serves it.
		if !strings.Contains(conf, "port = 1337") {
			t.Errorf("node %d: the REST API port changed:\n%s", test.index, conf)
		}
	}
}

// TestNodeAddressOf checks that a node set up before addresses were kept gets its
// address file written again, and that a node that was never set up has none.
func TestNodeAddressOf(t *testing.T) {
	workingDir := t.TempDir()
	t.Chdir(workingDir)

	if err := os.WriteFile(filepath.Join(workingDir, nodeConfName), []byte(sampleNodeConf), 0o644); err != nil {
		t.Fatal(err)
	}

	if address := nodeAddressOf(1); address != "" {
		t.Errorf("address of an unprepared node = %q, want none", address)
	}

	if _, err := prepareNode(1); err != nil {
		t.Fatalf("prepareNode: %v", err)
	}

	want := nodeAddressOf(1)
	if want == "" {
		t.Fatal("a prepared node has no address")
	}

	if err := os.Remove(nodeAddressPath(1)); err != nil {
		t.Fatal(err)
	}

	if address := nodeAddressOf(1); address != want {
		t.Errorf("recovered address = %q, want %q", address, want)
	}
	if _, err := os.Stat(nodeAddressPath(1)); err != nil {
		t.Errorf("the address file was not written again: %v", err)
	}

	// An address file left behind by an older version (one that derived the
	// address differently) does not decide what the window shows: the address is
	// derived from the seed again and the file replaced.
	if err := os.WriteFile(nodeAddressPath(1), []byte("2q4Sah436voHvv4suuzNSgAsLorKNpKjAQB\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if address := nodeAddressOf(1); address != want {
		t.Errorf("address from a stale file = %q, want %q", address, want)
	}
	if updated, err := os.ReadFile(nodeAddressPath(1)); err != nil || strings.TrimSpace(string(updated)) != want {
		t.Errorf("the stale address file was not replaced: %q (%v)", updated, err)
	}

	// seedN.txt is the user's copy of the words; the node runs with the seed in
	// its configuration, so changing the copy must not change the address.
	if err := os.WriteFile(nodeSeedPath(1), []byte("abandon ability able about above absent absorb abstract absurd abuse access accident\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if address := nodeAddressOf(1); address != want {
		t.Errorf("address after seed1.txt changed = %q, want %q", address, want)
	}
}

// TestPrepareNode checks that the first run creates node1 with its seed and
// configuration, and that a second run leaves them alone.
func TestPrepareNode(t *testing.T) {
	// The downloaded node and the node directories share the folder the
	// application runs from.
	workingDir := t.TempDir()
	t.Chdir(workingDir)

	if err := os.WriteFile(filepath.Join(workingDir, nodeConfName), []byte(sampleNodeConf), 0o644); err != nil {
		t.Fatal(err)
	}

	if nodePrepared(1) {
		t.Fatal("node1 is reported as prepared before the first run")
	}

	dir, err := prepareNode(1)
	if err != nil {
		t.Fatalf("prepareNode: %v", err)
	}

	if !strings.HasSuffix(dir, "node1") {
		t.Errorf("node directory = %q, want a node1 directory", dir)
	}
	if !nodePrepared(1) {
		t.Error("node1 is not reported as prepared after the first run")
	}

	seedBytes, err := os.ReadFile(filepath.Join(dir, "seed1.txt"))
	if err != nil {
		t.Fatalf("read the seed: %v", err)
	}
	mnemonic := strings.TrimSpace(string(seedBytes))
	if words := strings.Fields(mnemonic); len(words) != mnemonicWords {
		t.Errorf("seed has %d words, want %d: %q", len(words), mnemonicWords, mnemonic)
	}

	confPath := filepath.Join(dir, "aint1.conf")
	conf, err := os.ReadFile(confPath)
	if err != nil {
		t.Fatalf("read the configuration: %v", err)
	}
	// The configuration holds the base58 form of the same seed.
	if want := `seed = "` + base58Encode([]byte(mnemonic)) + `"`; !strings.Contains(string(conf), want) {
		t.Errorf("the configuration does not contain %s", want)
	}
	if !strings.Contains(string(conf), dir) {
		t.Errorf("the configuration does not use %s as its directory", dir)
	}

	address, err := os.ReadFile(filepath.Join(dir, "address1.txt"))
	if err != nil {
		t.Fatalf("read the address: %v", err)
	}
	if want, _ := nodeAddress(base58Encode([]byte(mnemonic)), '7'); strings.TrimSpace(string(address)) != want {
		t.Errorf("address = %q, want %q", strings.TrimSpace(string(address)), want)
	}

	info, err := os.Stat(confPath)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("configuration mode = %v, want 0600 because it holds the seed", mode)
	}

	// A second run must keep the seed, otherwise the wallet would be lost.
	if _, err := prepareNode(1); err != nil {
		t.Fatalf("prepareNode again: %v", err)
	}
	again, err := os.ReadFile(filepath.Join(dir, "seed1.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(seedBytes) {
		t.Error("the seed was regenerated on the second run")
	}
}

// TestStartStopNode starts node 1 with a stand-in for java and then stops it.
func TestStartStopNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for java is a shell script")
	}

	workingDir := t.TempDir()
	t.Chdir(workingDir)

	previousJava := javaCommand
	t.Cleanup(func() { javaCommand = previousJava })

	nodeCache := workingDir
	for name, content := range map[string]string{
		nodeConfName: sampleNodeConf,
		nodeJarName:  "jar",
	} {
		if err := os.WriteFile(filepath.Join(nodeCache, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A stand-in for java that records its arguments and runs until it is asked
	// to stop.
	argsPath := filepath.Join(t.TempDir(), "args.txt")
	javaPath := filepath.Join(t.TempDir(), "java")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsPath + "\ntrap 'exit 0' TERM INT\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(javaPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	javaCommand = javaPath

	controller := &nodesController{}

	if err := controller.Start(1); err != nil {
		t.Fatalf("start node 1: %v", err)
	}

	// Let the stand-in record its arguments before the node is stopped.
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(argsPath); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("java was not started")
		}
		time.Sleep(10 * time.Millisecond)
	}

	status := controller.Status()[0]
	if !status.Running {
		t.Fatal("node 1 is not reported as running")
	}
	if status.Error != "" {
		t.Errorf("node 1 error = %q, want none", status.Error)
	}
	if !status.Prepared {
		t.Error("node 1 is not reported as prepared after starting it")
	}

	if err := controller.Stop(1); err != nil {
		t.Fatalf("stop node 1: %v", err)
	}
	if controller.Status()[0].Running {
		t.Error("node 1 is still reported as running after stopping it")
	}

	if _, err := os.Stat(filepath.Join(nodeDirFor(1), "aint1.conf")); err != nil {
		t.Errorf("node 1 has no configuration: %v", err)
	}

	// The node has to run with the module access its RocksDB layer needs.
	args, err := os.ReadFile(argsPath)
	if err != nil {
		t.Fatalf("read the java arguments: %v", err)
	}
	for _, want := range []string{
		"-XX:+ExitOnOutOfMemoryError",
		"--add-opens=java.base/sun.nio.ch=ALL-UNNAMED",
		"--add-opens=java.base/java.util.concurrent.atomic=ALL-UNNAMED",
		"-jar",
		filepath.Join(nodeDirFor(1), "aint1.conf"),
	} {
		if !strings.Contains(string(args), want+"\n") {
			t.Errorf("java was not given %q:\n%s", want, args)
		}
	}
}

// TestMnemonic checks that the generated seed is a valid 15 word BIP39 mnemonic:
// every word is in the wordlist and the checksum matches the entropy.
func TestMnemonic(t *testing.T) {
	if len(bip39Words) != 2048 {
		t.Fatalf("the wordlist has %d words, want 2048", len(bip39Words))
	}

	index := make(map[string]int, len(bip39Words))
	for i, word := range bip39Words {
		index[word] = i
	}

	mnemonic, err := newMnemonic()
	if err != nil {
		t.Fatalf("newMnemonic: %v", err)
	}

	words := strings.Fields(mnemonic)
	if len(words) != mnemonicWords {
		t.Fatalf("got %d words, want %d: %q", len(words), mnemonicWords, mnemonic)
	}

	// Words back to bits: 165 bits, of which the first 160 are the entropy.
	bits := make([]byte, 0, len(words)*11)
	for _, word := range words {
		value, ok := index[word]
		if !ok {
			t.Fatalf("%q is not in the BIP39 wordlist", word)
		}
		for i := 10; i >= 0; i-- {
			bits = append(bits, byte((value>>uint(i))&1))
		}
	}

	entropy := make([]byte, mnemonicEntropyBytes)
	for i := 0; i < len(entropy)*8; i++ {
		entropy[i/8] = entropy[i/8]<<1 | bits[i]
	}

	checksum := sha256.Sum256(entropy)
	for i := 0; i < mnemonicChecksumBits; i++ {
		want := (checksum[0] >> uint(7-i)) & 1
		if bits[len(entropy)*8+i] != want {
			t.Fatalf("checksum bit %d is %d, want %d: %q", i, bits[len(entropy)*8+i], want, mnemonic)
		}
	}

	other, err := newMnemonic()
	if err != nil {
		t.Fatalf("newMnemonic: %v", err)
	}
	if other == mnemonic {
		t.Error("two mnemonics came out the same")
	}
}

// fakeJava writes a stand-in for java and returns its path. The script ignores
// nothing when stubborn is false, and ignores SIGTERM when it is true.
func fakeJava(t *testing.T, stubborn bool) string {
	t.Helper()

	trap := "trap 'exit 0' TERM INT"
	if stubborn {
		trap = "trap '' TERM INT"
	}

	path := filepath.Join(t.TempDir(), "java")
	script := "#!/bin/sh\n" + trap + "\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// waitStopped waits until node index is reported as stopped.
func waitStopped(t *testing.T, controller *nodesController, index int, timeout time.Duration) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !controller.Status()[index-1].Running {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("node %d is still running", index)
}

// TestStopAll checks that quitting stops every node.
func TestStopAll(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for java is a shell script")
	}

	workingDir := t.TempDir()
	t.Chdir(workingDir)

	previousJava := javaCommand
	t.Cleanup(func() { javaCommand = previousJava })
	javaCommand = fakeJava(t, false)

	if err := os.WriteFile(filepath.Join(workingDir, nodeConfName), []byte(sampleNodeConf), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workingDir, nodeJarName), []byte("jar"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := &nodesController{}
	for index := 1; index <= nodeCount; index++ {
		if err := controller.Start(index); err != nil {
			t.Fatalf("start node %d: %v", index, err)
		}
	}

	controller.StopAll()

	for _, status := range controller.Status() {
		if status.Running {
			t.Errorf("node %d is still running after StopAll", status.Index)
		}
		if status.Error != "" {
			t.Errorf("node %d reported %q", status.Index, status.Error)
		}
	}
}

// TestStopAllKillsStubbornNode checks the fallback: a node that ignores SIGTERM
// is killed once the grace period is over.
func TestStopAllKillsStubbornNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for java is a shell script")
	}

	workingDir := t.TempDir()
	t.Chdir(workingDir)

	previousJava := javaCommand
	t.Cleanup(func() { javaCommand = previousJava })
	javaCommand = fakeJava(t, true)

	if err := os.WriteFile(filepath.Join(workingDir, nodeConfName), []byte(sampleNodeConf), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workingDir, nodeJarName), []byte("jar"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller := &nodesController{}
	if err := controller.Start(1); err != nil {
		t.Fatalf("start node 1: %v", err)
	}

	// Shorten the grace period so the test does not wait a minute for the kill.
	previousGrace := nodeStopGrace
	t.Cleanup(func() { nodeStopGrace = previousGrace })
	nodeStopGrace = 300 * time.Millisecond

	controller.StopAll()
	waitStopped(t, controller, 1, 5*time.Second)
}
