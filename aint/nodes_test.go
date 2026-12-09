package aint

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// sampleNodeConf mirrors the shape of the aint.conf the node ships with.
const sampleNodeConf = `aint {
  # directory = "/var/lib/aint"

  wallet {
    # seed = ""
    password = ""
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

// TestPrepareNode checks that the first run creates node1 with its seed and
// configuration, and that a second run leaves them alone.
func TestPrepareNode(t *testing.T) {
	cacheDir := t.TempDir()
	t.Chdir(t.TempDir())

	previous := userCacheDir
	t.Cleanup(func() { userCacheDir = previous })
	userCacheDir = func() (string, error) { return cacheDir, nil }

	if err := os.MkdirAll(filepath.Join(cacheDir, "aint-desktop", "node"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheDir, "aint-desktop", "node", nodeConfName), []byte(sampleNodeConf), 0o644); err != nil {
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
	seed := strings.TrimSpace(string(seedBytes))
	if len(seed) < 64 {
		t.Errorf("seed %q looks too short for 64 random bytes in base58", seed)
	}
	for _, c := range seed {
		if !strings.ContainsRune(base58Alphabet, c) {
			t.Fatalf("seed %q contains %q, which is not base58", seed, c)
		}
	}

	confPath := filepath.Join(dir, "aint1.conf")
	conf, err := os.ReadFile(confPath)
	if err != nil {
		t.Fatalf("read the configuration: %v", err)
	}
	if !strings.Contains(string(conf), `seed = "`+seed+`"`) {
		t.Error("the configuration does not contain the seed")
	}
	if !strings.Contains(string(conf), dir) {
		t.Errorf("the configuration does not use %s as its directory", dir)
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

	cacheDir := t.TempDir()
	t.Chdir(t.TempDir())

	previousCache, previousJava := userCacheDir, javaCommand
	t.Cleanup(func() {
		userCacheDir = previousCache
		javaCommand = previousJava
	})
	userCacheDir = func() (string, error) { return cacheDir, nil }

	nodeCache := filepath.Join(cacheDir, "aint-desktop", "node")
	if err := os.MkdirAll(nodeCache, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		nodeConfName: sampleNodeConf,
		nodeJarName:  "jar",
	} {
		if err := os.WriteFile(filepath.Join(nodeCache, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A stand-in for java that runs until it is asked to stop.
	javaPath := filepath.Join(t.TempDir(), "java")
	script := "#!/bin/sh\ntrap 'exit 0' TERM INT\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(javaPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	javaCommand = javaPath

	controller := &nodesController{}

	if err := controller.Start(1); err != nil {
		t.Fatalf("start node 1: %v", err)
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
}
