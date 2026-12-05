//go:build !dev

// OpenTerm 对此文件作了修改。

package main

import (
	"testing"

	"openterm/internal/buildinfo"
)

// A plain go run is a release build even when it comes from a development tree.
func TestPlainBuildKeepsReleaseIdentity(t *testing.T) {
	if buildinfo.ProductName != "OpenTerm" || mainWindowTitle() != "OpenTerm" {
		t.Fatalf("ProductName = %q, window title = %q", buildinfo.ProductName, mainWindowTitle())
	}
}
