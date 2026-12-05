//go:build darwin || windows || linux

package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"openterm/internal/i18n"
)

func TestXterminalNativePasteAfterCancelingPicker(t *testing.T) {
	root := xterminalTestFolder(t)
	options := freshOptions(t)
	var groupErr error
	options.OpenDirectory = func(app.OpenDirectoryOptions) (string, error) { return root, groupErr }
	options.OpenFiles = func(app.OpenFileOptions) ([]string, error) { return nil, app.ErrCanceled }
	state := newTestState(t, options)
	state.setLanguage(i18n.Chinese)
	state.Click(hitImportSessions)
	view, err := headless.Open(state.WindowConfig(app.Config{
		Width: 960, Height: 650, Tree: Tree(), Paint: state.Paint,
		OnPointer: state.Pointer, OnKey: state.Key, OnShortcut: state.Shortcut,
	}), nil, headless.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer view.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(view.Rest())
	m := state.messages.Tools
	// The Windows export can omit authType. The clipboard belongs to the
	// headless window, not the system.
	const export = "host=one.test port=22 user=dev password=\"test only\" title=\"开发环境\" groupId=prod\r\n" +
		"host=two.test authType=askEveryTime groupId=unknown"
	view.Driver().SetClipboard(export)
	must(view.ClickLabel(m.ImportXterminalExport))
	must(view.Rest())
	field := hitFormFieldList.At(0)
	snap := view.Snapshot()
	hit, ok := hitByIDSnapshot(snap.Hits, field)
	if !ok || !hit.Multiline || !hit.Secure || snap.Focused != field || state.form.value(0) != "" {
		t.Fatal("the source did not open an empty, focused, masked multiline editor")
	}
	must(view.ClickLabel(m.ImportXterminalFromFile))
	must(view.Rest())
	if view.Snapshot().Focused != field {
		t.Fatal("canceling the file picker did not return the keyboard to the paste field")
	}
	handled, err := view.Driver().ShortcutChord(gfx.ModifierControl, 'v')
	must(err)
	if !handled || state.form.value(0) != export {
		t.Fatal("Ctrl+V did not deliver the complete export to the masked editor")
	}
	must(view.ClickLabel(m.ImportXterminalPreview))
	must(view.Rest())
	if state.modal != modalSessionImportPreview || len(state.sessionImport.plan.hosts) != 2 || state.sessionImport.eligible != 1 || len(state.hosts) != 0 {
		t.Fatal("multiline paste did not reach the preview intact and without committing")
	}
	choose := func() {
		must(view.ClickLabel(m.ImportXterminalGroupsChoose))
		must(view.Rest())
	}
	choose()
	groupErr = app.ErrCanceled
	choose() // returning from another picker keeps the previous match
	if state.modal != modalSessionImportPreview || len(state.sessionImport.plan.groupFills) != 1 || len(state.hosts) != 0 {
		t.Fatal("selecting a group source changed hosts or lost the preview on cancel")
	}
	must(view.ClickLabel(m.ImportConnectionsOnly))
	must(view.Rest())
	if len(state.hosts) != 2 || state.hosts[0].Address != "one.test" || state.hosts[0].Group != "Clients/Production" || state.hosts[1].Group != "" {
		t.Fatal("the selected subset did not get only the matching group")
	}
	if _, found := vaultValue(t, state, hostSecretName(state.hosts[0].CatalogID, hostPasswordPart)); found {
		t.Fatal("resolving groups implicitly saved passwords")
	}
}
