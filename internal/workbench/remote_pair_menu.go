package workbench

import (
	"slices"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// pairListBackgrounds 分别标识双栏文件列表中可以打开目录菜单的空白区域。
var pairListBackgrounds = tree.Sub(pairPaneHits, tree.Name("list-background"))

// pairMenuTransfers 按文件来源栏命名菜单传输项，上传、下载与跨服务器复制共用队列入口。
var pairMenuTransfers = tree.Sub(pairPaneHits, tree.Name("menu-transfer"))

// pairFileTarget 记录右键时的文件位置和选区，防止菜单打开后对变化的内容执行操作。
type pairFileTarget struct {
	// view 标识目录所属的本机或服务器会话。
	view *sftpView
	// directory 是打开菜单时显示的目录。
	directory string
	// names 保存按列表顺序选中的文件名，排序或刷新后重新核对。
	names []string
}

// menuTarget 捕获面板当前目录和选中文件，供菜单展示与执行时核对。
func (site pairEndpoint) menuTarget() pairFileTarget {
	if site.view == nil {
		return pairFileTarget{}
	}
	// 按文件名记录选区，列表刷新后同一个行号可能对应不同文件。
	folder := site.folder()
	target := pairFileTarget{view: site.view, directory: folder.path}
	for i := range folder.rows {
		if row := &folder.rows[i]; row.selected {
			target.names = append(target.names, row.entry.Name)
		}
	}
	return target
}

// pairFileMenu 将文件菜单固定在右键位置，记录来源栏和两端可执行操作的对象。
type pairFileMenu struct {
	// open 由菜单组件在选择、按退出键或点击菜单外时关闭。
	open bool
	// side 是打开菜单的栏位，与本机或远端类型无关。
	side int
	// at 是右键发生时的窗口坐标。
	at gfx.Point
	// targets 保存两端的目录与选区，确保排队时使用菜单显示的来源和目的地。
	targets [2]pairFileTarget
}

// pairMenuPointer 在文件行或列表空白处打开菜单，右键已有选区中的条目时保留多选。
func (state *State) pairMenuPointer(event gfx.PointerEvent) (gfx.EventResult, bool) {
	if event.Kind != gfx.PointerDown || event.Button != gfx.PointerButtonSecondary || state.modal != modalNone || state.pairEditorView() != nil {
		return gfx.EventResult{}, false
	}
	for side, site := range state.remotePair {
		row, onRow := event.Target.In(site.rowScope)
		background := event.Target == pairListBackgrounds.At(side)
		if !onRow && !background {
			continue
		}
		if !state.pairReady(site) || site.view.rename != nil {
			return gfx.EventResult{Handled: true}, true
		}
		// 文件行作用于选中的条目；空白处只作用于当前目录。
		folder := site.folder()
		switch {
		case background:
			folder.clearSelection()
		case row < 0 || row >= len(folder.rows):
			return gfx.EventResult{Handled: true}, true
		case !folder.rows[row].selected:
			folder.selectRow(row, 0)
		}
		site.view.local = site.kind == pairLocal
		if w := site.view.detached; w != nil {
			w.activeLocal = site.view.local
			w.selectionChanged(w.activeLocal)
		}
		state.pairMenu = pairFileMenu{open: true, side: side, at: gfx.Point{X: event.X, Y: event.Y},
			targets: [2]pairFileTarget{state.remotePair[0].menuTarget(), state.remotePair[1].menuTarget()}}
		return gfx.EventResult{Handled: true, Repaint: true, Focus: event.Target}, true
	}
	return gfx.EventResult{}, false
}

// pairEditorView 定位双栏菜单实际打开的输入或确认框，避免消费后台文件标签的事件。
func (state *State) pairEditorView() *sftpView {
	view := state.pairEdit.view
	if state.activeSection != sectionRemotePair || state.modal != modalNone || view == nil {
		return nil
	}
	// 面板更换或输入结束后释放控件归属，下一次操作可来自另一栏。
	if (state.remotePair[0].view != view && state.remotePair[1].view != view) || (view.rename == nil && view.dialog == sftpDialogNone) {
		state.pairEdit = pairFileTarget{}
		return nil
	}
	// 确认期间若切换目录、活动端或断开连接，撤销原确认，避免在新位置执行。
	w := view.detached
	if view.active().path != state.pairEdit.directory || w != nil && (view.local || w.closed || !w.connected() || view.worker == nil) {
		state.closeSFTPDialog(view)
		view.rename = nil
		state.pairEdit = pairFileTarget{}
		return nil
	}
	return view
}

// declarePairFileOverlays 在主窗口层绘制文件菜单与确认框，使它们可以跨过左右栏分隔线。
func (state *State) declarePairFileOverlays(c ui.C) {
	if view := state.pairEditorView(); view != nil && view.dialog != sftpDialogNone {
		state.declareSFTPDialog(c, gfx.Rect{Width: state.viewport.Width, Height: state.viewport.Height}, view)
	}
	menu := state.pairMenu
	if !menu.open {
		state.pairMenu = pairFileMenu{}
		return
	}
	site := state.remotePair[menu.side]
	if state.activeSection != sectionRemotePair || state.modal != modalNone || !state.pairReady(site) || site.view != menu.targets[menu.side].view || site.folder().path != menu.targets[menu.side].directory || site.view.local != (site.kind == pairLocal) {
		state.pairMenu.open = false
		return
	}
	// 文件管理操作沿用现有菜单，只将传输方向绑定到本页实际选中的另一端。
	session, _ := state.sftpSession(site.view)
	rows := state.sftpFileMenuRows(session, site.view, func(rows *menuRows) {
		peer := state.remotePair[1-menu.side]
		source, label, icon := menu.side, state.messages.PairToRight, uint8(iconChevronRight)
		if source == 1 {
			label, icon = state.messages.PairToLeft, iconChevronLeft
		}
		if site.kind == pairLocal && peer.kind == pairServer {
			label, icon = state.messages.SFTPUpload, iconSFTPUpload
		} else if site.kind == pairServer && peer.kind == pairLocal {
			label, icon = state.messages.SFTPDownload, iconDownload
		}
		ready := state.pairPickers[1-menu.side] == nil && state.pairReady(peer)
		rows.add(components.ContextMenuItem{ID: pairMenuTransfers.At(source), Label: label, Icon: lucideIcons[icon], Disabled: !ready || len(menu.targets[source].names) == 0})
		if site.kind == pairServer && peer.kind == pairLocal {
			// 在服务器目录右键时，也能将另一栏已选的本机文件上传到当前目录。
			rows.add(components.ContextMenuItem{ID: pairMenuTransfers.At(1 - source), Label: state.messages.SFTPUpload, Icon: lucideIcons[iconSFTPUpload], Disabled: !ready || len(menu.targets[1-source].names) == 0})
		}
		rows.add(components.ContextMenuItem{ID: hitSFTPRefresh, Label: state.messages.SFTPRefresh, Icon: lucideIcons[iconRefresh]})
		rows.separate()
	})
	state.declareRowsMenu(c, &state.pairMenu.open, menu.at, hitSFTPMenuDismiss, &rows, func(id gfx.ID) { state.choosePairFileMenu(menu, id) })
}

// choosePairFileMenu 按右键时确定的位置执行操作，对变化或断开的目标丢弃过期菜单回调。
func (state *State) choosePairFileMenu(menu pairFileMenu, id gfx.ID) {
	site := state.remotePair[menu.side]
	if state.activeSection != sectionRemotePair || state.modal != modalNone || !state.pairReady(site) {
		return
	}
	// 普通操作核对右键位置；跨栏传输还须核对另一端及真正的源文件。
	transferSide, transfer := id.In(pairMenuTransfers)
	for side, original := range menu.targets {
		if !transfer && side != menu.side {
			continue
		}
		current := state.remotePair[side].menuTarget()
		if current.view != original.view || current.directory != original.directory || (side == menu.side || side == transferSide) && !slices.Equal(current.names, original.names) {
			return
		}
	}
	if transfer {
		if transferSide == 0 || transferSide == 1 {
			state.copyPairSelection(transferSide)
		}
		return
	}
	site.view.local = site.kind == pairLocal
	if w := site.view.detached; w != nil {
		w.activeLocal = site.view.local
	}
	action, ok := sftpMenuAction(id)
	if !ok {
		return
	}
	session, _ := state.sftpSession(site.view)
	state.clickSFTPView(session, site.view, action)
	// 后续的重命名输入与删除确认继续交给发起操作的视图。
	if site.view.rename != nil || site.view.dialog != sftpDialogNone {
		if w := site.view.detached; w != nil && w.window != nil {
			w.reveal()
		} else {
			state.pairEdit = pairFileTarget{view: site.view, directory: site.folder().path}
		}
	}
}
