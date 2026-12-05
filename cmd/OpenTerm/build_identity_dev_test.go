//go:build dev

// OpenTerm 对此文件作了修改。

package main

import (
	"testing"

	"openterm/internal/buildinfo"
)

func TestDevBuildUsesDevelopmentIdentity(t *testing.T) {
	if buildinfo.ProductName != "OpenTerm Dev" || mainWindowTitle() != "OpenTerm Dev" {
		t.Fatalf("ProductName = %q, window title = %q", buildinfo.ProductName, mainWindowTitle())
	}
}
