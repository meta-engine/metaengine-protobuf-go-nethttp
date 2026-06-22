package main

import (
	"strings"
	"testing"
)

func TestAssetNameFor(t *testing.T) {
	cases := map[string]string{
		"darwin/arm64":  "metaengine-protobuf-go-nethttp_darwin_arm64.tar.gz",
		"darwin/amd64":  "metaengine-protobuf-go-nethttp_darwin_amd64.tar.gz",
		"linux/amd64":   "metaengine-protobuf-go-nethttp_linux_amd64.tar.gz",
		"linux/arm64":   "metaengine-protobuf-go-nethttp_linux_arm64.tar.gz",
		"windows/amd64": "metaengine-protobuf-go-nethttp_windows_amd64.zip",
	}
	for plat, want := range cases {
		parts := strings.SplitN(plat, "/", 2)
		got, err := assetNameFor(parts[0], parts[1])
		if err != nil {
			t.Fatalf("%s: unexpected error %v", plat, err)
		}
		if got != want {
			t.Errorf("%s: got %q want %q", plat, got, want)
		}
	}
	if _, err := assetNameFor("plan9", "386"); err == nil {
		t.Error("expected error for unsupported platform plan9/386")
	}
}

func TestNormalizeVersion(t *testing.T) {
	for in, want := range map[string]string{
		"v0.0.2":  "0.0.2",
		"0.0.2":   "0.0.2",
		" v1.2.3": "1.2.3",
	} {
		if got := normalizeVersion(in); got != want {
			t.Errorf("normalizeVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestChecksumFor(t *testing.T) {
	sums := "abc123  metaengine-protobuf-go-nethttp_darwin_arm64.tar.gz\n" +
		"def456  metaengine-protobuf-go-nethttp_linux_amd64.tar.gz\n"
	got, err := checksumFor(sums, "metaengine-protobuf-go-nethttp_darwin_arm64.tar.gz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "abc123" {
		t.Errorf("got %q want abc123", got)
	}
	if _, err := checksumFor(sums, "missing.tar.gz"); err == nil {
		t.Error("expected error for missing asset")
	}
}
