package workbench

import (
	"slices"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	layoutcore "motty/internal/workspace"
)

// sftpManagersAvailable reports whether the chosen host can accept a manager.
// Tabs need no native content-window factory; windows still do.
func (state *State) sftpManagersAvailable() bool {
	return state.sftpOpenMode == sftpOpenTab || state.options.OpenContentWindow != nil
}

func (state *State) openSFTPTab(w *sftpWindow) {
	if w == nil || w.closed {
		return
	}
	// 先解除旧原生页面与会话的关联，使其关闭回调只回收该窗口的界面资源。
	window := w.window
	if window != nil {
		w.window, w.frame, w.visible, w.ui.windowPage = nil, nil, nil, nil
		w.session.relay.set(state.options.Invalidate)
	}
	w.sidebarOnly = false
	if !containsSFTPTab(state.sftpTabs, w) {
		state.sftpTabs = append(state.sftpTabs, w)
	}
	state.activeSFTPTab = w.session.ID
	state.setActiveSection(sectionSFTP)
	state.rebuildFileTabOptions()
	state.options.Invalidate()
	if window == nil {
		w.startBrowser()
		return
	}
	// 完成页签接管后再关闭原窗口，正在进行的认证、目录读取和传输继续使用原会话。
	window.Close()
	if state.options.Raise != nil {
		state.options.Raise()
	}
}

func (w *sftpWindow) openTab() {
	if w == nil || w.closed {
		return
	}
	w.owner.openSFTPTab(w)
}

func containsSFTPTab(tabs []*sftpWindow, target *sftpWindow) bool {
	for _, tab := range tabs {
		if tab == target {
			return true
		}
	}
	return false
}

func (state *State) sftpTabIndex(id uint32) int {
	for index, tab := range state.sftpTabs {
		if tab != nil && !tab.closed && tab.session.ID == id {
			return index
		}
	}
	return -1
}

func (state *State) activeSFTPWindow() *sftpWindow {
	if state.activeSection == sectionRemotePair {
		return state.pairFileManager()
	}
	if state.activeSection != sectionSFTP || state.activeSFTPTab == 0 {
		return nil
	}
	if index := state.sftpTabIndex(state.activeSFTPTab); index >= 0 {
		return state.sftpTabs[index]
	}
	return nil
}

func (state *State) activateSFTPTab(id uint32) bool {
	return state.selectSFTPTab(id, true)
}

func (state *State) selectSFTPTab(id uint32, refresh bool) bool {
	index := state.sftpTabIndex(id)
	if index < 0 {
		return false
	}
	changed := state.activeSection != sectionSFTP || state.activeSFTPTab != id
	state.activeSFTPTab = id
	state.setActiveSection(sectionSFTP)
	if refresh && changed && state.modal == modalNone {
		state.sftpTabs[index].activate()
	}
	state.options.Invalidate()
	return true
}

func (state *State) activateSFTPTabAt(index int) bool {
	if index < 0 || index >= len(state.sftpTabs) {
		return false
	}
	tab := state.sftpTabs[index]
	if tab == nil || tab.closed {
		return false
	}
	return state.activateSFTPTab(tab.session.ID)
}

func (state *State) cycleWindowTabs(delta int) bool {
	state.workspaceTabs = state.deck.Workspaces(state.workspaceTabs[:0])
	if state.tabOrientation == tabsHorizontal {
		count := state.windowTabCount()
		if count < 2 {
			return false
		}
		current := -1
		if active, ok := state.activeWindowTab(); ok {
			current = state.windowTabIndex(active)
		}
		next := (current + delta%count + count) % count
		tab, ok := state.windowTabAt(next)
		if !ok {
			return false
		}
		return state.activateWindowTab(tab)
	}
	tabs := state.visualWorkspaceTabs()
	count := len(tabs) + state.fileTabCount()
	if count < 2 {
		return false
	}
	current := -1
	switch {
	case state.activeSection == sectionSFTP:
		if index := state.sftpTabIndex(state.activeSFTPTab); index >= 0 {
			current = len(tabs) + index
		}
	case state.activeSection == sectionSettings && state.settingsTabShown():
		current = state.settingsTabIndex()
	default:
		active := state.deck.ActiveWorkspace()
		current = slices.IndexFunc(tabs, func(tab layoutcore.WorkspaceInfo) bool {
			return tab.ID == active
		})
	}
	if current < 0 {
		current = 0
	}
	next := (current + delta%count + count) % count
	return state.activateVerticalTabAt(tabs, next)
}

func (state *State) activateVerticalTabAt(tabs []layoutcore.WorkspaceInfo, index int) bool {
	if index < 0 {
		return false
	}
	if index < len(tabs) {
		return state.activateTab(index)
	}
	if file := index - len(tabs); file >= len(state.sftpTabs) {
		if state.settingsTabShown() {
			return state.activateSettingsTab()
		}
		return false
	}
	return state.activateSFTPTabAt(index - len(tabs))
}

// topTabCount is how many tabs the number shortcuts can reach: the tabs of the
// bar in the order it shows them.
func (state *State) topTabCount() int {
	state.workspaceTabs = state.deck.Workspaces(state.workspaceTabs[:0])
	if state.tabOrientation == tabsVertical && state.verticalTabsGrouped() {
		return len(state.visualWorkspaceTabs()) + state.fileTabCount()
	}
	return state.windowTabCount()
}

func (state *State) activateTopTab(index int) bool {
	state.workspaceTabs = state.deck.Workspaces(state.workspaceTabs[:0])
	if state.tabOrientation == tabsVertical && state.verticalTabsGrouped() {
		return state.activateVerticalTabAt(state.visualWorkspaceTabs(), index)
	}
	tab, ok := state.windowTabAt(index)
	if !ok {
		return false
	}
	return state.activateWindowTab(tab)
}

func (state *State) requestCloseSFTPTab(w *sftpWindow) {
	if w == nil || w.closed || state.sftpTabIndex(w.session.ID) < 0 {
		return
	}
	// Selecting a tab for closure must not refresh a worker that is about to
	// be stopped.
	state.selectSFTPTab(w.session.ID, false)
	w.requestClose(func() { state.removeSFTPTab(w) })
}

func (state *State) removeSFTPTab(w *sftpWindow) {
	if state.unmountSFTPTab(w) {
		w.onClosed()
	}
}

// unmountSFTPTab 移除页签入口并选中相邻页面，将传输会话的去留交给调用方。
func (state *State) unmountSFTPTab(w *sftpWindow) bool {
	// 只摘除当前会话对应的页签，其他页签沿用原来的顺序。
	index := -1
	for at, tab := range state.sftpTabs {
		if tab == w {
			index = at
			break
		}
	}
	if index < 0 {
		return false
	}
	wasActive := state.activeSection == sectionSFTP && state.activeSFTPTab == w.session.ID
	copy(state.sftpTabs[index:], state.sftpTabs[index+1:])
	state.sftpTabs[len(state.sftpTabs)-1] = nil
	state.sftpTabs = state.sftpTabs[:len(state.sftpTabs)-1]
	if wasActive {
		switch {
		case len(state.sftpTabs) == 0:
			state.activeSFTPTab = 0
			if state.deck.ActiveWorkspace() != 0 {
				state.setActiveSection(sectionTerminal)
			} else {
				state.setActiveSection(sectionHosts)
			}
		case index < len(state.sftpTabs):
			state.activeSFTPTab = state.sftpTabs[index].session.ID
		default:
			state.activeSFTPTab = state.sftpTabs[len(state.sftpTabs)-1].session.ID
		}
	}
	state.rebuildFileTabOptions()
	state.options.Invalidate()
	return true
}

func (state *State) closeSFTPTabForSource(sessionID uint32) {
	index := state.sftpTabIndex(sessionID)
	if index < 0 {
		return
	}
	state.removeSFTPTab(state.sftpTabs[index])
}

func (state *State) syncSFTPTabs() {
	kept := state.sftpTabs[:0]
	for _, tab := range state.sftpTabs {
		if tab != nil && !tab.closed {
			kept = append(kept, tab)
		}
	}
	clear(state.sftpTabs[len(kept):])
	state.sftpTabs = kept
	if len(state.sftpTabs) == 0 {
		state.activeSFTPTab = 0
		if state.activeSection == sectionSFTP {
			if state.deck.ActiveWorkspace() != 0 {
				state.setActiveSection(sectionTerminal)
			} else {
				state.setActiveSection(sectionHosts)
			}
		}
	} else if state.sftpTabIndex(state.activeSFTPTab) < 0 {
		state.activeSFTPTab = state.sftpTabs[0].session.ID
	}
	state.rebuildFileTabOptions()
}

func (state *State) rebuildFileTabOptions() {
	if cap(state.fileTabOptions) < len(state.sftpTabs) {
		state.fileTabOptions = make([]components.TabOption, len(state.sftpTabs))
	} else {
		state.fileTabOptions = state.fileTabOptions[:len(state.sftpTabs)]
	}
	for index, tab := range state.sftpTabs {
		state.fileTabOptions[index] = components.TabOption{
			ID:    sftpFileTabID(tab.session.ID),
			Label: state.sftpFileTabTitle(tab),
		}
	}
}

func (state *State) sftpFileTabTitle(tab *sftpWindow) string {
	if tab == nil {
		return state.messages.SFTPWindow.Title
	}
	title := tab.session.Title
	if title == "" {
		title = tab.session.Address
	}
	if !tab.tabTitleReady || tab.tabTitleSource != title || tab.tabTitleLanguage != state.language {
		tab.tabTitle = state.messages.SFTPWindow.Title + " · " + title
		tab.tabTitleSource, tab.tabTitleLanguage, tab.tabTitleReady = title, state.language, true
	}
	return tab.tabTitle
}

// fileTabAtWindowPoint names the file tab at a point in this window, if any.
// The tabs' boxes are the ones the last paint declared them with.
func (state *State) fileTabAtWindowPoint(x, y float32) (uint32, bool) {
	for index := range state.chrome.bar.tabs {
		tab := &state.chrome.bar.tabs[index]
		if tab.fileSession == 0 {
			continue
		}
		box := tab.box.Rect()
		if box.Width <= 0 || !pointInRect(x, y, box) {
			continue
		}
		return tab.fileSession, true
	}
	return 0, false
}

func (state *State) activeTopTabFocusHit() gfx.ID {
	if state.activeSection == sectionSFTP {
		if window := state.activeSFTPWindow(); window != nil {
			// Breadcrumbs mode paints the edit button, not the path field, so the
			// focus target must be the control that is actually there.
			if !state.sftpPathVisible(window.folder(true)) {
				return sftpWindowPathEdit[0]
			}
			return sftpWindowPath[0]
		}
	}
	return state.activeTerminalFocusHit()
}

// A file-manager tab is a component of the workbench page: one Part-named
// container at the rect the window gives it, with the two panes, their Lists and
// the rest of the window's view declared inside. The page routes pointer, key and
// text; the window's own hand-painted controls keep the identities they always
// had, and no identity is mounted or translated.
const (
	fileTabPart       = "sftp-file-tab"
	fileTabLocalPart  = "local"
	fileTabRemotePart = "remote"
)

// fileTabScope is where the shell page declares the file-manager tab.
func fileTabScope() gfx.Scope {
	return tree.Sub(tree.Feature(shellPageRoot), tree.Name(fileTabPart))
}

// fileTabOwns reports whether id is an element the workbench page declared
// inside the file-manager tab: its Lists, rows, or a control of the tab's view.
func (state *State) fileTabOwns(id gfx.ID) bool {
	return !id.IsZero() && tree.Within(id.Scope(), fileTabScope())
}

// fileTabHit reports whether id belongs to the file-manager tab as the window
// sees it: a page element, or one of the hand-painted controls that keep the
// sftp window's names.
func (state *State) fileTabHit(id gfx.ID) bool {
	if id.IsZero() {
		return false
	}
	return state.fileTabOwns(id) || tree.Within(id.Scope(), sftpWindowHits)
}

// sftpTabPaneRects lays the tab out as the window's view always did: padding
// around the body, a gap between the body, the transfer queue and the status
// line. The body takes the room the fixed children leave.
func sftpTabPaneRects(bounds gfx.Rect, queue, conflicts int) (body, queueRect, status gfx.Rect) {
	size := gfx.Size{Width: bounds.Width, Height: bounds.Height}
	inner := gfx.Rect{X: bounds.X + sftpWindowPad, Y: bounds.Y + sftpWindowPad,
		Width: max(size.Width-2*sftpWindowPad, 0), Height: max(size.Height-2*sftpWindowPad, 0)}
	children := 2
	queueHeight := float32(0)
	if queue > 0 {
		children = 3
		queueHeight = sftpQueueHeight(size, queue, conflicts)
	}
	body = gfx.Rect{X: inner.X, Y: inner.Y, Width: inner.Width,
		Height: max(inner.Height-sftpWindowGap*float32(children-1)-queueHeight-sftpWindowStatusHeight, 0)}
	if queue > 0 {
		queueRect = gfx.Rect{X: inner.X, Y: body.Y + body.Height + sftpWindowGap, Width: inner.Width, Height: queueHeight}
		status = gfx.Rect{X: inner.X, Y: queueRect.Y + queueRect.Height + sftpWindowGap, Width: inner.Width, Height: sftpWindowStatusHeight}
	} else {
		status = gfx.Rect{X: inner.X, Y: body.Y + body.Height + sftpWindowGap, Width: inner.Width, Height: sftpWindowStatusHeight}
	}
	return body, queueRect, status
}

// declareSFTPTab declares the active file-manager tab inside the workbench page.
// The tab's view is the window's own: the same panes, lists and status line, now
// named by the page and laid out at the tab's rectangle.
func (state *State) declareSFTPTab(c ui.C) {
	w := state.activeSFTPWindow()
	if w == nil {
		return
	}
	bounds := state.fileManagerPixelBounds(state.viewport)
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return
	}
	state.fileManagerRect = bounds
	w.ui.size = gfx.Size{Width: bounds.Width, Height: bounds.Height}
	w.ui.bounds = bounds
	w.ui.body, w.ui.queue = gfx.Rect{}, gfx.Rect{}
	w.ui.panes = [2]sftpWindowScratch{}
	c.Part(fileTabPart)
	ui.Column(c).Absolute().Left(bounds.X).Top(bounds.Y).Width(bounds.Width).Height(bounds.Height).
		Clip().Background(state.Theme().Background).Children(func() {
		w.declareFileManagerContent(c, bounds, true)
	})
	w.declareFileManagerOverlays(c, bounds)
}

// declareFileManagerContent 是标签和原生窗口共用的文件管理器正文，统一连接、目录、队列和日志。
func (w *sftpWindow) declareFileManagerContent(c ui.C, bounds gfx.Rect, parts bool) {
	state := w.owner
	state.declareSFTPWorkspace(c, bounds, w, func(available gfx.Rect) {
		if w.view.worker == nil && !w.disconnected {
			w.ui.connect = sftpWindowConnectScratch{}
			w.declareConnecting(c)
			return
		}
		// 目录、队列和状态栏共享坐标系，窗口回迁后保持拖放与命中位置一致。
		queue := w.queueCount()
		body, queueRect, status := sftpTabPaneRects(available, queue, w.ui.queueConflicts)
		w.ui.body, w.ui.queue = body, queueRect
		w.declarePanes(c, body, w.firstLocal(), parts)
		if queue > 0 {
			w.declareQueue(c, queueRect, available)
		}
		ui.Column(c).Absolute().Left(status.X - available.X).Top(status.Y - available.Y).
			Width(status.Width).Height(status.Height).Children(func() { w.declareStatusLine(c) })
	})
}

// declareSFTPWorkspace 为各类端点提供唯一的双栏工作区外壳，统一页面标题、可用空间和操作日志。
func (state *State) declareSFTPWorkspace(c ui.C, bounds gfx.Rect, w *sftpWindow, contents func(gfx.Rect)) {
	barHeight := state.declareSFTPConnectionBar(c, w)
	// 正文占满工具栏和日志之间的空间，宿主只需提供与当前端点有关的内容。
	available := bounds
	available.Y += barHeight
	available.Height = max(0, bounds.Height-barHeight-state.sftpActivityHeight(bounds.Height))
	ui.Column(c).Height(available.Height).FillWidth().Shrink(0).Clip().Children(func() { contents(available) })
	state.declareSFTPActivity(c, bounds.Height)
}

// declareFileManagerOverlays 将主机目录、SSH 标签和独立窗口的右键菜单与确认框交给同一个会话。
func (w *sftpWindow) declareFileManagerOverlays(c ui.C, bounds gfx.Rect) {
	if w.view.worker == nil && !w.disconnected {
		// A connection can drop while its native window is editing an address.
		// Keep the dialog visible and cancellable even over the connecting view.
		if w.window != nil && w.quickConnect != nil {
			w.owner.declareSFTPQuickDialog(c, w.quickConnect)
		}
		return
	}
	if w.bookmark.open {
		w.declareBookmarkDialog(c, bounds)
	}
	if w.view.dialog != sftpDialogNone {
		w.owner.declareSFTPDialog(c, bounds, w.view)
	}
	w.declareConfirmations(c)
	w.declarePlacesMenu(c)
	w.declareWindowMenu(c)
	w.declareHeaderMenus(c, &w.ui.headerAnchor)
	w.declareProfileQuickMenu(c)
	w.owner.declareSFTPFileProperties(c, bounds, &w.fileProperties)
	if w.window != nil && w.quickConnect != nil {
		w.owner.declareSFTPQuickDialog(c, w.quickConnect)
	}
}

// paintSFTPTab paints what the workbench page's declaration leaves to the
// window: the split handle, the panes' hand-painted controls and scroll bars, the
// transfer queue, and the popups and messages the window owns. The tab's content
// itself is the page's, so it is painted already.
func (state *State) paintSFTPTab(canvas *gfx.Canvas, bounds gfx.Rect) {
	w := state.activeSFTPWindow()
	if w == nil || bounds.Width <= 0 || bounds.Height <= 0 {
		return
	}
	state.fileManagerRect = bounds
	canvas.Clip(bounds)
	defer canvas.Unclip()
	if w.view.worker == nil && !w.disconnected {
		w.paintConnectingDetails(canvas)
		return
	}
	w.paintFileManagerDetails(canvas, bounds, bounds)
}

// paintFileManagerDetails 在宿主页面完成布局后共享绘制列拖柄、队列和拖放反馈。
func (w *sftpWindow) paintFileManagerDetails(canvas *gfx.Canvas, bounds, viewport gfx.Rect) {
	state := w.owner
	firstLocal := w.firstLocal()
	if s := &w.ui.panes[sideIndex(firstLocal)]; s.list.Valid() {
		w.paintPaneDetails(canvas, s, firstLocal)
	}
	if s := &w.ui.panes[sideIndex(!firstLocal)]; s.list.Valid() {
		w.paintPaneDetails(canvas, s, !firstLocal)
	}
	for side := range w.ui.panes {
		header := w.ui.panes[side].header
		if !header.Valid() {
			continue
		}
		rect := header.Rect()
		if rect.Width <= 16 || rect.Height <= 0 {
			continue
		}
		w.ui.columnArea[side] = gfx.Rect{X: rect.X + 8, Y: rect.Y, Width: rect.Width - 16, Height: rect.Height}
		if w.owner.sftpColumnResizeAvailable() {
			w.paintColumnDividers(canvas, side)
		}
	}
	w.paintQueue(canvas, w.ui.queue, bounds)
	if w.drag.active {
		w.paintDrag(canvas)
	} else if w.foreign.active {
		w.paintForeignDrag(canvas)
	}
	w.notices.paintAt(canvas, state.Theme(), viewport, state.toastPlacement.position())
	if !w.ui.profileQuickOpen {
		w.ui.tooltip.Paint(canvas, state.Theme(), viewport, components.TooltipOptions{Layer: tooltipLayer, SideOffset: tooltipGap}, components.HoverTooltipDelay)
	}
	if !w.pendingFocus.IsZero() {
		canvas.RequestFocus(w.pendingFocus)
		w.pendingFocus = gfx.ID{}
	}
}

// SFTPTabInput resolves text fields painted by the file manager hosted in a
// main-window tab. Its hand-painted fields keep the window's own identities.
func (state *State) SFTPTabInput(context app.TextInputContext) *app.TextInput {
	w := state.activeSFTPWindow()
	if w == nil || context.ID.IsZero() {
		return nil
	}
	return w.textInput(context)
}

func (state *State) sftpTabPointer(event gfx.PointerEvent) (gfx.EventResult, bool) {
	w := state.activeSFTPWindow()
	if w == nil {
		return gfx.EventResult{}, false
	}
	// A narrow assistant is a drawer over the file manager. A field on the
	// drawer may decline the press so Viva's normal text-input handling can
	// place the caret; it still must not fall through to the page behind it.
	if state.aiPanelVisible() && state.ai.panel.rect.Width > 0 &&
		pointInRect(event.X, event.Y, state.ai.panel.rect) {
		return gfx.EventResult{}, false
	}
	owns := state.fileTabOwns(event.Target)
	if !owns && !state.fileTabHit(event.Target) && !pointInRect(event.X, event.Y, state.fileManagerRect) {
		return gfx.EventResult{}, false
	}
	// The window's own behavior: rows and the drag they arm, scroll bars, the
	// split handle, popups and dialogs. Coordinates are already the window's.
	return w.pointer(event), true
}

func (state *State) sftpTabKey(event gfx.KeyEvent) (gfx.EventResult, bool) {
	w := state.activeSFTPWindow()
	if w == nil {
		return gfx.EventResult{}, false
	}
	// The properties dialog a tab declares is modal for it, though the tab is
	// not a workbench modal: every key belongs to the window that opened it.
	if w.fileProperties.open {
		return w.key(event), true
	}
	if !state.fileTabHit(event.Target) {
		return gfx.EventResult{}, false
	}
	// A key over the file tab's hand-painted chrome is the file window's; the
	// page's Lists have already had their own keys.
	return w.key(event), true
}

func (state *State) sftpTabShortcut(event gfx.KeyEvent) (gfx.EventResult, bool) {
	w := state.activeSFTPWindow()
	if w == nil || !state.fileTabHit(event.Target) {
		return gfx.EventResult{}, false
	}
	result := w.shortcut(event)
	return result, result.Handled
}

func (state *State) sftpTabScroll(event gfx.ScrollEvent) (gfx.EventResult, bool) {
	w := state.activeSFTPWindow()
	if w == nil || !pointInRect(event.X, event.Y, state.fileManagerRect) {
		return gfx.EventResult{}, false
	}
	// The List is the page's now, but a wheel notch moves whole rows and the
	// window owns that; it hands the resulting offset to the List.
	return w.scroll(event), true
}

func (state *State) sftpTabFileDrop(event gfx.FileDropEvent) (gfx.EventResult, bool) {
	w := state.activeSFTPWindow()
	if w == nil || event.Phase != gfx.FileDropLeave && !pointInRect(event.X, event.Y, state.fileManagerRect) {
		return gfx.EventResult{}, false
	}
	return w.fileDrop(event), true
}
