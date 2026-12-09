package aint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The window offers to download the Aint node from the latest aint-coin/aint
// release: the jar runs the node and aint.conf is its configuration.
const (
	nodeJarName  = "aint-all.jar"
	nodeConfName = "aint.conf"

	// aintRepository is the GitHub repository that publishes the node.
	aintRepository = "aint-coin/aint"

	// nodeUserAgent identifies the application to GitHub, which rejects
	// requests that do not send a User-Agent.
	nodeUserAgent = "aint-desktop"
)

// The GitHub API and the user data directory are variables so the tests can
// point them at a fake server and a temporary directory.
var (
	githubAPIBase = "https://api.github.com"
	userCacheDir  = os.UserCacheDir
)

// nodeDir is the directory the node is downloaded into. It is a per-user
// directory because the folder the application is installed in (Program Files,
// /opt/...) is not writable for the user the window runs as.
func nodeDir() (string, error) {
	base, err := userCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate the user data directory: %w", err)
	}
	return filepath.Join(base, "aint-desktop", "node"), nil
}

// NodeStatus is what the window shows about the node.
type NodeStatus struct {
	Installed   bool   `json:"installed"`
	Downloading bool   `json:"downloading"`
	Downloaded  int64  `json:"downloaded"`
	Total       int64  `json:"total"`
	Error       string `json:"error,omitempty"`
}

// nodeManager owns the one download the window can start.
type nodeManager struct {
	mu          sync.Mutex
	downloading bool
	downloaded  int64
	total       int64
	err         error
}

// nodeState is the download manager used by the HTTP handlers.
var nodeState = &nodeManager{}

// Status reports whether the node is downloaded and how far a download is.
func (m *nodeManager) Status() NodeStatus {
	installed := nodeInstalled()

	m.mu.Lock()
	defer m.mu.Unlock()

	status := NodeStatus{
		Installed:   installed,
		Downloading: m.downloading,
		Downloaded:  m.downloaded,
		Total:       m.total,
	}
	if m.err != nil {
		status.Error = m.err.Error()
	}
	return status
}

// Start begins downloading the node, unless a download is already running. The
// download keeps going if the window is closed.
func (m *nodeManager) Start() bool {
	m.mu.Lock()
	if m.downloading {
		m.mu.Unlock()
		return false
	}
	m.downloading = true
	m.downloaded = 0
	m.total = 0
	m.err = nil
	m.mu.Unlock()

	go func() {
		err := m.run(context.Background())

		m.mu.Lock()
		m.downloading = false
		m.err = err
		m.mu.Unlock()
	}()

	return true
}

// run downloads the node jar and the configuration into the node directory.
func (m *nodeManager) run(ctx context.Context) error {
	dir, err := nodeDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}

	jar, conf, err := latestNodeAssets(ctx)
	if err != nil {
		return err
	}
	m.setTotal(jar.Size + conf.Size)

	files := []struct{ url, name string }{
		{jar.URL, nodeJarName},
		{conf.URL, nodeConfName},
	}
	for _, file := range files {
		if err := m.download(ctx, file.url, filepath.Join(dir, file.name)); err != nil {
			return err
		}
	}

	return nil
}

// download streams url into path, publishing the progress as it goes, and only
// puts the file in place once it is complete.
func (m *nodeManager) download(ctx context.Context, url, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", nodeUserAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", url, resp.Status)
	}

	partial := path + ".part"
	file, err := os.Create(partial)
	if err != nil {
		return fmt.Errorf("create %s: %w", partial, err)
	}

	_, copyErr := m.copyProgress(file, resp.Body)
	closeErr := file.Close()
	if copyErr != nil {
		os.Remove(partial)
		return fmt.Errorf("download %s: %w", url, copyErr)
	}
	if closeErr != nil {
		os.Remove(partial)
		return fmt.Errorf("write %s: %w", partial, closeErr)
	}

	if err := os.Rename(partial, path); err != nil {
		os.Remove(partial)
		return fmt.Errorf("store %s: %w", path, err)
	}
	return nil
}

// copyProgress copies src to dst, adding every chunk to the reported progress.
func (m *nodeManager) copyProgress(dst io.Writer, src io.Reader) (int64, error) {
	buffer := make([]byte, 64*1024)

	var written int64
	for {
		n, err := src.Read(buffer)
		if n > 0 {
			if _, writeErr := dst.Write(buffer[:n]); writeErr != nil {
				return written, writeErr
			}
			written += int64(n)
			m.addProgress(int64(n))
		}
		if errors.Is(err, io.EOF) {
			return written, nil
		}
		if err != nil {
			return written, err
		}
	}
}

// setTotal publishes the size of the download.
func (m *nodeManager) setTotal(total int64) {
	m.mu.Lock()
	m.total = total
	m.mu.Unlock()
}

// addProgress publishes the number of bytes downloaded so far.
func (m *nodeManager) addProgress(n int64) {
	m.mu.Lock()
	m.downloaded += n
	m.mu.Unlock()
}

// nodeInstalled reports whether both node files have already been downloaded.
func nodeInstalled() bool {
	dir, err := nodeDir()
	if err != nil {
		return false
	}

	for _, name := range []string{nodeJarName, nodeConfName} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.Size() == 0 {
			return false
		}
	}
	return true
}

// releaseAsset is one asset of a GitHub release.
type releaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// latestNodeAssets asks GitHub for the latest aint release and returns its node
// jar and configuration. The jar is published as aint-all-<version>.jar, so its
// URL has to be looked up instead of built.
func latestNodeAssets(ctx context.Context) (jar, conf releaseAsset, err error) {
	apiURL := githubAPIBase + "/repos/" + aintRepository + "/releases/latest"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return jar, conf, err
	}
	req.Header.Set("User-Agent", nodeUserAgent)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return jar, conf, fmt.Errorf("query the latest aint release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return jar, conf, fmt.Errorf("query the latest aint release: %s", resp.Status)
	}

	var release struct {
		TagName string         `json:"tag_name"`
		Assets  []releaseAsset `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return jar, conf, fmt.Errorf("read the latest aint release: %w", err)
	}

	for _, asset := range release.Assets {
		switch {
		case strings.HasPrefix(asset.Name, "aint-all-") && strings.HasSuffix(asset.Name, ".jar"):
			jar = asset
		case asset.Name == nodeConfName:
			conf = asset
		}
	}

	if jar.URL == "" {
		return jar, conf, fmt.Errorf("the latest aint release (%s) has no aint-all-*.jar", release.TagName)
	}
	if conf.URL == "" {
		return jar, conf, fmt.Errorf("the latest aint release (%s) has no %s", release.TagName, nodeConfName)
	}
	return jar, conf, nil
}
