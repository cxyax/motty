//go:build darwin || windows || linux

package workbench

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/text"
	"openterm/internal/i18n"
)

func openQuickTestView(t *testing.T, state *State, width, height int) *headless.Session {
	t.Helper()
	view, err := headless.Open(state.WindowConfig(app.Config{
		Width: width, Height: height, Tree: Tree(), Paint: state.Paint,
		OnPointer: state.Pointer, OnKey: state.Key, OnShortcut: state.Shortcut,
		OnScroll: state.Scroll, OnResize: state.Resize, OnFileDrop: state.FileDrop,
	}), nil, headless.Options{Scale: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.Close)
	if err := view.Rest(); err != nil {
		t.Fatal(err)
	}
	return view
}

func quickTestClick(t *testing.T, view *headless.Session, id gfx.ID) {
	t.Helper()
	hit, ok := hitByIDSnapshot(view.Snapshot().Hits, id)
	if !ok || hit.Disabled {
		t.Fatalf("missing or disabled control %s", tree.Text(id))
	}
	if err := view.Click(hit.Bounds.X+hit.Bounds.Width/2, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	if err := view.Rest(); err != nil {
		t.Fatal(err)
	}
}

func quickTestMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSFTPQuickDialogEntryAndLayout(t *testing.T) {
	for _, language := range []i18n.Language{i18n.Chinese, i18n.English, i18n.TraditionalChinese} {
		for _, size := range []gfx.Size{{Width: 1400, Height: 900}, {Width: 960, Height: 600}, {Width: 600, Height: 500}} {
			t.Run(fmt.Sprintf("%s/%dx%d", language, int(size.Width), int(size.Height)), func(t *testing.T) {
				options := testOptions(t)
				options.Invalidate = func() {}
				state := newTestState(t, options)
				state.setLanguage(language)
				state.Click(hitSFTPPage)
				state.openPairPicker(1)
				view := openQuickTestView(t, state, int(size.Width), int(size.Height))
				before, ok := hitByIDSnapshot(view.Snapshot().Hits, sftpConnectionFields.At(6))
				if !ok {
					t.Fatal("the right device search is missing")
				}
				for _, hit := range view.Snapshot().Hits {
					if hit.Label == "输入 SFTP 链接" || hit.Label == "Enter SFTP link" || hit.Label == "輸入 SFTP 連結" {
						t.Fatal("the duplicate manual-link entry is still present")
					}
					if hit.ID == sftpConnectionFields.At(0) {
						t.Fatal("the toolbar still contains connection inputs")
					}
				}
				quickTestClick(t, view, hitSFTPQuickOpen)
				if state.modal != modalSFTPQuick || state.pairQuick == nil || view.Snapshot().Focused != sftpConnectionFields.At(0) {
					t.Fatalf("quick connect did not open a focused dialog: modal=%v focus=%v", state.modal, view.Snapshot().Focused)
				}
				password, ok := hitByIDSnapshot(view.Snapshot().Hits, sftpConnectionFields.At(2))
				if !ok || !password.Secure {
					t.Fatal("the password input is not masked")
				}
				after, ok := hitByIDSnapshot(view.Snapshot().Hits, sftpConnectionFields.At(6))
				if !ok || after.Bounds != before.Bounds {
					t.Fatalf("opening the dialog moved the device picker: before=%+v after=%+v", before.Bounds, after.Bounds)
				}
				if directory := os.Getenv("OPENTERM_SFTP_QUICK_SCREENSHOTS"); directory != "" {
					quickTestMust(t, os.MkdirAll(directory, 0700))
					quickTestMust(t, view.Screenshot(filepath.Join(directory, fmt.Sprintf("quick-%s-%dx%d.png", language, int(size.Width), int(size.Height)))))
				}
				quickTestMust(t, view.Keys("Escape"))
				quickTestMust(t, view.Rest())
				if state.modal != modalNone || state.pairQuick != nil || view.Snapshot().Focused != hitSFTPQuickOpen {
					t.Fatal("Escape did not close the dialog and restore focus")
				}
			})
		}
	}
}

func TestSFTPQuickDialogFieldsConnectAndSaveWithoutPassword(t *testing.T) {
	world, options := newWorld(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.setLanguage(i18n.Chinese)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 960, 650)
	quickTestClick(t, view, hitSFTPQuickOpen)
	draft := state.pairQuick
	quickTestMust(t, view.Keys("Tab"))
	quickTestMust(t, view.Rest())
	if view.Snapshot().Focused != sftpConnectionFields.At(3) {
		t.Fatal("Tab did not move from address to port")
	}
	quickTestMust(t, view.Keys("shift+Tab"))
	quickTestMust(t, view.Rest())
	if view.Snapshot().Focused != sftpConnectionFields.At(0) {
		t.Fatal("Shift+Tab did not return to the address")
	}
	quickTestMust(t, view.Keys("Enter"))
	quickTestMust(t, view.Rest())
	if draft.issue != state.messages.PairBadParameters || len(world.configs) != 0 || state.modal != modalSFTPQuick {
		t.Fatal("invalid details should remain in the dialog without dialing")
	}
	fill := func(index int, value string) {
		t.Helper()
		quickTestClick(t, view, sftpConnectionFields.At(index))
		quickTestMust(t, view.Type(value))
		quickTestMust(t, view.Rest())
	}
	fill(0, "sftp.example.test")
	fill(3, "2222")
	fill(1, "alice")
	fill(2, "secret-quick-test")
	fill(4, "/home/alice")
	quickTestMust(t, view.ClickLabel(state.messages.PairTargetLeft))
	quickTestMust(t, view.Rest())
	quickTestMust(t, view.ClickLabel(state.messages.PairSaveLink))
	quickTestMust(t, view.Rest())
	if draft.side != 0 || !draft.save {
		t.Fatalf("side or save selection was lost: side=%d save=%t", draft.side, draft.save)
	}
	quickTestClick(t, view, hitFormSubmit)
	if state.modal != modalNone || state.pairQuick != nil || len(world.configs) != 1 {
		t.Fatalf("the dialog did not submit once: modal=%v dials=%d", state.modal, len(world.configs))
	}
	config := world.configs[0]
	if config.Host != "sftp.example.test" || config.Port != 2222 || config.User != "alice" {
		t.Fatalf("wrong connection: %s:%d user=%s", config.Host, config.Port, config.User)
	}
	endpoint := state.remotePair[0]
	if endpoint.kind != pairServer || endpoint.view.detached.initialRemote != "/home/alice" || endpoint.view.detached.session.host.linkPassword != "secret-quick-test" {
		t.Fatal("the selected side, initial directory or one-time password was not passed to the file connection")
	}
	if draft.password.Text() != "" || draft.address.Text() != "" {
		t.Fatal("the submitted draft retained a password or URL")
	}
	if len(state.pairLinks) != 1 || state.pairLinks[0] != "sftp://alice@sftp.example.test:2222/home/alice" {
		t.Fatalf("saved links = %v", state.pairLinks)
	}
	stored, err := os.ReadFile(options.StatePath)
	quickTestMust(t, err)
	if strings.Contains(string(stored), "secret-quick-test") {
		t.Fatal("the saved state contains the one-time password")
	}
}

func TestSFTPQuickDialogSmallWindowScrolls(t *testing.T) {
	options := testOptions(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.setLanguage(i18n.Chinese)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 440, 400)
	quickTestClick(t, view, hitSFTPQuickOpen)
	form := state.pairQuick
	if form.scroll == nil || form.scroll.Content <= form.scroll.Viewport {
		t.Fatalf("a narrow dialog should scroll: %+v", form.scroll)
	}
	if directory := os.Getenv("OPENTERM_SFTP_QUICK_SCREENSHOTS"); directory != "" {
		quickTestMust(t, view.Screenshot(filepath.Join(directory, "quick-zh-CN-440x400.png")))
	}
	if form.modeIDs[0].IsZero() {
		t.Fatal("the input-mode choice is missing its keyboard identity")
	}
	for _, want := range []gfx.ID{
		sftpConnectionFields.At(3), sftpConnectionFields.At(1), sftpConnectionFields.At(2),
		sftpConnectionFields.At(4), sftpQuickSides.At(1), hitSFTPQuickSave,
	} {
		quickTestMust(t, view.Keys("Tab"))
		quickTestMust(t, view.Rest())
		if focused := view.Snapshot().Focused; focused != want {
			t.Fatalf("Tab focused %s, want %s", tree.Text(focused), tree.Text(want))
		}
		if _, visible := hitByIDSnapshot(view.Snapshot().Hits, want); !visible {
			t.Fatalf("focused control %s did not scroll into view", tree.Text(want))
		}
	}
	for _, step := range []struct {
		keys string
		want gfx.ID
	}{{"Tab", hitFormCancel}, {"Tab", hitFormSubmit}, {"shift+Tab", hitFormCancel}, {"shift+Tab", hitSFTPQuickSave}} {
		quickTestMust(t, view.Keys(step.keys))
		quickTestMust(t, view.Rest())
		if focused := view.Snapshot().Focused; focused != step.want {
			t.Fatalf("%s focused %s, want %s", step.keys, tree.Text(focused), tree.Text(step.want))
		}
	}
	for _, want := range []gfx.ID{
		sftpQuickSides.At(1), sftpConnectionFields.At(4), sftpConnectionFields.At(2),
		sftpConnectionFields.At(1), sftpConnectionFields.At(3), sftpConnectionFields.At(0), form.modeIDs[0],
	} {
		quickTestMust(t, view.Keys("shift+Tab"))
		quickTestMust(t, view.Rest())
		if focused := view.Snapshot().Focused; focused != want {
			t.Fatalf("Shift+Tab focused %s, want %s", tree.Text(focused), tree.Text(want))
		}
	}
	quickTestMust(t, view.Scroll(gfx.ScrollEvent{X: 220, Y: 200, DeltaY: 320, Precise: true}))
	quickTestMust(t, view.Rest())
	if form.scroll.Offset <= 0 {
		t.Fatal("the dialog did not scroll to its lower fields")
	}
	quickTestClick(t, view, hitFormCancel)
	if state.modal != modalNone {
		t.Fatal("the footer should remain reachable in a small window")
	}
}

func TestSFTPQuickDialogShowsErrorsInSmallWindow(t *testing.T) {
	world, options := newWorld(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.setLanguage(i18n.Chinese)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 440, 400)
	quickTestClick(t, view, hitSFTPQuickOpen)
	form := state.pairQuick
	quickTestMust(t, view.Scroll(gfx.ScrollEvent{X: 220, Y: 200, DeltaY: 320, Precise: true}))
	quickTestMust(t, view.Rest())
	if form.scroll.Offset <= 0 {
		t.Fatal("the compact dialog did not scroll before validation")
	}
	quickTestClick(t, view, hitFormSubmit)
	if form.issue != state.messages.PairBadParameters || form.scroll.Offset != 0 || !view.HasText("请检查服务器地址") || len(world.configs) != 0 {
		t.Fatal("the validation error was not revealed at the top of the dialog")
	}
	if view.Snapshot().Focused != sftpConnectionFields.At(0) {
		t.Fatal("invalid input did not return focus to the address field")
	}
	if directory := os.Getenv("OPENTERM_SFTP_QUICK_SCREENSHOTS"); directory != "" {
		quickTestMust(t, os.MkdirAll(directory, 0700))
		quickTestMust(t, view.Screenshot(filepath.Join(directory, "quick-error-zh-CN-440x400.png")))
	}
}

func TestSFTPQuickDialogLeavesCompositionToInputMethod(t *testing.T) {
	options := testOptions(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 440, 400)
	quickTestClick(t, view, hitSFTPQuickOpen)
	id := sftpConnectionFields.At(0)
	editor := state.EditorFor(id)
	if editor == nil {
		t.Fatal("the host field has no editor")
	}
	editor.SetMarkedText("示例", text.Range{End: 2})
	for _, key := range []gfx.Key{gfx.KeyEnter, gfx.KeyTab, gfx.KeyEscape} {
		result := state.Key(gfx.KeyEvent{Key: key, Target: id})
		if result.Handled || state.modal != modalSFTPQuick {
			t.Fatalf("key %v stole an active input-method composition", key)
		}
	}
	if _, composing := editor.Composition(); !composing {
		t.Fatal("the dialog committed the input method's marked text")
	}
	editor.Unmark()
	state.closeSFTPQuick(nil)
}

func TestSFTPQuickDialogURLModePreservesDraftAndWipesOnCancel(t *testing.T) {
	world, options := newWorld(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 960, 650)
	quickTestClick(t, view, hitSFTPQuickOpen)
	draft := state.pairQuick
	quickTestMust(t, view.Type("first.example.test"))
	quickTestMust(t, view.ClickLabel("SFTP URL"))
	quickTestMust(t, view.Rest())
	if !draft.byURL || draft.host.Text() != "first.example.test" || view.Snapshot().Focused != sftpConnectionFields.At(0) {
		t.Fatal("switching modes lost the original draft or focus")
	}
	quickTestMust(t, view.Type("sftp://alice:temporary-password@second.example.test:2200/root"))
	quickTestMust(t, view.ClickLabel(state.messages.PairConnectionFields))
	quickTestMust(t, view.Rest())
	if draft.byURL || draft.host.Text() != "first.example.test" || !strings.Contains(draft.address.Text(), "temporary-password") {
		t.Fatal("switching back did not preserve both drafts")
	}
	quickTestMust(t, view.ClickLabel("SFTP URL"))
	quickTestMust(t, view.Rest())
	quickTestClick(t, view, hitFormCancel)
	if state.modal != modalNone || state.pairQuick != nil || len(world.configs) != 0 || draft.address.Text() != "" || draft.password.Text() != "" {
		t.Fatal("cancel did not wipe the URL and leave connections unchanged")
	}
}

func TestSFTPQuickDialogURLConnectsWithOneTimePassword(t *testing.T) {
	world, options := newWorld(t)
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.Click(hitSFTPPage)
	view := openQuickTestView(t, state, 960, 650)
	quickTestClick(t, view, hitSFTPQuickOpen)
	form := state.pairQuick
	quickTestMust(t, view.ClickLabel("SFTP URL"))
	quickTestMust(t, view.Rest())
	quickTestMust(t, view.Type("https://wrong.example.test"))
	quickTestMust(t, view.Keys("Enter"))
	quickTestMust(t, view.Rest())
	if form.issue != state.messages.PairBadLink || len(world.configs) != 0 || state.modal != modalSFTPQuick {
		t.Fatal("an invalid SFTP URL did not keep the dialog and input intact")
	}
	selectAll := "ctrl+a"
	if runtime.GOOS == "darwin" {
		selectAll = "cmd+a"
	}
	quickTestMust(t, view.Keys(selectAll))
	quickTestMust(t, view.Type("sftp://bob:p%40ss@[2001:db8::7]:2201/root%20docs"))
	quickTestMust(t, view.ClickLabel(state.messages.PairSaveLink))
	quickTestMust(t, view.Rest())
	quickTestClick(t, view, sftpConnectionFields.At(0))
	quickTestMust(t, view.Keys("Enter"))
	quickTestMust(t, view.Rest())
	if state.modal != modalNone || len(world.configs) != 1 || state.remotePair[1].kind != pairServer {
		t.Fatal("Enter did not submit the URL to the right pane")
	}
	config := world.configs[0]
	w := state.remotePair[1].view.detached
	if config.Host != "2001:db8::7" || config.Port != 2201 || config.User != "bob" || w.initialRemote != "/root docs" || w.session.host.linkPassword != "p@ss" {
		t.Fatal("the URL's endpoint, directory or one-time password was not delivered intact")
	}
	if len(state.pairLinks) != 1 || state.pairLinks[0] != "sftp://bob@[2001:db8::7]:2201/root%20docs" || form.address.Text() != "" {
		t.Fatal("the saved URL was not sanitized or the input was not wiped")
	}
}

func TestSFTPQuickDialogNativeWindow(t *testing.T) {
	state, w, _, host, _ := dualSFTPFixture(t, 1)
	view := host.windows[0].view
	quickTestMust(t, view.Rest())
	quickTestClick(t, view, hitSFTPQuickOpen)
	form := w.quickConnect
	if form == nil || state.modal != modalNone || view.Snapshot().Focused != sftpConnectionFields.At(0) {
		t.Fatal("the native file window did not open its own focused dialog")
	}
	if directory := os.Getenv("OPENTERM_SFTP_QUICK_SCREENSHOTS"); directory != "" {
		quickTestMust(t, os.MkdirAll(directory, 0700))
		quickTestMust(t, view.Screenshot(filepath.Join(directory, "quick-native.png")))
	}
	quickTestMust(t, view.Type("another.example.test"))
	quickTestClick(t, view, sftpConnectionFields.At(2))
	quickTestMust(t, view.Type("native-secret"))
	if !w.localListBlocked() {
		t.Fatal("the file list is not blocked while the dialog is open")
	}
	quickTestDialogBlocksDrop(t, view, w)
	quickTestMust(t, view.Resize(440, 400))
	quickTestMust(t, view.Rest())
	if form.scroll == nil || form.scroll.Content <= form.scroll.Viewport {
		t.Fatal("the native dialog did not scroll in a short window")
	}
	quickTestClick(t, view, sftpConnectionFields.At(0))
	quickTestMust(t, view.Keys("Tab"))
	quickTestMust(t, view.Rest())
	if view.Snapshot().Focused != sftpConnectionFields.At(3) {
		t.Fatal("Tab did not reach the port in the short native dialog")
	}
	quickTestMust(t, view.Keys("shift+Tab"))
	quickTestMust(t, view.Resize(1200, 800))
	quickTestMust(t, view.Rest())
	// The underlying connection can drop while the user is typing. The dialog
	// still belongs above the connecting view and must remain cancellable.
	worker := w.view.worker
	w.view.worker = nil
	w.invalidate()
	quickTestMust(t, view.Rest())
	if _, ok := hitByIDSnapshot(view.Snapshot().Hits, hitFormCancel); !ok {
		w.view.worker = worker
		t.Fatal("the dialog disappeared when the file connection dropped")
	}
	w.view.worker = worker
	w.invalidate()
	quickTestMust(t, view.Rest())
	quickTestMust(t, view.Keys("Escape"))
	quickTestMust(t, view.Rest())
	if w.quickConnect != nil || w.closed || state.modal != modalNone || form.password.Text() != "" {
		t.Fatal("Escape did not cancel the native dialog and wipe its password")
	}
	quickTestClick(t, view, hitSFTPQuickOpen)
	form = w.quickConnect
	form.side = sideIndex(w.firstLocal())
	form.host.SetText(w.session.host.Address)
	form.user.SetText(state.login(w.session.host))
	state.submitSFTPQuick(form)
	if form.issue != state.messages.PairPeerUsed || w.quickConnect != form || w.window == nil {
		t.Fatal("choosing the other pane's server moved the native window before reporting the conflict")
	}
	form.side = sideIndex(!w.firstLocal())
	form.host.SetText("new-native.example.test")
	form.user.SetText("")
	form.password.SetText("new-native-secret")
	// An unrelated main-window dialog must not be overwritten by a transition.
	state.modal = modalForm
	state.submitSFTPQuick(form)
	if form.issue != state.messages.PairQuickMainDialog || w.quickConnect != form || w.window == nil {
		t.Fatal("the native dialog displaced a main-window dialog")
	}
	state.modal = modalNone
	quickTestClick(t, view, hitFormSubmit)
	if w.window != nil || state.activeSection != sectionRemotePair || state.modal != modalNone || state.pairQuick != nil || w.quickConnect != nil {
		t.Fatal("a valid native connection did not move to the shared SFTP workspace")
	}
	if state.remotePair[1].kind != pairServer || state.remotePair[1].view.detached.session.host.Address != "new-native.example.test" || form.password.Text() != "" {
		t.Fatal("the native dialog did not connect on the chosen side or clear its secret")
	}
}

func quickTestDialogBlocksDrop(t *testing.T, view *headless.Session, w *sftpWindow) {
	t.Helper()
	list := w.ui.list[sideIndex(false)]
	x, y := list.X+list.Width/2, list.Y+list.Height/2
	if list.Width == 0 || list.Height == 0 {
		t.Fatal("the remote file pane was not laid out")
	}
	for _, phase := range []gfx.FileDropPhase{gfx.FileDropOver, gfx.FileDropDrop} {
		accepted, err := view.Drop(gfx.FileDropEvent{Phase: phase, X: x, Y: y, Paths: []string{"/not-uploaded"}})
		if err != nil || !accepted || w.drag.active {
			t.Fatalf("the dialog did not block an underlying file drop: accepted=%v err=%v", accepted, err)
		}
	}
	if _, _, valid := w.dropTargetSide(false, x, y); valid {
		t.Fatal("another window can still drop into the blocked file pane")
	}
}

func TestSFTPQuickDialogEmbeddedFileTab(t *testing.T) {
	state, w, _, _, _ := dualSFTPFixture(t, 1)
	w.openTab()
	if w.window != nil || state.activeSection != sectionSFTP {
		t.Fatal("fixture did not move the file manager into the main window")
	}
	view := openQuickTestView(t, state, 1100, 700)
	quickTestClick(t, view, hitSFTPQuickOpen)
	form := state.pairQuick
	if state.modal != modalSFTPQuick || form == nil || form.origin != w || w.quickConnect != nil {
		t.Fatal("an embedded file tab did not use the main window dialog")
	}
	quickTestDialogBlocksDrop(t, view, w)
	if directory := os.Getenv("OPENTERM_SFTP_QUICK_SCREENSHOTS"); directory != "" {
		quickTestMust(t, os.MkdirAll(directory, 0700))
		quickTestMust(t, view.Screenshot(filepath.Join(directory, "quick-file-tab.png")))
	}
	quickTestMust(t, view.Type("tab.example.test"))
	quickTestClick(t, view, hitFormSubmit)
	if state.modal != modalNone || state.activeSection != sectionRemotePair || state.pairQuick != nil ||
		state.remotePair[1].kind != pairServer || state.remotePair[1].view.detached.session.host.Address != "tab.example.test" {
		t.Fatal("the file tab did not hand the new connection to the chosen pane")
	}
}
