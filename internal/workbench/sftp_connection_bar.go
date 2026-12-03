package workbench

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// sftpConnectionFields 为连接参数和设备搜索保留文本编辑焦点，避免触发目录快捷键。
var sftpConnectionFields = tree.Sub(pairPaneHits, tree.Name("connection-fields"))

// editingConnectionField 让文本控件独立处理删除、复制和粘贴。
func editingConnectionField(id gfx.ID) bool {
	// 连接栏和两侧搜索框共用同一命中范围。
	return id.Scope() == sftpConnectionFields
}

// sftpConnectionForm 管理文件传输顶部连接栏的参数与目标，提交后即释放认证草稿。
type sftpConnectionForm struct {
	// side 是本次连接的屏幕栏位，左侧为 0，右侧为 1。
	side int
	// issue 显示输入校验或保存连接失败的原因。
	issue string
	// focus 只在打开或切换输入方式时聚焦主机地址。
	focus bool
	// address 仅在手动连接期间持有用户输入的完整链接。
	address ui.Field
	// byURL 在完整链接与独立连接参数之间切换，两份草稿分别保存。
	byURL bool
	// host 为服务器名称或 IPv6 地址。
	host ui.Field
	// port 为空时使用 SFTP 默认端口。
	port ui.Field
	// user 向 SSH 认证流程提供可选登录名。
	user ui.Field
	// password 只用于本次连接，在离开表单时释放。
	password ui.Field
	// directory 指定连接成功后首先打开的路径。
	directory ui.Field
	// save 只在用户主动勾选后收藏地址。
	save bool
}

// quickConnectionSlot 返回实际宿主的草稿位置，侧栏切换浏览模型仍沿用自己的输入。
func (state *State) quickConnectionSlot(w *sftpWindow) **sftpConnectionForm {
	if w == nil || w.window == nil && state.activeSection == sectionRemotePair && state.pairFileManager() == w {
		return &state.pairQuick
	}
	// 原生窗口和独立页签之间移动时，草稿随文件会话一起移动。
	return &w.quickConnect
}

// openSFTPQuick 将公共连接栏定向到点击的一侧，切换目标时保留正在填写的信息。
func (state *State) openSFTPQuick(w *sftpWindow, side int) {
	slot := state.quickConnectionSlot(w)
	if *slot == nil {
		*slot = &sftpConnectionForm{}
	}
	// 只有显式打开连接栏才聚焦文本控件。
	(*slot).side, (*slot).focus, (*slot).issue = side, true, ""
}

// declareSFTPConnectionBar 在文件列表上方排列连接操作，按可用宽度决定表单换行。
func (state *State) declareSFTPConnectionBar(c ui.C, width float32, w *sftpWindow) float32 {
	m := state.messages
	slot := state.quickConnectionSlot(w)
	form := *slot
	height := float32(34)
	pick := w == nil || !state.terminalOnly && !state.elevated && w.session.host.supportsPairSFTP()
	blocked := state.modal != modalNone || w != nil && w.localListBlocked()
	ui.Row(c).FillWidth().Height(height).Shrink(0).PadX(sftpWindowPad).Gap(6).Items(ui.Center).Children(func() {
		ui.Text(c, m.RemotePair).Bold().MinWidth(0).Ellipsis().Grow(1)
		if pick && ui.Button(c, m.PairQuickConnect).Small().Ghost().Icon(lucideIcons[iconLink]).Disabled(blocked).Clicked() {
			c.After(func() {
				if form != nil {
					*slot = nil
					return
				}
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
	if !pick || form == nil {
		return height
	}
	// 窄窗口将认证参数移至第二行，提交操作始终留在可见区域。
	compact := width < 740
	rowHeight := float32(34)
	formHeight := 2 * rowHeight
	if compact && !form.byURL {
		formHeight += rowHeight
	}
	if form.issue != "" {
		formHeight += 22
	}
	ui.Column(c).Height(formHeight).FillWidth().Shrink(0).PadX(sftpWindowPad).Children(func() {
		fieldID := sftpConnectionFields.At(0)
		if form.focus {
			c.Canvas().RequestFocusOnce(fieldID)
			form.focus = false
		}
		submitted := false
		credentials := func() {
			ui.TextField(c, &form.user, m.FieldUser, m.FieldUser, ui.WithID(sftpConnectionFields.At(1))).Grow(1).Basis(0).MinWidth(0)
			ui.TextField(c, &form.password, m.FieldPassword, m.FieldPassword, ui.WithID(sftpConnectionFields.At(2))).Secure().Grow(1).Basis(0).MinWidth(0)
			ui.TextField(c, &form.port, m.FieldPort, "22", ui.WithID(sftpConnectionFields.At(3))).Width(60)
		}
		ui.Row(c).Height(rowHeight).FillWidth().Gap(6).Items(ui.Center).Children(func() {
			if form.byURL {
				submitted = ui.TextField(c, &form.address, "SFTP URL", "sftp://user@host:22/path", ui.WithID(fieldID)).Grow(1).MinWidth(0).Submitted()
			} else {
				submitted = ui.TextField(c, &form.host, m.FieldAddress, "sftp.example.com", ui.WithID(fieldID)).Grow(1).Basis(0).MinWidth(0).Submitted()
				if !compact {
					credentials()
				}
				ui.TextField(c, &form.directory, m.SFTPWindow.BookmarkRemote, "/", ui.WithID(sftpConnectionFields.At(4))).Grow(1).Basis(0).MinWidth(0)
			}
		})
		if compact && !form.byURL {
			ui.Row(c).Height(rowHeight).FillWidth().Gap(6).Items(ui.Center).Children(credentials)
		}
		ui.Row(c).Height(rowHeight).FillWidth().Gap(6).Items(ui.Center).Children(func() {
			label := "SFTP URL"
			if form.byURL {
				label = m.PairConnectionFields
			}
			if ui.Button(c, label).Small().Ghost().Clicked() {
				c.After(func() { form.byURL, form.focus = !form.byURL, true })
			}
			ui.Choice(c, &form.side, []int{0, 1}, func(side int) string {
				return [...]string{m.PairTargetLeft, m.PairTargetRight}[side]
			}).Width(100)
			ui.Checkbox(c, &form.save, m.PairSaveLink)
			ui.Spacer(c).Grow(1)
			if ui.Button(c, m.Connect).Small().Disabled(blocked).Clicked() || submitted && !blocked {
				c.After(func() {
					if *slot == form {
						state.submitSFTPQuick(w, form)
					}
				})
			}
		})
		if form.issue != "" {
			ui.Text(c, form.issue).Color(state.pal.danger).Ellipsis()
		}
	})
	return height + formHeight
}

// submitSFTPQuick 先校验输入，再向指定栏位交付连接，成功后清理密码。
func (state *State) submitSFTPQuick(w *sftpWindow, form *sftpConnectionForm) {
	address, ok := form.serverAddress()
	if !ok {
		form.issue = state.messages.PairBadLink
		return
	}
	slot := state.quickConnectionSlot(w)
	if slot != &state.pairQuick {
		// 独立文件窗口只在确认目标后回迁，侧栏端点组合直接复用现有目录。
		if !w.choosePaneDevice((form.side == 0) == w.firstLocal(), nil) {
			return
		}
		*slot, state.pairQuick = nil, form
	}
	form.issue = state.connectPairAddress(form.side, address, form.save)
	if form.issue == "" {
		state.pairQuick = nil
	}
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
