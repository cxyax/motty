package workbench

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// sftpConnectionFields 为快速连接和设备搜索保留文本焦点，避免触发目录快捷键。
var sftpConnectionFields = tree.Sub(pairPaneHits, tree.Name("connection-fields"))
var hitSFTPQuickOpen = tree.ID(pairPaneHits, "quick-connect")

// editingConnectionField 让文本控件独立处理删除、复制和粘贴。
func editingConnectionField(id gfx.ID) bool {
	return id.Scope() == sftpConnectionFields
}

// declareSFTPConnectionBar 只保留工作区操作；连接信息在弹窗中填写。
func (state *State) declareSFTPConnectionBar(c ui.C, w *sftpWindow) float32 {
	m := state.messages
	const height = float32(34)
	pick := w == nil || !state.terminalOnly && !state.elevated && w.session.host.supportsPairSFTP()
	blocked := state.modal != modalNone || w != nil && w.localListBlocked()
	ui.Row(c).FillWidth().Height(height).Shrink(0).PadX(sftpWindowPad).Gap(6).Items(ui.Center).Children(func() {
		ui.Text(c, m.RemotePair).Bold().MinWidth(0).Ellipsis().Grow(1)
		if pick && ui.Button(c, m.PairQuickConnect).Small().Ghost().Icon(lucideIcons[iconLink]).
			Hit(hitSFTPQuickOpen, m.PairQuickConnect).Disabled(blocked).Clicked() {
			c.After(func() {
				side := 1
				if w != nil {
					side = sideIndex(!w.firstLocal())
				} else if state.remotePair[0].kind == pairUnset && state.remotePair[1].kind != pairUnset {
					side = 0
				}
				state.openSFTPQuick(w, side)
			})
		}
		if ui.Button(c, m.PairRefreshBoth).Small().Ghost().Icon(lucideIcons[iconRefresh]).Disabled(blocked).Clicked() {
			c.After(func() { state.refreshSFTPPanes(w) })
		}
	})
	return height
}

// refreshSFTPPanes 刷新当前可浏览的目录，尚未选择设备的一侧重新读取主机目录。
func (state *State) refreshSFTPPanes(w *sftpWindow) {
	if w != nil {
		if w.view.lfolder.path != "" && state.sftpNavigationReady(w.view, true) {
			w.refresh(true)
		}
		if w.connected() && state.sftpNavigationReady(w.view, false) {
			w.refresh(false)
		}
		if w.devicePicker != nil {
			w.devicePicker.dirty = true
		}
		return
	}
	// 每侧单独核对连接与操作状态，刷新不会唤醒已经断开的连接。
	for side, site := range state.remotePair {
		if picker := state.pairPickers[side]; picker != nil {
			picker.dirty = true
			continue
		}
		if !state.pairReady(site) {
			continue
		}
		if site.kind == pairLocal {
			state.refreshLocalDirectory(site.view)
		} else {
			site.view.detached.refresh(false)
		}
	}
}
