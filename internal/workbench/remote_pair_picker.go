package workbench

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// hitHostPairTransfer 是主机批量操作栏与右键菜单共用的双端传输入口。
var hitHostPairTransfer = tree.ID(pairPaneHits, "transfer-selected-hosts")

// pairPickerLayout 表示栏内设备目录的排列方式。
type pairPickerLayout uint8

const (
	pairPickerList pairPickerLayout = iota
	pairPickerTree
	pairPickerGrid
)

// pairDeviceKind 区分本机、主机库记录、目录分组和收藏链接。
type pairDeviceKind uint8

const (
	pairDeviceLocal pairDeviceKind = iota
	pairDeviceHost
	pairDeviceGroup
	pairDeviceLink
)

// pairDeviceRow 保存一个可见条目的稳定业务标识，过滤或排序后仍能找到原设备。
type pairDeviceRow struct {
	// kind 决定点击时是展开分组、浏览本机还是连接服务器。
	kind pairDeviceKind
	// hostID 指向主机库中的设备，与列表位置无关。
	hostID uint32
	// value 保存分组全名或已去除密码的收藏链接。
	value string
	// depth 保留分组树的目录层级。
	depth uint8
}

// pairDevicePicker 独立维护一个栏位的搜索、分组与手动连接草稿。
type pairDevicePicker struct {
	// origin 在独立文件页主动断开后保留当前目录的宿主，确认设备时才移交工作台。
	origin *sftpWindow
	// layout 是当前栏的列表、分组树或紧凑网格。
	layout pairPickerLayout
	// search 由本栏原生文本控件管理搜索词和输入法。
	search ui.Field
	// issue 保存待修改的地址或保存失败的原因。
	issue string
	// focus 将键盘焦点交给刚打开的搜索或地址输入框。
	focus bool
	// dirty 表示设备目录或筛选条件已经变化。
	dirty bool
	// closed 记录本栏收起的目录分组。
	closed map[string]bool
	// list 保存本栏结果列表的键盘焦点和滚动位置。
	list ui.ListState
	// rows 缓存过滤与排序后的设备条目。
	rows []pairDeviceRow
}

// selectedPairHosts 按勾选顺序返回适合 SFTP 互传的两台不同主机。
func (state *State) selectedPairHosts() (Host, Host, bool) {
	if len(state.hostSelections) != 2 || state.hostSelections[0] == state.hostSelections[1] {
		return Host{}, Host{}, false
	}
	// 在实际执行前重新读取主机，避免连接已经删除或修改了协议的条目。
	left, okLeft := state.hostByID(state.hostSelections[0])
	right, okRight := state.hostByID(state.hostSelections[1])
	return left, right, okLeft && okRight && left.supportsPairSFTP() && right.supportsPairSFTP()
}

// openSelectedPairHosts 从主机页一次绑定两个端点，保留原文件会话的后台任务。
func (state *State) openSelectedPairHosts() {
	left, right, ok := state.selectedPairHosts()
	if !ok {
		return
	}
	// 先释放旧栏位绑定，允许打开与上一组顺序相反的服务器组合。
	state.remotePair, state.pairPickers = [2]pairEndpoint{}, [2]*pairDevicePicker{}
	state.pairMenu, state.pairEdit = pairFileMenu{}, pairFileTarget{}
	state.selectPairServer(0, left, "")
	state.selectPairServer(1, right, "")
	state.setActiveSection(sectionRemotePair)
}

// newPairDevicePicker 默认按主机页的文件夹分组展示设备，各栏独立管理后续折叠状态。
func (state *State) newPairDevicePicker(focus bool) *pairDevicePicker {
	closed := make(map[string]bool)
	// 首次展开时沿用主机库的目录状态；搜索仍会临时展开命中的路径。
	for _, group := range state.hostGroups {
		closed[group.Name] = !group.Expanded
	}
	return &pairDevicePicker{layout: pairPickerTree, dirty: true, focus: focus, closed: closed}
}

// openPairPicker 将发起选择的一栏切换到设备目录，保留原文件视图以便返回。
func (state *State) openPairPicker(side int) {
	state.pairPickers[side] = state.newPairDevicePicker(true)
	// 目录行隐藏期间，其旧的右键命中范围不再生效。
	state.remotePair[side].rowScope = 0
}

// invalidatePairPickers 通知已展开的栏位重新读取主机、收藏与对侧占用情况。
func (state *State) invalidatePairPickers() {
	for _, w := range state.sftpWindows {
		if w.devicePicker != nil {
			w.devicePicker.dirty = true
			w.invalidate()
		}
	}
	for _, p := range state.pairPickers {
		if p != nil {
			p.dirty = true
		}
	}
}

// rebuildPairPicker 使用主机页的匹配、排序和分组规则构建本栏可用设备。
func (state *State) rebuildPairPicker(p *pairDevicePicker, side int) {
	p.rows, p.dirty = p.rows[:0], false
	words := strings.Fields(strings.ToLower(p.search.Text()))
	if matchesSearchWords(strings.ToLower(state.messages.SFTPWindow.Local), words) {
		p.rows = append(p.rows, pairDeviceRow{kind: pairDeviceLocal})
	}
	available := func(host Host) bool {
		// 独立文件窗口的对端始终为本机，与工作台当前打开的服务器无关。
		if p.origin != nil {
			return host.supportsPairSFTP()
		}
		return state.pairHostAllowed(side, host)
	}
	for _, link := range state.pairLinks {
		a, ok := parsePairLink(link)
		if ok && available(state.pairLinkHost(a)) &&
			matchesSearchWords(strings.ToLower(state.messages.PairSavedLinks+" "+link+" "+a.directory), words) {
			p.rows = append(p.rows, pairDeviceRow{kind: pairDeviceLink, value: link})
		}
	}
	var visible []int
	for i, host := range state.hosts {
		if available(host) && matchesHost(host, words) {
			visible = append(visible, i)
		}
	}
	state.sortHostIndexes(visible)
	if p.layout == pairPickerTree {
		// 共享主机页的层级和搜索时自动展开行为，折叠状态仅属于当前栏。
		rows := state.appendHostTreeRows(nil, visible, words, false, false, "", func(g hostGroup) bool { return !p.closed[g.Name] }, true)
		for _, row := range rows {
			if row.Kind == hostTreeGroup {
				p.rows = append(p.rows, pairDeviceRow{kind: pairDeviceGroup, value: state.hostGroups[row.GroupIndex].Name, depth: row.Depth})
			} else {
				p.rows = append(p.rows, pairDeviceRow{kind: pairDeviceHost, hostID: state.hosts[row.HostIndex].ID, depth: row.Depth})
			}
		}
		return
	}
	for _, index := range visible {
		p.rows = append(p.rows, pairDeviceRow{kind: pairDeviceHost, hostID: state.hosts[index].ID})
	}
}

// activatePairPicker 在用户确认目标时接管断开窗口的草稿，并过滤已失效的选择回调。
func (state *State) activatePairPicker(side int, p *pairDevicePicker) bool {
	if w := p.origin; w != nil {
		if w.devicePicker != p || !w.disconnected || side != sideIndex(!w.firstLocal()) {
			return false
		}
		// 浏览和折叠目录留在原窗口，仅确认连接或本机位置才进入传输工作台。
		w.choosePaneDevice(false, p)
	}
	return state.pairPickers[side] == p && state.activeSection == sectionRemotePair
}

// choosePairDevice 将目录内的点击或键盘确认交给该栏实际选择的目标。
func (state *State) choosePairDevice(side int, p *pairDevicePicker, item pairDeviceRow) {
	if item.kind == pairDeviceGroup {
		p.closed[item.value] = !p.closed[item.value]
		p.dirty = true
		return
	}
	if !state.activatePairPicker(side, p) {
		return
	}
	switch item.kind {
	case pairDeviceLocal:
		state.selectPairLocal(side)
	case pairDeviceHost:
		if host, ok := state.hostByID(item.hostID); ok {
			state.selectPairServer(side, host, "")
		}
	case pairDeviceLink:
		p.issue = state.connectPairLink(side, item.value, false)
	}
}

// declarePairPicker 在栏内显示主机目录，并将手动连接交给共用的顶部连接栏。
func (state *State) declarePairPicker(c ui.C, p *pairDevicePicker, side int, width float32, label string) {
	m := state.messages
	scope := tree.Sub(pairPaneHits, gfx.Index(side))
	ui.Row(c).FillWidth().Height(30).Items(ui.Center).Gap(5).Children(func() {
		canGoBack := p.origin == nil && state.remotePair[side].kind != pairUnset
		if canGoBack && state.declareIconButton(c, tree.ID(scope, "picker-back"), iconChevronLeft, m.Tools.FilesBack, false, iconButtonQuiet).Size(28, 28).Clicked() {
			c.After(func() { state.pairPickers[side] = nil })
		}
		ui.Text(c, label).Bold().Grow(1).MinWidth(0).Ellipsis()
		if w := p.origin; w != nil {
			if ui.Button(c, m.ConnRetry).Small().Ghost().Icon(lucideIcons[iconRefresh]).IconOnly().Tooltip(m.ConnRetry).Clicked() {
				c.After(w.resumeFileConnection)
			}
		}
		button := ui.Button(c, m.PairManualLink).Small().Ghost().Icon(lucideIcons[iconLink]).Tooltip(m.PairManualLink)
		if width < 340 {
			button = button.IconOnly().Size(28, 28)
		}
		if button.Clicked() {
			c.After(func() { state.openSFTPQuick(p.origin, side) })
		}
	})
	fieldID := sftpConnectionFields.At(5 + side)
	if p.focus {
		c.Canvas().RequestFocusOnce(fieldID)
		p.focus = false
	}
	ui.Row(c).FillWidth().Height(32).Items(ui.Center).Gap(2).Children(func() {
		input := ui.TextField(c, &p.search, m.PairSearch, m.PairSearch, ui.WithID(fieldID)).
			Icon(lucideIcons[iconSearch]).Height(30).MinWidth(0).Grow(1)
		if p.search.Text() != "" {
			input = input.Action(lucideIcons[iconClose], m.SearchClear)
			if input.ActionClicked() {
				p.search.SetText("")
				p.dirty = true
			}
		}
		if input.Changed() {
			p.dirty = true
			p.list.ScrollTo(0, ui.ListStart)
		}
		if input.Submitted() && len(p.rows) > 0 {
			c.Canvas().RequestFocus(p.list.RowID(0))
		}
		for _, mode := range []pairPickerLayout{pairPickerTree, pairPickerList, pairPickerGrid} {
			icons := [...]uint8{iconRows2, iconListTree, iconHome}
			labels := [...]string{m.Tools.HostViewList, m.Tools.HostViewTree, m.Tools.HostViewGrid}
			style := iconButtonQuiet
			if p.layout == mode {
				style = iconButtonActive
			}
			if state.declareIconButton(c, tree.Sub(scope, tree.Name("picker-layout")).At(int(mode)), icons[mode], labels[mode], false, style).Size(26, 26).Clicked() {
				p.layout, p.dirty = mode, true
				p.list.ScrollTo(0, ui.ListStart)
			}
		}
	})
	if p.dirty {
		state.rebuildPairPicker(p, side)
	}
	state.declarePairDevices(c, p, side, width)
	if p.issue != "" {
		ui.Paragraph(c, p.issue, 3).Color(state.pal.danger)
	}
}

// declarePairDevices 虚拟化设备结果，紧凑网格仍使用平面行，与列表共享操作入口。
func (state *State) declarePairDevices(c ui.C, p *pairDevicePicker, side int, width float32) {
	if len(p.rows) == 0 {
		ui.Text(c, state.messages.PairNoMatch).Color(state.pal.muted).LineHeight(32)
		return
	}
	columns := 1
	if p.layout == pairPickerGrid {
		columns = max(1, int(width/190))
	}
	total := (len(p.rows) + columns - 1) / columns
	ui.List(c, &p.list, total, func(row ui.ListRow) {
		row.Element.Height(42).Items(ui.Center).Children(func() {
			for col := 0; col < columns; col++ {
				index := row.Index*columns + col
				if index >= len(p.rows) {
					break
				}
				state.declarePairDeviceRow(row.C.KeyInt(col), p, side, p.rows[index], (width-catalogBarGutter)/float32(columns))
			}
		})
	}).Grow(1).Basis(0).MinHeight(0).FillWidth().Scrollbars().Label(state.messages.PairSearch)
	// 从搜索框移入列表后，回车可选择当前行；网格内各设备按钮也能独立获得焦点。
	if i, submitted := p.list.Submitted(); submitted && i >= 0 && i < total {
		item := p.rows[i*columns]
		c.After(func() { state.choosePairDevice(side, p, item) })
	}
}

// declarePairDeviceRow 沿用主机徽标、名称、地址和分组图标，按钮覆盖整个条目。
func (state *State) declarePairDeviceRow(c ui.C, p *pairDevicePicker, side int, item pairDeviceRow, width float32) {
	m, pal := state.messages, state.pal
	label, detail, icon := m.SFTPWindow.Local, "", uint8(iconDesktop)
	var host Host
	switch item.kind {
	case pairDeviceHost:
		var ok bool
		if host, ok = state.hostByID(item.hostID); !ok {
			return
		}
		label = state.hostPrivacySemanticLabel(host)
		if !state.hostPrivacy.addressHidden() && !state.hostPrivacy.userHidden() {
			detail = state.sessionAddress(host)
		}
	case pairDeviceGroup:
		label, icon = item.value, iconFolderSolidOpen
		if p.closed[item.value] && p.search.Text() == "" {
			icon = iconFolderSolid
		}
		if label == "" {
			label = m.HostGroupDefault
		}
	case pairDeviceLink:
		icon, label = iconStar, m.PairSavedLinks
		if !state.hostPrivacy.addressHidden() && !state.hostPrivacy.userHidden() {
			label, detail = item.value, m.PairSavedLinks
		}
	case pairDeviceLocal:
		if site := state.remotePair[side]; p.origin == nil && site.kind == pairLocal {
			detail = site.folder().path
		}
	}
	button := ui.ButtonBase(c, label).Width(max(0, width)).Height(40).PadLeft(min(float32(item.depth)*12+6, width*.3)).
		Gap(8).Items(ui.Center).Hover(ui.Look{}.Background(pal.surfaceHot)).Focus(ui.Look{}.Ring(1, pal.focus))
	button.Children(func() {
		if item.kind == pairDeviceHost {
			ui.Slot(c).Size(22, 22).Shrink(0).Draw(func(d *ui.DrawContext) { state.paintHostCatalogIcon(d.Canvas, host, d.Rect, pal.workspace) })
		} else {
			ui.Icon(c, lucideIcons[icon]).Size(18, 18).Color(pal.muted).Shrink(0)
		}
		ui.Column(c).MinWidth(0).Grow(1).Children(func() {
			ui.Text(c, label).FontSize(metrics.FontSizeM).Ellipsis()
			if detail != "" {
				ui.Text(c, detail).FontSize(metrics.FontSizeS).Color(pal.muted).Ellipsis()
			}
		})
	})
	if button.Clicked() {
		c.After(func() { state.choosePairDevice(side, p, item) })
	}
}
