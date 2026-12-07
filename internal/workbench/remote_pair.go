package workbench

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"openterm/internal/sftpclient"
)

// pairEndpointKind 区分未选择的位置、本机目录和已有 SSH 主机。
type pairEndpointKind uint8

const (
	pairUnset pairEndpointKind = iota
	pairLocal
	pairServer
)

// pairEndpoint 将传输页的一侧绑定到本机浏览模型或远端文件会话。
type pairEndpoint struct {
	// kind 决定这一侧使用哪个目录和哪种传输方式。
	kind pairEndpointKind
	// view 保存目录与选区，服务器端复用文件页拥有的连接和队列。
	view *sftpView
	// localSession 让独立本机面板的文件预览与后台文件操作找到自己的目录。
	localSession *Session
	// rowScope 记录本页最近绘制的行标识，避免与同一连接的独立窗口混用。
	rowScope gfx.Scope
}

// folder 返回端点展示的目录，独立于关联文件页当前聚焦的是哪一栏。
func (site pairEndpoint) folder() *sftpFolder {
	// 本机路径按操作系统的文件规则解释，远端路径沿用 SFTP 目录模型。
	return site.view.folder(site.kind == pairLocal)
}

// setPairEndpoint 在替换设备时终止原目录的递归查询，搜索结果随原设备离开该栏。
func (state *State) setPairEndpoint(side int, site pairEndpoint) {
	previous := state.remotePair[side]
	if previous.view != nil && (previous.view != site.view || previous.kind != site.kind) {
		// 仍可从页签进入的文件管理器恢复完整目录；交换两端会直接移动端点，无需重启搜索。
		folder := previous.folder()
		if folder.search != nil {
			stopSFTPSearch(folder)
			folder.clearFilter()
			state.applySFTPFilter(previous.view, folder, false)
		}
	}
	state.remotePair[side] = site
}

// supportsPairSFTP 只允许通过 SSH 文件子系统传输的服务器进入双栏页。
func (host Host) supportsPairSFTP() bool {
	// SCP 专用配置和本地终端都不能作为服务器端点。
	return host.isSSH() && !host.bootTerminal() && host.ID != localHostID && host.Transfer != transferSCP
}

// samePairHost 对已保存主机按目录编号识别，对临时地址按实际登录端点识别。
func (state *State) samePairHost(a, b Host) bool {
	if a.ID != 0 && b.ID != 0 {
		return a.ID == b.ID
	}
	// 临时链接没有目录编号，两个不同的临时目的地可以同时连接。
	return strings.EqualFold(a.Address, b.Address) && a.Port == b.Port && state.login(a) == state.login(b)
}

// pairHostAllowed 核对协议和对侧设备，供展示与执行共用。
func (state *State) pairHostAllowed(side int, host Host) bool {
	peer := state.remotePair[1-side]
	return host.supportsPairSFTP() && (peer.kind != pairServer || !state.samePairHost(host, peer.view.detached.session.host))
}

// selectPairLocal 将当前栏切回本机，重复选择时保留之前打开的目录。
func (state *State) selectPairLocal(side int) {
	defer state.bindPairFileManager()
	state.pairPickers[side] = nil
	state.invalidatePairPickers()
	if state.remotePair[side].kind == pairLocal {
		return
	}
	state.newPairLocalDirectory(side, state.localSideStart())
}

// newPairLocalDirectory 为独立本机端点建立新的浏览会话，不共享另一侧的选区。
func (state *State) newPairLocalDirectory(side int, dir string) {
	// 每栏独立持有本机目录、浏览历史和选区。
	view := &sftpView{local: true, localOnly: true}
	view.localTree = &sftpWindow{owner: state, view: view, activeLocal: true}
	view.localTree.directoryTree[0].enabled = state.sftpDirectoryTree
	view.lfolder.showHidden = state.sftpLocalShowHidden
	view.lfolder.sortOrder, view.lfolder.sortChosen = sftpDefaultOrders[state.sftpDefaultSort], true
	session := &Session{ID: state.nextSessionID, HostID: localHostID, Title: state.messages.SFTPWindow.Local, files: view}
	state.nextSessionID++
	state.setPairEndpoint(side, pairEndpoint{kind: pairLocal, view: view, localSession: session})
	state.listLocal(view, dir)
}

// selectPairServer 绑定目录主机或手动地址，以文件会话处理认证与连接失败。
func (state *State) selectPairServer(side int, host Host, directory string) {
	if !state.pairHostAllowed(side, host) {
		return
	}
	defer state.bindPairFileManager()
	state.pairPickers[side] = nil
	state.invalidatePairPickers()
	// 普通选择可复用严格使用 SFTP 的标签；指定起始目录或一次性密码时独立连接。
	for _, w := range state.sftpWindows {
		if !w.disconnected && w.window == nil && directory == "" && host.linkPassword == "" && !w.closed && !w.view.sudo && !w.view.searching() &&
			w.session.host.Transfer == transferSFTP && state.samePairHost(w.session.host, host) {
			state.setPairEndpoint(side, pairEndpoint{kind: pairServer, view: w.view})
			if w.connected() && w.view.path != "" {
				state.recordSFTPDirectory(w.view, pairServer, w.view.path, "")
			}
			return
		}
	}
	// 传输页必须使用 SFTP；仅在这个会话中关闭自动回退到 SCP。
	host.Transfer = transferSFTP
	w := state.newHostFileManager(host)
	w.initialRemote = directory
	w.sidebarOnly = true
	state.setPairEndpoint(side, pairEndpoint{kind: pairServer, view: w.view})
	w.connect()
}

// pairBrowsable 检查文件端点连接、目录读取与对话框状态，供浏览和搜索共用。
func (state *State) pairBrowsable(site pairEndpoint) bool {
	// 允许在已连接的设备上继续修改查询，目录尚未就绪时不创建搜索任务。
	return state.sftpNavigationReady(site.view, site.kind == pairLocal) && site.folder().path != "" &&
		!site.view.sudo && (site.kind != pairLocal || !site.view.localBusy) &&
		(site.kind != pairServer || site.view.detached.pendingLocal == "" && !site.view.detached.fileProperties.open)
}

// pairReady 仅允许对实际目录选区发起文件操作，防止跨目录命中误用当前路径。
func (state *State) pairReady(site pairEndpoint) bool {
	return state.pairBrowsable(site) && !site.folder().searching()
}

// copyPairSelection 按两端位置执行本机复制、上传、下载或跨服务器复制。
func (state *State) copyPairSelection(side int) {
	source, target := state.remotePair[side], state.remotePair[1-side]
	if state.pairPickers[side] != nil || state.pairPickers[1-side] != nil || !state.pairReady(source) || !state.pairReady(target) || source.kind == pairServer && target.kind == pairServer &&
		state.samePairHost(source.view.detached.session.host, target.view.detached.session.host) {
		return
	}
	var entries []sftpclient.Entry
	for _, row := range source.folder().rows {
		if row.selected {
			entries = append(entries, row.entry)
		}
	}
	if len(entries) == 0 {
		return
	}
	// 始终使用用户选择的目标目录；下载重名时由所属文件页呈现原有确认框。
	from, to := source.folder().path, target.folder().path
	rejected := 0
	switch {
	case source.kind == pairLocal && target.kind == pairLocal:
		paths := make([]string, 0, len(entries))
		for _, entry := range entries {
			paths = append(paths, joinSFTPPath(true, from, entry.Name))
		}
		state.copyPairLocalPaths(target.view, paths)
		return
	case source.kind == pairLocal:
		var batch []uint64
		for _, e := range entries {
			if e.LinkBroken {
				continue
			}
			if id := state.queueSFTPUploadTo(target.view, joinSFTPPath(true, from, e.Name), e.IsDir() && !e.IsLink(), to); id != 0 {
				batch = append(batch, id)
			}
		}
		target.view.recordUploadBatch(batch)
		rejected = len(entries) - len(batch)
	case target.kind == pairLocal:
		w := source.view.detached
		queued := w.queueDownloads(entries, from, to)
		if source.view.dialog != sftpDialogNone {
			if state.activeSection == sectionRemotePair && w.window == nil {
				w.activeLocal, source.view.local = false, false
				state.pairEdit = pairFileTarget{view: source.view, directory: from}
			} else {
				w.reveal()
			}
		} else {
			rejected = len(entries) - queued
		}
	default:
		_, rejected = state.queueRemoteCopies(target.view, copySourceFromView(source.view), from, to, entries)
	}
	if rejected != 0 {
		state.recordSFTPOperation(source.view, source.kind, state.messages.PairRejected, true)
		state.showActionWarning(state.messages.RemotePair, state.messages.PairRejected)
	}
}

// pairPaneHits 以屏幕上的左右位置区分控件，让两台服务器也有各自的焦点和操作目标。
var pairPaneHits = tree.Feature("sftp-pair-panes")

// pairPathFields 标识双栏文件页可交给系统输入法的路径编辑框。
var pairPathFields = tree.Sub(pairPaneHits, tree.Name("path"))

// pairFilterShortcut 将查找快捷键交给焦点所在的设备栏，允许从结果列表返回并修改查询。
func (state *State) pairFilterShortcut(target gfx.ID) (gfx.EventResult, bool) {
	if state.modal != modalNone || state.pairMenu.open || state.pairEditorView() != nil || state.pairFileManager() != nil {
		return gfx.EventResult{}, false
	}
	for side, site := range state.remotePair {
		if site.view == nil || state.pairPickers[side] != nil {
			continue
		}
		// 仅接管文件行、目录栏控件及该栏的搜索框，连接表单与设备选择仍可自行处理快捷键。
		scope := tree.Sub(pairPaneHits, gfx.Index(side))
		field := tree.ID(scope, "filter-field")
		_, onRow := target.In(site.rowScope)
		// 搜索框的子控件使用字段名称派生的作用域，与当前栏的工具按钮共用查找快捷键。
		onControl := target.Scope() == scope || target.Scope() == tree.Sub(scope, field.Name())
		if !onRow && target != pairListBackgrounds.At(side) && target != pairPathFields.At(side) && !onControl {
			continue
		}
		folder := site.folder()
		if !state.pairBrowsable(site) {
			return gfx.EventResult{}, false
		}
		if !folder.filterOpen {
			folder.toggleFilterField()
		}
		folder.selectFilterQuery()
		return gfx.EventResult{Handled: true, Repaint: true, Focus: field, FocusVisible: true}, true
	}
	return gfx.EventResult{}, false
}

// swapPairEndpoints 将设备及其浏览状态整体对调，在途操作继续使用原来的会话。
func (state *State) swapPairEndpoints() {
	// 文件列表的命中标识绑定屏幕栏位，交换后由下一帧重新登记。
	state.remotePair[0], state.remotePair[1] = state.remotePair[1], state.remotePair[0]
	state.pairPathFocus = gfx.ID{}
	for side, site := range state.remotePair {
		state.remotePair[side].rowScope = 0
		if site.view != nil && site.folder().pathEditing {
			state.pairPathFocus = pairPathFields.At(side)
		}
	}
}

// declareRemotePair 以文件管理器的分隔条和目录面板展示两个可互传的位置。
func (state *State) declareRemotePair(c ui.C) {
	// 普通服务器传输直接在侧栏内容区挂载 SSH 文件管理器。
	if state.pairFileManager() != nil {
		return
	}
	bounds := state.catalogSectionBounds()
	ui.Column(c).Fill().Children(func() {
		state.declareSFTPWorkspace(c, bounds, nil, func(room gfx.Rect) {
			body := room.Inset(gfx.All(sftpWindowPad))
			state.declareSFTPBrowserSplit(c, body, &state.pairSplit, tree.ID(pairPaneHits, "split"), nil, func(side int, width float32) {
				state.declarePairPane(c.KeyInt(side), side, width)
			})
		})
	})
}

// declareSFTPDeviceSelector 将当前设备置于栏头中央，让所有双栏文件视图共用同一切换入口。
func (state *State) declareSFTPDeviceSelector(c ui.C, host *Host, side int, width float32, blocked bool, choose func()) {
	label, title := state.messages.PairLeft, state.messages.SFTPWindow.Local
	if side == 1 {
		label = state.messages.PairRight
	}
	if host != nil {
		title = state.hostPrivacySemanticLabel(*host)
	}
	// 使用主机库的徽标和隐私名称，固定两侧独立身份，长名称留在各自栏内。
	scope := tree.Sub(pairPaneHits, gfx.Index(side))
	ui.Row(c).FillWidth().Height(28).Justify(ui.Center).Items(ui.Center).Children(func() {
		button := ui.ButtonBase(c, title).Height(28).MaxWidth(max(0, width-16)).MinWidth(0).PadX(8).Gap(6).Items(ui.Center).
			Radius(radius.control).Hover(ui.Look{}.Background(state.pal.surfaceHot)).Focus(ui.Look{}.Ring(1.5, state.pal.focus)).
			HitWith(tree.ID(scope, "location"), title, gfx.HitOptions{Role: gfx.RoleButton, Hint: label, Disabled: blocked}).Disabled(blocked).Tooltip(label)
		button.Children(func() {
			if host != nil {
				ui.Slot(c).Size(18, 18).Shrink(0).Draw(func(d *ui.DrawContext) {
					state.paintHostCatalogIcon(d.Canvas, *host, d.Rect, state.pal.surface)
				})
			} else {
				ui.Icon(c, lucideIcons[iconDesktop]).Size(16, 16).Shrink(0)
			}
			ui.Text(c, title).Bold().Ellipsis().MinWidth(0)
			ui.Icon(c, lucideIcons[iconChevronDown]).Size(13, 13).Shrink(0)
		})
		if button.Clicked() && !blocked {
			c.After(choose)
		}
	})
}

// declarePairPane 复用文件窗口的工具栏、地址栏、表头和列表，传输操作指向另一栏。
func (state *State) declarePairPane(c ui.C, side int, width float32) {
	site, m := state.remotePair[side], state.messages
	label, send, direction := m.PairLeft, m.PairToRight, uint8(iconChevronRight)
	if side == 1 {
		label, send, direction = m.PairRight, m.PairToLeft, iconChevronLeft
	}
	scope := tree.Sub(pairPaneHits, gfx.Index(side))
	choose := func() { state.openPairPicker(side) }
	ui.Column(c).Width(width).Shrink(0).FillHeight().MinWidth(0).Pad(8).Gap(6).Clip().Children(func() {
		// 空栏直接进入设备目录；被动显示时不给另一栏抢占键盘焦点。
		if site.kind == pairUnset && state.pairPickers[side] == nil {
			state.pairPickers[side] = state.newPairDevicePicker(false)
		}
		if picker := state.pairPickers[side]; picker != nil {
			state.declarePairPicker(c, picker, side, width-16, label)
			return
		}
		device := func() {
			var host *Host
			if site.kind == pairServer {
				host = &site.view.detached.session.host
			}
			state.declareSFTPDeviceSelector(c, host, side, width, false, choose)
		}
		if site.view != nil && site.view.detached != nil && site.view.detached.window != nil {
			// 同一份目录只在一个画布中接收滚动、编辑与拖放事件。
			w := site.view.detached
			device()
			if ui.Button(c, w.moveTransferLabel()).Small().Outline().Clicked() {
				c.After(w.openTab)
			}
			return
		}
		local := site.kind == pairLocal
		folder := site.folder()
		ready := state.pairReady(site)
		parent := joinSFTPPath(local, folder.path, "..")
		navigate := func(location string) {
			if local {
				state.navigateLocalDirectory(site.view, location)
			} else {
				state.openSFTPDirectory(site.view, location)
			}
		}
		device()
		declareSFTPPaneToolbar(c, func() {
			// 每栏的按钮只读写自己的目录，复制按钮沿用另一端当前显示的目的地。
			action := func(key string, icon uint8, hint string, disabled bool, style iconButtonStyle, run func()) {
				if state.declareIconButton(c, tree.ID(scope, key), icon, hint, disabled, style).Size(28, 28).Clicked() && !disabled {
					c.After(run)
				}
			}
			if !local {
				site.view.detached.declareDisconnectButton(c, tree.ID(scope, "disconnect"), side)
			}
			if owner := site.view.directoryTreeOwner(); owner != nil {
				hint, style := owner.directoryTreeToggle(local)
				action("tree", iconDirectoryTree, hint, !ready, style, func() { owner.toggleDirectoryTree(local) })
			}
			action("copy", direction, send, !ready || folder.selection.Len() == 0 || (state.pairPickers[1-side] != nil || !state.pairReady(state.remotePair[1-side])), iconButtonQuiet, func() { state.copyPairSelection(side) })
			action("filter", iconSearch, m.Tools.FilesFilterLabel, !folder.filterOpen && !state.pairBrowsable(site), folder.filterButtonStyle(), func() {
				folder.toggleFilterField()
				if !folder.filterOpen {
					folder.clearFilter()
					state.applySFTPFilter(site.view, folder, false)
				}
			})
			action("up", iconSFTPUp, m.SFTPUp, !ready || sameSFTPPath(local, folder.path, parent), iconButtonQuiet, func() { navigate(parent) })
			action("refresh", iconRefresh, m.SFTPRefresh, !state.sftpNavigationReady(site.view, local), iconButtonQuiet, func() {
				if local {
					state.refreshLocalDirectory(site.view)
				} else {
					state.listSFTP(site.view, folder.path)
				}
			})
			style := iconButtonQuiet
			if folder.showHidden {
				style = iconButtonActive
			}
			action("hidden", iconEye, m.Tools.FilesShowHidden, !ready, style, func() {
				folder.showHidden = !folder.showHidden
				state.rememberSFTPShowHidden(local, folder.showHidden)
				state.applySFTPFilter(site.view, folder, false)
			})
		})
		if !local {
			w := site.view.detached
			if !w.connected() || w.view.worker == nil {
				detail := state.failureLine(&w.session)
				if detail == "" {
					detail = m.SFTPLoading
				}
				ui.Paragraph(c, detail, 3).Color(state.pal.muted)
				if w.canReconnectOwned() && ui.Button(c, m.ConnRetry).Small().Clicked() {
					c.After(func() { w.dialOwned(false) })
				}
				return
			}
			if w.view.sudo || (w.view.dialog != sftpDialogNone || w.view.rename != nil) && state.pairEdit.view != w.view {
				if ui.Button(c, m.SFTPOpen).Small().Clicked() {
					c.After(w.reveal)
				}
				return
			}
		}

		// 按控件所在栏处理面包屑与排序，避免左右都选服务器时共用远端按钮标识。
		pathID, editID := pairPathFields.At(side), tree.ID(scope, "edit-path")
		crumbs, sortHits := tree.Sub(scope, tree.Name("crumbs")), tree.Sub(scope, tree.Name("sort"))
		if state.pairPathFocus == pathID {
			c.Canvas().RequestFocusOnce(pathID)
			state.pairPathFocus = gfx.ID{}
		} else if folder.pathEditing && !state.sftpPathInput && c.Canvas().Focused() != pathID {
			folder.pathEditing = false
			folder.resetPathInput()
		}
		ui.Row(c).Height(32).Items(ui.Center).Children(func() {
			state.declareSFTPAddress(c, folder, pathID, editID, crumbs, max(0, width-16), !local && site.view.busy, folder.displayFilename(folder.path)).Height(32).Grow(1)
		})
		order := &folder.sortOrder
		if !local {
			order = &site.view.detached.ui.sort[sideIndex(false)]
		}
		if clicked, ok := c.Canvas().ClickTarget(); ok && state.modal == modalNone {
			if clicked == editID && ready {
				c.After(func() {
					folder.resetPathInput()
					folder.pathEditing, state.pairPathFocus = true, pathID
				})
			} else if index, ok := clicked.In(crumbs); ok && ready && index < len(folder.crumbs) {
				location := folder.crumbs[index].path
				c.After(func() { navigate(location) })
			} else if col, ok := clicked.In(sortHits); ok && col < int(sftpColumnCount) {
				c.After(func() {
					order.toggle(col)
					folder.sortChosen = true
					folder.sortRows(*order)
					if !local {
						site.view.detached.selectionChanged(false)
					}
				})
			}
		}
		_, fileWidth := site.view.directoryTreeOwner().directoryPaneWidths(local, side, width)
		columns := state.sftpColumnMetrics(max(0, fileWidth-sftpPaneColumnInset), sftpColumnNameGap)
		if state.pairEdit.view == site.view {
			site.view.reconcileSFTPRename(c.Canvas(), !ready)
		}
		if folder.filterOpen {
			state.declareSFTPPaneSearch(c, site, tree.ID(scope, "filter-field"), func() {
				folder.rememberSelection()
				state.applySFTPFilter(site.view, folder, false)
			})
		}
		if local {
			state.declareLocalCoverage(c, folder, tree.ID(scope, "coverage"))
		}
		scratch := sftpWindowScratch{bounds: gfx.Rect{Width: width}}
		state.declareSFTPDirectory(c, site, side, &scratch, columns, nil)
		status, ink := state.sftpPaneItemStatus(site.view, folder, local, folder.selection.Len()), c.Theme().MutedForeground
		if site.view.errorText != "" {
			status, ink = site.view.errorText, state.pal.danger
		}
		ui.Text(c, status).FontSize(c.Theme().Metrics.FontSizeS).Color(ink).Ellipsis().LineHeight(20)
	})
}

// pairPathSite 找到当前接收路径输入的文件端点，仅允许编辑当前页面可写的路径框。
func (state *State) pairPathSite(id gfx.ID) (pairEndpoint, bool) {
	// 按屏幕位置定位；切换页面、弹出对话框或断开连接后停止接收输入。
	if state.activeSection == sectionRemotePair && state.modal == modalNone {
		if side, ok := id.In(pairPathFields); ok && side < len(state.remotePair) {
			site := state.remotePair[side]
			if state.pairPickers[side] == nil && site.kind != pairUnset && state.sftpPathVisible(site.folder()) && state.pairReady(site) {
				return site, true
			}
		}
	}
	return pairEndpoint{}, false
}

// pairFileManager 返回侧栏当前可直接挂载的标准本机和服务器文件管理器。
func (state *State) pairFileManager() *sftpWindow {
	if state.pairPickers[0] != nil || state.pairPickers[1] != nil {
		return nil
	}
	local, server := state.remotePair[0], state.remotePair[1]
	if local.kind == pairServer {
		local, server = server, local
	}
	// 同一目录模型同时供页签和侧栏使用，独立原生窗口保有自己的绘制宿主。
	if local.kind == pairLocal && server.kind == pairServer && local.view == server.view {
		w := server.view.detached
		if w != nil && w.window == nil && !w.closed {
			return w
		}
	}
	return nil
}

// bindPairFileManager 在设备类型确定后绑定原有文件浏览器，并保留用户已选的本地路径。
func (state *State) bindPairFileManager() {
	defer state.releaseUnusedPairManagers()
	for side, site := range state.remotePair {
		if site.kind != pairLocal {
			continue
		}
		peer := state.remotePair[1-side]
		dir := site.folder().path
		if dir == "" {
			dir = state.localSideStart()
		}
		if peer.kind != pairServer {
			// 从本机对服务器切到双本机时，两组本机目录各自保有生命周期。
			if site.view.detached != nil {
				state.newPairLocalDirectory(side, dir)
			}
			continue
		}
		w := peer.view.detached
		if w == nil || w.window != nil || w.view == site.view {
			continue
		}
		state.setPairEndpoint(side, pairEndpoint{kind: pairLocal, view: w.view})
		w.initialLocal = dir
		if w.view.worker != nil && w.view.lfolder.path != dir {
			state.navigateLocalDirectory(w.view, dir)
		}
	}
}

// firstLocal 按当前侧栏端点或窗口的临时顺序决定本机目录的位置。
func (w *sftpWindow) firstLocal() bool {
	state := w.owner
	if state.activeSection == sectionRemotePair && state.pairFileManager() == w {
		return state.remotePair[0].kind == pairLocal
	}
	return (state.sftpWindowOrder == sftpLocalLeft) != w.reverseOrder
}

// swapFilePanes 只交换正在浏览的两个位置，进行中的传输继续使用原目标目录。
func (w *sftpWindow) swapFilePanes() {
	if w.localListBlocked() {
		return
	}
	if w.owner.activeSection == sectionRemotePair && w.owner.pairFileManager() == w {
		w.owner.swapPairEndpoints()
	} else {
		w.reverseOrder = !w.reverseOrder
	}
	w.invalidate()
}

// choosePaneDevice 从既有 SSH 文件视图切到同一工作台的栏内选择器，沿用其连接和目录。
func (w *sftpWindow) choosePaneDevice(local bool, picker *pairDevicePicker) bool {
	state := w.owner
	if w.closed || w.localListBlocked() || w.view.worker == nil && !w.disconnected || w.view.sudo {
		return false
	}
	firstLocal := w.firstLocal()
	// 选择器属于主工作台，原生窗口回迁时保留所有后台操作和成功认证的会话。
	if w.window != nil {
		w.openTab()
	}
	localSide := sideIndex(firstLocal)
	state.setPairEndpoint(localSide, pairEndpoint{kind: pairLocal, view: w.view})
	state.setPairEndpoint(1-localSide, pairEndpoint{kind: pairServer, view: w.view})
	if w.disconnected {
		state.remotePair[1-localSide] = pairEndpoint{}
		state.bindPairFileManager()
	}
	state.pairPickers = [2]*pairDevicePicker{}
	state.pairMenu, state.pairEdit = pairFileMenu{}, pairFileTarget{}
	state.setActiveSection(sectionRemotePair)
	side := localSide
	if !local {
		side = 1 - localSide
	}
	if picker == nil {
		state.openPairPicker(side)
	} else {
		// 独立窗口确认选择后，继续使用该窗口正在编辑的目录或连接草稿。
		w.devicePicker, picker.origin = nil, nil
		state.pairPickers[side] = picker
	}
	return true
}

// releaseUnusedPairManagers 释放已替换的侧栏连接，将尚有传输或文件操作的会话保留在后台页签。
func (state *State) releaseUnusedPairManagers() {
	for _, w := range state.sftpWindows {
		if !w.sidebarOnly || w.closed || state.remotePair[0].view == w.view || state.remotePair[1].view == w.view {
			continue
		}
		// 在途任务仍拥有连接、进度和确认入口；切换设备不能中止这些工作。
		if w.hasWork() || w.view.localBusy || w.view.dialog != sftpDialogNone || w.view.busy && w.view.worker != nil && w.view.operation != sftpclient.OperationList {
			w.sidebarOnly = false
			state.sftpTabs = append(state.sftpTabs, w)
			state.rebuildFileTabOptions()
			continue
		}
		w.onClosed()
	}
}
