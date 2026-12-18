package aint

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// nodeCount is how many nodes the window can run side by side.
const nodeCount = 3

// javaCommand is what the nodes are started with; a variable so the tests can
// use a stand-in.
var javaCommand = "java"

// nodeStopGrace is how long a node may take to close its database and exit
// before it is killed. Quitting the application waits the same, so a node is
// only killed when it has refused to shut down for a whole minute.
var nodeStopGrace = time.Minute

// nodeRunner runs one node and remembers whether it is up.
type nodeRunner struct {
	mu       sync.Mutex
	cmd      *exec.Cmd
	running  bool
	stopping bool
	err      error
}

// nodesController owns the runners behind the window's Start/Stop buttons.
type nodesController struct {
	runners [nodeCount]nodeRunner
}

// nodes is the controller the HTTP handlers use.
var nodes = &nodesController{}

// NodeRunnerStatus is what the window shows for one node.
type NodeRunnerStatus struct {
	Index    int    `json:"index"`
	Running  bool   `json:"running"`
	Prepared bool   `json:"prepared"`
	Address  string `json:"address,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Status reports every node.
func (c *nodesController) Status() []NodeRunnerStatus {
	statuses := make([]NodeRunnerStatus, 0, nodeCount)

	for i := range c.runners {
		runner := &c.runners[i]

		runner.mu.Lock()
		status := NodeRunnerStatus{
			Index:    i + 1,
			Running:  runner.running,
			Prepared: nodePrepared(i + 1),
		}
		status.Address = nodeAddressOf(i + 1)
		if runner.err != nil {
			status.Error = runner.err.Error()
		}
		runner.mu.Unlock()

		statuses = append(statuses, status)
	}

	return statuses
}

// Start runs node index (1 based): the node directory is created and seeded on
// its first run, then the node is started in the background.
func (c *nodesController) Start(index int) error {
	if index < 1 || index > nodeCount {
		return fmt.Errorf("node %d does not exist", index)
	}

	runner := &c.runners[index-1]

	runner.mu.Lock()
	defer runner.mu.Unlock()

	if runner.running {
		return nil
	}

	dir, err := prepareNode(index)
	if err != nil {
		runner.err = err
		return err
	}

	jarPath, err := nodeJarPath()
	if err != nil {
		runner.err = err
		return err
	}

	javaPath, err := javaExecutable()
	if err != nil {
		runner.err = err
		return err
	}

	logFile, err := os.OpenFile(filepath.Join(dir, fmt.Sprintf("node%d.log", index)),
		os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		runner.err = fmt.Errorf("open the node log: %w", err)
		return runner.err
	}
	defer logFile.Close()

	confPath := filepath.Join(dir, fmt.Sprintf("aint%d.conf", index))
	cmd := exec.Command(javaPath, javaArgs(jarPath, confPath)...)
	cmd.Dir = dir
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	// No console window for the node on Windows.
	runInBackground(cmd)

	if err := cmd.Start(); err != nil {
		runner.err = fmt.Errorf("start %s: %w", javaPath, err)
		return runner.err
	}

	runner.cmd = cmd
	runner.running = true
	runner.stopping = false
	runner.err = nil

	go c.wait(index-1, cmd)

	return nil
}

// wait marks a node as stopped once its process exits.
func (c *nodesController) wait(idx int, cmd *exec.Cmd) {
	err := cmd.Wait()

	runner := &c.runners[idx]

	runner.mu.Lock()
	defer runner.mu.Unlock()

	if runner.cmd != cmd {
		return
	}

	runner.running = false
	runner.cmd = nil
	if !runner.stopping && err != nil {
		runner.err = fmt.Errorf("the node exited: %w", err)
	}
	runner.stopping = false
}

// Stop asks node index to shut down, and kills it when it does not.
func (c *nodesController) Stop(index int) error {
	if index < 1 || index > nodeCount {
		return fmt.Errorf("node %d does not exist", index)
	}

	runner := &c.runners[index-1]

	runner.mu.Lock()
	cmd := runner.cmd
	if !runner.running || cmd == nil {
		runner.mu.Unlock()
		return nil
	}
	runner.stopping = true
	runner.err = nil
	runner.mu.Unlock()

	// SIGTERM lets the node close its database; Windows does not support it, so
	// fall back to killing the process there.
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		cmd.Process.Kill()
	}

	deadline := time.Now().Add(nodeStopGrace)
	for time.Now().Before(deadline) {
		runner.mu.Lock()
		running := runner.running
		runner.mu.Unlock()
		if !running {
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	cmd.Process.Kill()
	return nil
}

var (
	// nodePortLine matches the "port = 1234" line of the network section.
	nodePortLine = regexp.MustCompile(`^(\s*)port(\s*)=(\s*)(\d+)\s*$`)
	// nodeEnableLine matches the "enable = yes" line of the REST API section.
	nodeEnableLine = regexp.MustCompile(`^(\s*)enable(\s*)=(\s*)(\S+)`)
	// nodeDirectoryLine and nodeSeedLine match the settings that are added or
	// replaced per node.
	nodeDirectoryLine = regexp.MustCompile(`^(\s*)directory(\s*)=`)
	nodeSeedLine      = regexp.MustCompile(`^(\s*)seed(\s*)=`)
)

// nodeDirFor is the directory node index lives in: node1, node2 and node3 in the
// directory the application was started from. It holds the node's
// configuration, its seed and its data.
func nodeDirFor(index int) string {
	workingDir, err := os.Getwd()
	if err != nil {
		workingDir = "."
	}
	return filepath.Join(workingDir, fmt.Sprintf("node%d", index))
}

// nodeSeedPath and nodeConfPath are the files of node index.
func nodeSeedPath(index int) string {
	return filepath.Join(nodeDirFor(index), fmt.Sprintf("seed%d.txt", index))
}

func nodeConfPath(index int) string {
	return filepath.Join(nodeDirFor(index), fmt.Sprintf("aint%d.conf", index))
}

// nodePrepared reports whether node index has been set up already: no seed file
// or configuration means it is about to run for the first time.
func nodePrepared(index int) bool {
	for _, path := range []string{nodeSeedPath(index), nodeConfPath(index)} {
		if info, err := os.Stat(path); err != nil || info.Size() == 0 {
			return false
		}
	}
	return true
}

// nodeJarPath is the node jar downloaded by the window.
func nodeJarPath() (string, error) {
	dir, err := nodeDir()
	if err != nil {
		return "", err
	}

	path := filepath.Join(dir, nodeJarName)
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("the node is not downloaded yet: %w", err)
	}
	return path, nil
}

// prepareNode makes sure node index has its directory, its seed and its own
// configuration, generating them when they are missing (first run), and returns
// the directory.
func prepareNode(index int) (string, error) {
	dir := nodeDirFor(index)

	if nodePrepared(index) {
		return dir, nil
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}

	sample, err := readNodeConfigTemplate()
	if err != nil {
		return "", err
	}

	// The seed is a 15 word mnemonic, shown in seedN.txt and stored in the
	// configuration the way the node expects it: base58 of the same seed.
	mnemonic, err := newMnemonic()
	if err != nil {
		return "", err
	}

	if err := os.WriteFile(nodeSeedPath(index), []byte(mnemonic+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write the seed: %w", err)
	}

	// The node reads the seed base58 encoded from its configuration.
	seed := base58Encode([]byte(mnemonic))

	conf, err := configureNode(sample, dir, seed, index)
	if err != nil {
		return "", err
	}

	// The configuration holds the seed, so keep it private as well.
	if err := os.WriteFile(nodeConfPath(index), []byte(conf), 0o600); err != nil {
		return "", fmt.Errorf("write the configuration: %w", err)
	}

	// The address is only shown in the window, so a failure to derive it must not
	// keep the node from starting.
	if err := writeNodeAddress(index, seed, conf); err != nil {
		log.Printf("node %d: %v", index, err)
	}

	return dir, nil
}

// readNodeConfigTemplate reads the aint.conf downloaded with the node.
func readNodeConfigTemplate() (string, error) {
	dir, err := nodeDir()
	if err != nil {
		return "", err
	}

	conf, err := os.ReadFile(filepath.Join(dir, nodeConfName))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", nodeConfName, err)
	}
	return string(conf), nil
}

// configureNode returns conf set up for node index: its own data directory and
// seed, its own peer port so the three nodes can run side by side, and - since
// only the first node serves the REST API - the REST API disabled on the others.
func configureNode(conf, dir, seed string, index int) (string, error) {
	lines := strings.Split(conf, "\n")

	var (
		out      = make([]string, 0, len(lines)+3)
		sections []string
		haveDir  bool
		haveSeed bool
		haveRest bool
	)

	current := func() string {
		if len(sections) == 0 {
			return ""
		}
		return sections[len(sections)-1]
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Give the REST API block the setting it lacks, right before it closes.
		if trimmed == "}" && current() == "rest-api" && index > 1 && !haveRest {
			out = append(out, "    enable = no")
			haveRest = true
		}

		switch {
		case nodeEnableLine.MatchString(line) && current() == "rest-api" && index > 1:
			match := nodeEnableLine.FindStringSubmatch(line)
			out = append(out, fmt.Sprintf("%senable%s=%sno", match[1], match[2], match[3]))
			haveRest = true

		case nodeDirectoryLine.MatchString(line) && current() == "aint" && !haveDir:
			out = append(out, fmt.Sprintf(`  directory = %q`, dir))
			haveDir = true

		case nodeSeedLine.MatchString(line) && current() == "wallet" && !haveSeed:
			out = append(out, fmt.Sprintf(`    seed = %q`, seed))
			haveSeed = true

		case nodePortLine.MatchString(line) && current() == "network":
			match := nodePortLine.FindStringSubmatch(line)
			port, err := strconv.Atoi(match[4])
			if err != nil {
				return "", fmt.Errorf("read the port from %q: %w", trimmed, err)
			}
			out = append(out, fmt.Sprintf("%sport%s=%s%d", match[1], match[2], match[3], port+index-1))

		default:
			out = append(out, line)
		}

		// Remember which block the next lines belong to.
		switch {
		case strings.HasSuffix(trimmed, "{"):
			sections = append(sections, strings.TrimSpace(strings.TrimSuffix(trimmed, "{")))
		case trimmed == "}":
			if len(sections) > 0 {
				sections = sections[:len(sections)-1]
			}
		}

		// Add the per-node settings as soon as their block opens, since the
		// template only mentions them in comments.
		if trimmed == "aint {" && !haveDir {
			out = append(out, fmt.Sprintf(`  directory = %q`, dir))
			haveDir = true
		}
		if trimmed == "wallet {" && !haveSeed {
			out = append(out, fmt.Sprintf(`    seed = %q`, seed))
			haveSeed = true
		}
	}

	if !haveDir || !haveSeed {
		return "", errors.New("the node configuration has no aint or wallet block")
	}

	return strings.Join(out, "\n"), nil
}

// javaArgs is the command line the node runs with: the JVM options its own
// docker/entrypoint.sh uses (RocksDB reaches into sun.nio.ch, which Java 17+
// only allows when the package is opened) and the configuration file, which the
// node takes as its only argument.
func javaArgs(jarPath, confPath string) []string {
	return []string{
		"-XX:+ExitOnOutOfMemoryError",
		"--add-opens=java.base/java.util.concurrent.atomic=ALL-UNNAMED",
		"--add-opens=java.base/sun.nio.ch=ALL-UNNAMED",
		"-jar", jarPath,
		confPath,
	}
}

// StopAll asks every running node to shut down at the same time and waits
// nodeStopGrace for them to exit, killing only the ones that are still there
// afterwards. It is used when the application quits, so no node is left running
// behind it.
func (c *nodesController) StopAll() {
	var stopping sync.WaitGroup

	for i := range c.runners {
		stopping.Add(1)
		go func(index int) {
			defer stopping.Done()
			if err := c.Stop(index); err != nil {
				log.Printf("stop node %d: %v", index, err)
			}
		}(i + 1)
	}

	done := make(chan struct{})
	go func() {
		stopping.Wait()
		close(done)
	}()

	select {
	case <-done:
		return
	case <-time.After(nodeStopGrace):
		log.Printf("the nodes did not stop within %s; killing them", nodeStopGrace)
	}

	for i := range c.runners {
		c.kill(i + 1)
	}
}

// kill stops node index the hard way, for a node that ignored the request to
// shut down.
func (c *nodesController) kill(index int) {
	runner := &c.runners[index-1]

	runner.mu.Lock()
	cmd := runner.cmd
	// The node is being stopped on purpose, so a killed process is no error.
	runner.stopping = true
	runner.mu.Unlock()

	if cmd != nil {
		cmd.Process.Kill()
	}
}

// nodeAddressPath is the file holding node index's address.
func nodeAddressPath(index int) string {
	return filepath.Join(nodeDirFor(index), fmt.Sprintf("address%d.txt", index))
}

// addressFromConfig derives the address of the node whose configuration is conf,
// from the seed the node itself uses.
func addressFromConfig(seed, conf string) (string, error) {
	chainID, err := chainIDFromConfig(conf)
	if err != nil {
		return "", err
	}
	return nodeAddress(seed, chainID)
}

// storeNodeAddress writes address to node index's address file.
func storeNodeAddress(index int, address string) error {
	if err := os.WriteFile(nodeAddressPath(index), []byte(address+"\n"), 0o644); err != nil {
		return fmt.Errorf("write the address: %w", err)
	}
	return nil
}

// writeNodeAddress stores the address of node index, derived from its seed.
func writeNodeAddress(index int, seed, conf string) error {
	address, err := addressFromConfig(seed, conf)
	if err != nil {
		return fmt.Errorf("derive the address of node %d: %w", index, err)
	}
	return storeNodeAddress(index, address)
}

// nodeAddressOf returns the address of node index, or "" when the node has not
// been set up yet. The address is derived from the seed in the node's
// configuration on every call, since that is the seed the node runs with, so
// addressN.txt never decides what the window shows: a file left behind by an
// older version, or one written before the seed changed, is replaced.
func nodeAddressOf(index int) string {
	conf, err := os.ReadFile(nodeConfPath(index))
	if err != nil {
		return ""
	}

	seed, err := seedFromConfig(string(conf))
	if err != nil {
		// The node has no seed to derive an address from, e.g. because it will
		// generate one on its first start.
		return ""
	}

	address, err := addressFromConfig(seed, string(conf))
	if err != nil {
		log.Printf("node %d: %v", index, err)
		return ""
	}

	// Keep addressN.txt in step with the seed, so the copy next to the node stays
	// right; the window shows the derived address either way.
	if cached, err := os.ReadFile(nodeAddressPath(index)); err != nil || strings.TrimSpace(string(cached)) != address {
		if err := storeNodeAddress(index, address); err != nil {
			log.Printf("node %d: %v", index, err)
		}
	}

	return address
}
