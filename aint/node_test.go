package aint

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeNodeRelease replaces GitHub with a server that offers one aint release -
// the node jar, aint.conf and the ride-runner jar, which must be ignored - and
// points the download manager at it and at cacheDir. It returns the jar and
// configuration contents.
func fakeNodeRelease(t *testing.T, cacheDir string) (jar, conf []byte) {
	t.Helper()

	jar = bytes.Repeat([]byte("jar!"), 4096)
	conf = []byte("# Aint node configuration.\n")

	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	mux.HandleFunc("/repos/aint-coin/aint/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("the release request carries no User-Agent")
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"tag_name": "v1.0.3",
			"assets": []releaseAsset{
				{Name: "aint-ride-runner-all-1.0.3.jar", URL: server.URL + "/ride-runner.jar", Size: 16},
				{Name: "aint-all-1.0.3.jar", URL: server.URL + "/aint-all.jar", Size: int64(len(jar))},
				{Name: "aint.conf", URL: server.URL + "/aint.conf", Size: int64(len(conf))},
			},
		})
	})
	mux.HandleFunc("/aint-all.jar", func(w http.ResponseWriter, r *http.Request) {
		w.Write(jar)
	})
	mux.HandleFunc("/aint.conf", func(w http.ResponseWriter, r *http.Request) {
		w.Write(conf)
	})
	mux.HandleFunc("/ride-runner.jar", func(w http.ResponseWriter, r *http.Request) {
		t.Error("the ride-runner jar was downloaded")
	})

	previousBase := githubAPIBase
	t.Cleanup(func() { githubAPIBase = previousBase })
	githubAPIBase = server.URL

	// The node is downloaded into the folder the application runs from.
	t.Chdir(cacheDir)

	return jar, conf
}

// TestLatestNodeAssets checks that the node jar and configuration are picked out
// of the release without confusing them with the ride-runner jar.
func TestLatestNodeAssets(t *testing.T) {
	jar, conf := fakeNodeRelease(t, t.TempDir())

	gotJar, gotConf, err := latestNodeAssets(context.Background())
	if err != nil {
		t.Fatalf("latestNodeAssets: %v", err)
	}
	if gotJar.Name != "aint-all-1.0.3.jar" {
		t.Errorf("jar = %q, want aint-all-1.0.3.jar", gotJar.Name)
	}
	if gotJar.Size != int64(len(jar)) {
		t.Errorf("jar size = %d, want %d", gotJar.Size, len(jar))
	}
	if gotConf.Name != nodeConfName {
		t.Errorf("conf = %q, want %q", gotConf.Name, nodeConfName)
	}
	if gotConf.Size != int64(len(conf)) {
		t.Errorf("conf size = %d, want %d", gotConf.Size, len(conf))
	}
}

// TestNodeManagerDownload downloads the node and checks the files, the reported
// progress and the installed state.
func TestNodeManagerDownload(t *testing.T) {
	cacheDir := t.TempDir()
	jar, conf := fakeNodeRelease(t, cacheDir)

	manager := &nodeManager{}
	if err := manager.run(context.Background()); err != nil {
		t.Fatalf("run: %v", err)
	}

	dir := cacheDir
	for name, want := range map[string][]byte{nodeJarName: jar, nodeConfName: conf} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s = %d bytes, want %d", name, len(got), len(want))
		}
	}

	status := manager.Status()
	if !status.Installed {
		t.Error("the node is not reported as installed")
	}
	if status.Downloaded != status.Total {
		t.Errorf("downloaded %d bytes, want the %d announced", status.Downloaded, status.Total)
	}
	if status.Total <= 0 {
		t.Errorf("total = %d, want the size of the release assets", status.Total)
	}
	if status.Downloading {
		t.Error("the download is still reported as running")
	}
	if status.Error != "" {
		t.Errorf("error = %q, want none", status.Error)
	}
}

// TestNodeInstalled checks the "already downloaded" test the window relies on.
func TestNodeInstalled(t *testing.T) {
	cacheDir := t.TempDir()
	t.Chdir(cacheDir)

	dir := cacheDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if nodeInstalled() {
		t.Fatal("an empty node directory is reported as installed")
	}

	if err := os.WriteFile(filepath.Join(dir, nodeJarName), []byte("jar"), 0o644); err != nil {
		t.Fatal(err)
	}
	if nodeInstalled() {
		t.Error("a node without its configuration is reported as installed")
	}

	if err := os.WriteFile(filepath.Join(dir, nodeConfName), []byte("conf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !nodeInstalled() {
		t.Error("a complete node is not reported as installed")
	}
}

// TestNodeWriteError checks that a read-only folder is explained in the window
// instead of surfacing a bare "access denied".
func TestNodeWriteError(t *testing.T) {
	permission := nodeWriteError("/opt/aint-desktop", fs.ErrPermission)
	if !strings.Contains(permission.Error(), "not allowed to write to /opt/aint-desktop") {
		t.Errorf("permission error = %q", permission)
	}
	if !strings.Contains(permission.Error(), "administrator") {
		t.Errorf("permission error does not say what to do: %q", permission)
	}

	other := nodeWriteError("/tmp/x", errors.New("disk full"))
	if !strings.Contains(other.Error(), "disk full") {
		t.Errorf("other error = %q", other)
	}
}
