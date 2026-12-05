package workbench

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
	"openterm/internal/i18n"
)

func TestSidebarAndFilePageUseTheShortSFTPName(t *testing.T) {
	for _, language := range []i18n.Language{i18n.English, i18n.Chinese, i18n.TraditionalChinese} {
		t.Run(language.String(), func(t *testing.T) {
			state := newTestState(t, testOptions(t))
			state.setLanguage(language)
			canvas, _ := paintAt(state, gfx.Size{Width: 1400, Height: 900})
			if hit := panelHit(t, canvas, hitSFTPPage); hit.Label != "SFTP" {
				t.Fatalf("sidebar label = %q, want SFTP", hit.Label)
			}
			state.Click(hitSFTPPage)
			canvas, _ = paintAt(state, gfx.Size{Width: 1400, Height: 900})
			count := 0
			for _, line := range canvas.Texts() {
				if line.Value == "SFTP" {
					count++
				}
			}
			if count < 2 {
				t.Fatal("both the sidebar and file page should read SFTP")
			}
		})
	}
}

// TestSidebarSFTPChoosesLocationsWithoutTerminal 验证侧栏可直接组合本机和服务器或两台服务器。
func TestSidebarSFTPChoosesLocationsWithoutTerminal(t *testing.T) {
	world, options := newWorld(t)
	state := newTestState(t, options)
	state.sftpDownloadDirectory = t.TempDir()
	state.Click(hitSFTPPage)
	if state.activeSection != sectionRemotePair || state.pairQuick != nil || len(world.configs) != 0 ||
		state.remotePair[0].kind != pairLocal || state.remotePair[0].folder().path != state.sftpDownloadDirectory || state.remotePair[1].kind != pairUnset {
		t.Fatal("首次进入 SFTP 应收起快速连接，左侧显示本机目录，右侧等待选择设备")
	}
	choose := func(side int, kind pairDeviceKind, hostID uint32) {
		t.Helper()
		state.openPairPicker(side)
		p := state.pairPickers[side]
		state.rebuildPairPicker(p, side)
		for _, row := range p.rows {
			if row.kind == kind && row.hostID == hostID {
				state.choosePairDevice(side, p, row)
				return
			}
		}
		t.Fatalf("endpoint %d/%d is missing from side %d", kind, hostID, side)
	}
	// 先浏览本机，再为另一侧选择服务器，目录和当前页面都应保留。
	choose(1, pairDeviceLocal, 0)
	local := state.remotePair[1]
	if local.kind != pairLocal || local.folder().path != state.sftpDownloadDirectory || len(world.configs) != 0 {
		t.Fatal("choosing local did not open the configured folder without a connection")
	}
	choose(0, pairDeviceHost, state.hosts[0].ID)
	manager := state.pairFileManager()
	if len(world.configs) != 1 || manager == nil || manager.initialLocal != local.folder().path || len(state.sftpTabs) != 0 {
		t.Fatal("expected the shared manager to keep the local directory and dial once without adding a tab")
	}
	// 同一页面更换为第二台服务器，连接仅属于文件管理器。
	choose(1, pairDeviceHost, state.hosts[1].ID)
	if len(world.configs) != 2 || len(state.sessions) != 0 || state.activeSection != sectionRemotePair ||
		state.remotePair[0].kind != pairServer || state.remotePair[1].kind != pairServer {
		t.Fatal("the two selected servers should open in SFTP without terminal sessions")
	}
}

// TestSidebarSFTPContextMenuUsesClickedPane 验证右键保留多选，确认框和空白处菜单归属实际点击的一栏。
func TestSidebarSFTPContextMenuUsesClickedPane(t *testing.T) {
	state := newTestState(t, testOptions(t))
	dir := t.TempDir()
	for _, name := range []string{"one", "two"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	state.Click(hitSFTPPage)
	view := &sftpView{local: true, localOnly: true}
	state.remotePair[1] = pairEndpoint{kind: pairLocal, view: view, localSession: &Session{files: view}}
	if err := state.listLocal(view, dir); err != nil {
		t.Fatal(err)
	}
	rightClick := func(id gfx.ID) {
		t.Helper()
		result := windowPointerRoutes(state, gfx.PointerEvent{Kind: gfx.PointerDown, Button: gfx.PointerButtonSecondary, Target: id, X: 800, Y: 220})
		if !result.Handled || !state.pairMenu.open || state.pairMenu.side != 1 {
			t.Fatal("右侧 SFTP 列表未收到右键")
		}
	}
	// 使用页面实际绘制的行标识，右键多选中的一项时删除确认应列出两项。
	canvas, _ := paintAt(state, gfx.Size{Width: 1400, Height: 900})
	row, ok := hitByLabelRole(canvas, "two", gfx.RoleOption)
	if !ok {
		t.Fatal("右侧目录缺少文件行")
	}
	view.lfolder.selectRow(0, 0)
	view.lfolder.selectRow(1, gfx.ModifierShift)
	rightClick(row.ID)
	clickPageLabel(t, state, gfx.RoleMenuItem, state.messages.SFTPDelete)
	if view.dialog != sftpDialogDelete || len(view.dialogEntries) != 2 {
		t.Fatal("右键删除未使用本机多选或跳过了确认框")
	}
	state.Click(hitSFTPDialogCancel)
	// 右键空白区域清除选区，新建目录应在本栏完成，无需终端会话。
	rightClick(pairListBackgrounds.At(1))
	clickPageLabel(t, state, gfx.RoleMenuItem, state.messages.SFTPNewDirectory)
	editor := state.EditorFor(hitSFTPDialogField)
	if editor == nil || selectedSFTPCount(view) != 0 {
		t.Fatal("目录菜单未清除文件选区或未绑定输入框")
	}
	editor.Insert("created")
	state.Click(hitSFTPDialogSubmit)
	if _, err := os.Stat(filepath.Join(dir, "created")); err != nil {
		t.Fatal(err)
	}
}

// The Sidebar row of Settings opens the picker; a switch takes that page's row
// away and leaves the rest of the application alone, and Show all brings back
// every row at once.
func TestSidebarHidesOnlyThePageRow(t *testing.T) {
	state := newTestState(t, testOptions(t))
	state.setLanguage(i18n.Chinese)
	size := gfx.Size{Width: 1400, Height: 900}
	paint := func() *gfx.Canvas {
		canvas := &gfx.Canvas{}
		state.Paint(canvas, size)
		return canvas
	}
	if _, ok := hitByID(paint(), hitWorkspaces); !ok {
		t.Fatal("the Workspaces row is not painted before it is hidden")
	}

	state.Click(hitSettings)
	state.Click(hitSidebarSettingsOpen)
	if state.modal != modalSidebarSettings {
		t.Fatal("the Sidebar row did not open the page picker")
	}
	toggle := state.navPageLabel(navPageWorkspaces)
	clickPageLabel(t, state, gfx.RoleSwitch, toggle)
	if !state.hiddenNav.has(navPageWorkspaces) {
		t.Fatal("the picker's switch did not hide Workspaces")
	}
	state.Click(hitSidebarSettingsClose)
	if state.modal != modalNone {
		t.Fatal("the picker did not close")
	}
	canvas := paint()
	if _, ok := hitByID(canvas, hitWorkspaces); ok {
		t.Fatal("a hidden page still has a sidebar row")
	}
	if state.activeSection != sectionSettings {
		t.Fatal("hiding a page moved the page on show")
	}
	if _, ok := hitByID(canvas, hitSettings); !ok {
		t.Fatal("hiding a page took away the Settings row")
	}
	if _, ok := hitByID(canvas, hitHosts); !ok {
		t.Fatal("hiding a page took away the Hosts row")
	}

	state.Click(hitSidebarSettingsOpen)
	clickPageLabel(t, state, gfx.RoleSwitch, toggle)
	state.Click(hitSidebarSettingsClose)
	if state.hiddenNav.has(navPageWorkspaces) {
		t.Fatal("the picker's switch did not show Workspaces again")
	}
	if _, ok := hitByID(paint(), hitWorkspaces); !ok {
		t.Fatal("the Workspaces row did not come back")
	}

	state.Click(hitSidebarSettingsOpen)
	clickPageLabel(t, state, gfx.RoleSwitch, state.navPageLabel(navPageNotes))
	state.Click(hitSidebarSettingsShowAll)
	if state.hiddenNav != 0 {
		t.Fatal("Show all left a page hidden")
	}
	state.Click(hitSidebarSettingsClose)
	if _, ok := hitByID(paint(), hitNotes); !ok {
		t.Fatal("Show all did not bring back every sidebar row")
	}
}

// The hidden set is saved by stable page keys, not section numbers: a row this
// build does not know is dropped, and Hosts is never hidden.
func TestHiddenSidebarPagesRoundTrip(t *testing.T) {
	var hidden navHidden
	hidden = hidden.set(navPageNotes, true)
	hidden = hidden.set(navPageKeychain, true)
	hidden = hidden.set(navPageHosts, true)
	keys := hidden.savedKeys()
	if want := []string{"keychain", "notes"}; !slices.Equal(keys, want) {
		t.Fatalf("saved keys = %v, want %v", keys, want)
	}
	restored := hiddenNavPages(append(keys, "from-a-newer-build", "hosts"))
	if !restored.has(navPageNotes) || !restored.has(navPageKeychain) {
		t.Fatal("a saved page did not come back hidden")
	}
	if restored.has(navPageHosts) {
		t.Fatal("Hosts was hidden from a saved key")
	}
	if got := restored.savedKeys(); !slices.Equal(got, keys) {
		t.Fatalf("restored keys = %v, want %v", got, keys)
	}
	if restored.set(navPageNotes, false).has(navPageNotes) {
		t.Fatal("a page shown again stayed hidden")
	}
}
