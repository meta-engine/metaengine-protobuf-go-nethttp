// Command metaengine-protobuf-go-nethttp launches the MetaEngine Protobuf -> Go (net/http)
// generator. The generator itself is a self-contained native binary published on GitHub
// Releases; this thin Go launcher exists so that `go install` works for a tool that is not
// written in Go. On first run it downloads the platform binary for its own version, verifies
// it against the release checksums, caches it under the user cache dir, and execs it —
// forwarding all arguments unchanged.
//
// Every failure is surfaced loudly (non-zero exit); there is no silent fallback.
//
// Test/mirror overrides:
//
//	METAENGINE_PROTOBUF_GO_NETHTTP_VERSION   pin the engine version (default: build version)
//	METAENGINE_PROTOBUF_GO_NETHTTP_BASE_URL  override the release base URL (http(s):// or file://)
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
)

const (
	repo           = "meta-engine/metaengine-protobuf-go-nethttp"
	binaryBase     = "metaengine-protobuf-go-nethttp"
	defaultVersion = "1.0.0"
	versionEnv     = "METAENGINE_PROTOBUF_GO_NETHTTP_VERSION"
	baseURLEnv     = "METAENGINE_PROTOBUF_GO_NETHTTP_BASE_URL"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, binaryBase+": "+err.Error())
		os.Exit(1)
	}
}

func run(args []string) error {
	version := resolveVersion()
	asset, err := assetNameFor(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	bin, err := ensureBinary(version, asset)
	if err != nil {
		return err
	}
	return execBinary(bin, args)
}

// resolveVersion prefers an explicit env override, then the module version baked in by
// `go install module@vX.Y.Z`, then the compiled-in default (used during local `go run`).
func resolveVersion() string {
	if v := strings.TrimSpace(os.Getenv(versionEnv)); v != "" {
		return normalizeVersion(v)
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		if v := bi.Main.Version; v != "" && v != "(devel)" {
			return normalizeVersion(v)
		}
	}
	return normalizeVersion(defaultVersion)
}

func normalizeVersion(v string) string { return strings.TrimPrefix(strings.TrimSpace(v), "v") }

func binaryFileName() string {
	if runtime.GOOS == "windows" {
		return binaryBase + ".exe"
	}
	return binaryBase
}

// assetNameFor maps a GOOS/GOARCH to the release archive name produced by the pipeline.
func assetNameFor(goos, goarch string) (string, error) {
	supported := map[string]bool{
		"darwin/amd64":  true,
		"darwin/arm64":  true,
		"linux/amd64":   true,
		"linux/arm64":   true,
		"windows/amd64": true,
	}
	key := goos + "/" + goarch
	if !supported[key] {
		return "", fmt.Errorf("unsupported platform %s (supported: darwin/amd64, darwin/arm64, linux/amd64, linux/arm64, windows/amd64)", key)
	}
	if goos == "windows" {
		return fmt.Sprintf("%s_%s_%s.zip", binaryBase, goos, goarch), nil
	}
	return fmt.Sprintf("%s_%s_%s.tar.gz", binaryBase, goos, goarch), nil
}

func releaseBase(version string) string {
	if b := strings.TrimSpace(os.Getenv(baseURLEnv)); b != "" {
		return strings.TrimRight(b, "/")
	}
	return fmt.Sprintf("https://github.com/%s/releases/download/v%s", repo, version)
}

func ensureBinary(version, asset string) (string, error) {
	cacheRoot, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate user cache dir: %w", err)
	}
	dir := filepath.Join(cacheRoot, binaryBase, version)
	dest := filepath.Join(dir, binaryFileName())
	if fi, err := os.Stat(dest); err == nil && fi.Mode().IsRegular() {
		return dest, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}

	base := releaseBase(version)
	sums, err := download(base + "/checksums.txt")
	if err != nil {
		return "", fmt.Errorf("download checksums.txt: %w", err)
	}
	want, err := checksumFor(string(sums), asset)
	if err != nil {
		return "", err
	}
	archive, err := download(base + "/" + asset)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", asset, err)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != want {
		return "", fmt.Errorf("checksum mismatch for %s (got %s, want %s)", asset, got, want)
	}

	tmp := dest + ".tmp"
	if err := extractBinary(archive, asset, binaryFileName(), tmp); err != nil {
		return "", err
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tmp, 0o755); err != nil {
			return "", err
		}
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func download(rawurl string) ([]byte, error) {
	if rest, ok := strings.CutPrefix(rawurl, "file://"); ok {
		return os.ReadFile(rest)
	}
	resp, err := http.Get(rawurl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", rawurl, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// checksumFor parses `shasum -a 256` output ("<hex>  <filename>") and returns the digest
// for the given asset.
func checksumFor(sums, asset string) (string, error) {
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if filepath.Base(fields[1]) == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("no checksum entry for %s in checksums.txt", asset)
}

func extractBinary(archive []byte, asset, wantName, dest string) error {
	if strings.HasSuffix(asset, ".zip") {
		return extractFromZip(archive, wantName, dest)
	}
	return extractFromTarGz(archive, wantName, dest)
}

func extractFromTarGz(archive []byte, wantName, dest string) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == wantName {
			return writeFile(dest, tr)
		}
	}
	return fmt.Errorf("binary %s not found in archive", wantName)
}

func extractFromZip(archive []byte, wantName, dest string) error {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if filepath.Base(f.Name) == wantName {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			return writeFile(dest, rc)
		}
	}
	return fmt.Errorf("binary %s not found in archive", wantName)
}

func writeFile(dest string, r io.Reader) error {
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func execBinary(bin string, args []string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			os.Exit(ee.ExitCode())
		}
		return fmt.Errorf("run generator: %w", err)
	}
	return nil
}
