package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPackageNamesIncludesLowercaseReleaseAssets(t *testing.T) {
	dir := t.TempDir()
	want := []string{
		"openterm-0.4.63-darwin-arm64.zip",
		"openterm-0.4.63-linux-amd64.tar.gz",
		"openterm-0.4.63-windows-amd64-setup.exe",
		"openterm_0.4.63_amd64.deb",
	}
	for _, name := range append(want, "CHECKSUMS", "openterm_notes.txt", "motty-0.4.63-windows-amd64.zip") {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := packageNames(dir)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("packageNames = %v, %v; want %v", got, err, want)
	}
}
