// OpenTerm 对此文件作了修改。

package buildinfo

import "testing"

func TestProductNameMatchesTheBuildTag(t *testing.T) {
	want := "OpenTerm"
	if Development {
		want = "OpenTerm Dev"
	}
	if ProductName != want || Development != developmentBuild {
		t.Fatalf("ProductName = %q, want %q; Development = %t, want %t",
			ProductName, want, Development, developmentBuild)
	}
}
