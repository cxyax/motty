// OpenTerm 对此文件作了修改。

package workbench

import "testing"

// The sidebar keeps the OpenTerm wordmark in development and release builds.
func TestSidebarHeaderKeepsTheProductWordmarkInEveryBuild(t *testing.T) {
	state := newTestState(t, testOptions(t))
	_, texts := paintedTexts(state)
	if contains(texts, "OpenTerm Dev") {
		t.Fatalf("the sidebar header renames the product: %q", texts)
	}
}
