package workbench

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
	"openterm/internal/desktop"
	"openterm/internal/sshconn"
	layoutcore "openterm/internal/workspace"
)

// errOverviewPicture 表示远端还没有交付可定位指针的桌面画面。
var errOverviewPicture = errors.New("desktop frame unavailable")

// overviewPictures 将小窗的指针事件路由至那一个会话。
var overviewPictures = tree.Feature("desktop-overview-pictures")

// 广播弹窗拥有独立的关闭和背景命中区域。
var (
	hitDesktopBroadcastClose   = tree.ID(workspaceHeaderHits, "rdp-broadcast-close")
	hitDesktopBroadcastDismiss = tree.ID(workspaceHeaderHits, "rdp-broadcast-dismiss")
)

// desktopOverviewState 保存当前工作区一次人工广播的命令及收件设备。
type desktopOverviewState struct {
	// workspace 绑定打开弹窗时的工作区，切换标签后旧命令立即失效。
	workspace layoutcore.WorkspaceID
	// snippet 仅选择要填入草稿的快捷命令，不采用快捷命令的自动执行选项。
	snippet int
	// clickWorkspace 仅授权对应总览中的下一次同步单击。
	clickWorkspace layoutcore.WorkspaceID
	// selection 保存预览区本轮框选的起点、范围及初始选区。
	selection overviewSelection
	// allTargets 为全选复选框提供跨帧稳定的绑定地址。
	allTargets bool
	// lastToggle 记住单击改变的连接，以免双击打开桌面时同时改变广播选区。
	lastToggle *desktopView
	// page 指定广播弹窗当前的命令、应用或文件操作页。
	page overviewPage
	// editor 共享文本域的光标，供换行按钮在选区处插入换行。
	editor text.Editor
	// app 保存用户要启动的程序名或可执行文件路径。
	app ui.Field
	// files 保存本次广播选择的本地文件和目标位置。
	files overviewDistributionState
	// focusCommand 在插入换行后把键盘还给弹窗中的草稿。
	focusCommand bool
	// command 保存尚未发送的广播文本。
	command ui.Field
	// refreshing 记录仍在投递的刷新请求数。
	refreshing int
	// busy 防止两个输入动作在同一台设备上交错。
	busy bool
	// tool 是正在等待用户确认运行窗口就绪的程序名。
	tool string
	// prepared 仅保存确实收到 Win+R 的同一批会话。
	prepared map[uint32]*desktopView
	// generation 区分离开页面前后两次广播操作。
	generation uint64
	// result 展示本轮已投递的台数及失败主机。
	result string
}

// selectedDesktopHosts 判断当前主机多选是否可以一起进入桌面总览。
func (state *State) selectedDesktopHosts() bool {
	// 混选其他协议时保留主机目录原有的工作区操作。
	for _, id := range state.hostSelections {
		host, ok := state.hostByID(id)
		if !ok || !workspaceRDP.accepts(host) {
			return false
		}
	}
	return len(state.hostSelections) != 0
}

// openDesktopBroadcast 在受管理的 RDP 工作区中拦截广播动作，显式打开目标选择弹窗。
func (state *State) openDesktopBroadcast() bool {
	id := state.deck.ActiveWorkspace()
	if state.activeSection != sectionTerminal || !state.workspaceManaged(id) || state.workspaceModeOf(id) != workspaceRDP {
		return false
	}
	if state.modal != modalNone || state.appAccessBlocked() {
		return true
	}
	// 延用总览选区，释放键鼠捕获，使输入法和快捷键归弹窗所有。
	state.clearBroadcast()
	state.resetDesktopBroadcast()
	state.desktopOverview.workspace = id
	state.desktopOverview.command.Bind(&state.desktopOverview.editor)
	for _, s := range state.overviewSessions() {
		if s.desk != nil {
			s.desk.releaseInput()
		}
	}
	state.modal = modalDesktopBroadcast
	return true
}

// resetDesktopBroadcast 清除本轮草稿和运行许可，保留各预览卡的机器选区。
func (state *State) resetDesktopBroadcast() {
	o := &state.desktopOverview
	// 未结束的任务继续持有 busy，结果可写入历史但不能改写下一轮的草稿。
	o.generation++
	o.workspace, o.clickWorkspace, o.snippet, o.page = 0, 0, -1, overviewCommandsPage
	o.editor, o.command, o.app = text.Editor{}, ui.Field{}, ui.Field{}
	o.focusCommand, o.lastToggle = false, nil
	o.files.stop()
	o.files, o.selection = overviewDistributionState{}, overviewSelection{}
	o.prepared, o.tool, o.result = nil, "", ""
}

// overviewSessions 按当前工作区窗格的顺序取得 RDP 会话，其他标签不会成为广播目标。
func (state *State) overviewSessions() []*Session {
	var sessions []*Session
	for _, pane := range state.deck.Panes(state.deck.ActiveWorkspace(), nil) {
		if s, ok := state.sessionByIDPointer(uint32(pane.SessionID)); ok && s.host.Protocol == protocolRDP {
			sessions = append(sessions, s)
		}
	}
	return sessions
}

// desktopBroadcastVisible 核对工作区和弹窗身份，阻止关闭或切换后继续发送。
func (state *State) desktopBroadcastVisible() bool {
	return state.modal == modalDesktopBroadcast && state.activeSection == sectionTerminal &&
		state.desktopOverview.workspace == state.deck.ActiveWorkspace() && !state.appAccessBlocked()
}

// refreshDesktopOverview 将每个在线连接最新收到的完整帧重新提交给绘图表面。
func (state *State) refreshDesktopOverview() {
	o := &state.desktopOverview
	if o.refreshing > 0 {
		return
	}
	generation := o.generation
	for _, s := range state.overviewSessions() {
		v := s.desk
		if v == nil || v.ended {
			continue
		}
		// 先显示已到达的更新，然后通过各协议自身的请求通道索取完整画面。
		v.present()
		if source, ok := v.session.(desktop.FrameRefresher); ok {
			o.refreshing++
			title := s.Title
			go func() {
				err := source.RefreshFrame()
				state.aiPost(func(state *State) {
					state.desktopOverview.refreshing--
					if err != nil && generation == state.desktopOverview.generation {
						state.showActionWarning(title, err.Error())
					}
				})
			}()
		}
	}
}

// declareDesktopBroadcastDialog 在同一目标清单下分开展示命令、软件和文件操作。
func (state *State) declareDesktopBroadcastDialog(c ui.C) {
	if state.modal != modalDesktopBroadcast {
		return
	}
	if !state.desktopBroadcastVisible() {
		c.After(state.closeModal)
		return
	}
	o, m := &state.desktopOverview, state.messages
	sessions := state.overviewSessions()
	width := min(float32(740), max(float32(1), c.Bounds().Width-32))
	dialog := ui.Dialog(c, ui.DialogSpec{
		Title: m.WorkspaceHeaderBroadcast, Width: width, Scope: dialogScope, Layer: dialogLayer,
		DismissID: hitDesktopBroadcastDismiss, CloseID: hitDesktopBroadcastClose, InitialFocusID: hitDesktopBroadcastClose,
	})
	dialog.Body(func() {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			count, online, windows := 0, 0, true
			for _, s := range sessions {
				if v := s.desk; v != nil && !v.ended {
					online++
					if v.overviewTarget {
						count++
						windows = windows && autoIconSystem(s.host.System, s.host.Protocol) == sshconn.SystemWindows
					}
				}
			}
			frozen := o.busy || o.tool != ""
			ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf(m.OverviewTargets, count)).Weight(gfx.WeightSemibold).Grow(1)
				o.allTargets = count == online && count > 0
				if ui.Checkbox(c, &o.allTargets, m.MenuSelectAll).Disabled(frozen || online == 0).Changed() {
					c.After(func() {
						for _, s := range state.overviewSessions() {
							if v := s.desk; v != nil && !v.ended {
								v.overviewTarget = o.allTargets
							}
						}
					})
				}
			})
			// 缩略图保留运行窗口和目录就绪的可见反馈，单台机器也保持小窗尺寸。
			cols := max(1, int((width-48)/165))
			tileWidth := min(float32(212), (width-60-float32(cols-1)*8)/float32(cols))
			height := min(float32(170), float32((len(sessions)+cols-1)/cols)*(tileWidth*9/16+37))
			ui.Scroll(c).Height(min(height, max(float32(60), c.Bounds().Height*.24))).FillWidth().Scrollbars().Label(m.DesktopOverview).Children(func() {
				ui.Column(c).FillWidth().Gap(5).Children(func() {
					for start := 0; start < len(sessions); start += cols {
						ui.Row(c.KeyInt(start)).FillWidth().Gap(8).Children(func() {
							for _, s := range sessions[start:min(start+cols, len(sessions))] {
								ui.Column(c.KeyInt(int(s.ID))).Width(tileWidth).Radius(radius.control).Border(1, state.pal.line).Clip().Children(func() {
									if v := s.desk; v != nil && !v.ended {
										ui.Checkbox(c, &v.overviewTarget, s.Title).Height(28).FillWidth().Disabled(frozen)
									} else {
										ui.Text(c, s.Title).Height(28).Color(state.pal.muted).Ellipsis()
									}
									state.declareOverviewPicture(c, s, tileWidth*9/16, false)
								})
							}
						})
					}
				})
			})
			pages := []overviewPage{overviewCommandsPage, overviewAppsPage, overviewFilesPage}
			labels := [...]string{m.OverviewCommands, m.OverviewApps, m.OverviewFiles}
			ui.Tabs(c, &o.page, pages, func(p overviewPage) string { return labels[p] }).Line().FillWidth().Disabled(frozen)
			blocked := frozen || count == 0
			switch o.page {
			case overviewCommandsPage:
				state.declareOverviewCommands(c, blocked)
			case overviewAppsPage:
				state.declareOverviewApps(c, blocked || !windows)
			case overviewFilesPage:
				state.declareOverviewFiles(c, count, blocked)
			}
			if o.result != "" {
				ui.Paragraph(c, o.result, 3).FontSize(metrics.FontSizeS).Color(state.pal.muted)
			}
		})
	})
}

// overviewInput 区分人工输入、提交命令、打开运行对话框和确认启动工具。
type overviewInput uint8

const (
	overviewType overviewInput = iota
	overviewEnter
	overviewRunDialog
	overviewLaunch
	overviewClick
	// overviewReturn 单独投递一次回车，保留输入框里的草稿。
	overviewReturn
	// overviewCloseShells 只请求关闭本连接在工作区中启动的命令行。
	overviewCloseShells
)

// singleDesktopCommand 限定一次投递为一条非空命令，禁止回车等控制字符进入输入流。
func singleDesktopCommand(value string) bool {
	// 校验原文后原样投递，保留命令中的引号和空格。
	return validOverviewText(value) && !strings.ContainsFunc(value, unicode.IsControl)
}

// sendOverviewInput 固定当前用户选中的会话实例，并发投递一次按键或文本。
func (state *State) sendOverviewInput(action overviewInput, value string, position gfx.Point) {
	o := &state.desktopOverview
	if o.busy {
		return
	}
	if action == overviewClick {
		if !state.rdpPreviewVisible() || state.modal != modalNone || state.appAccessBlocked() {
			return
		}
	} else if !state.desktopBroadcastVisible() {
		return
	}
	if (action == overviewType || action == overviewEnter) && !validOverviewText(value) ||
		(action == overviewRunDialog || action == overviewLaunch) && !singleDesktopCommand(value) {
		return
	}
	if o.tool != "" && action != overviewLaunch || action == overviewLaunch && o.tool != value {
		return
	}
	targets := make(map[uint32]*desktopView)
	names := make(map[uint32]string)
	private := make(map[uint32]bool)
	for _, s := range state.overviewSessions() {
		v := s.desk
		if v == nil || v.ended || !v.overviewTarget {
			continue
		}
		if action == overviewLaunch && o.prepared[s.ID] != v {
			continue
		}
		if (action == overviewRunDialog || action == overviewLaunch || action == overviewCloseShells) && autoIconSystem(s.host.System, s.host.Protocol) != sshconn.SystemWindows {
			return
		}
		targets[s.ID], names[s.ID], private[s.ID] = v, s.Title, s.host.NoHistory
	}
	if len(targets) == 0 {
		return
	}
	// 工作线程仅持有当前的协议连接，重连后的会话不会收到旧广播。
	o.busy = true
	o.tool, o.prepared = "", nil
	scope := state.workspaceHistoryScope(state.deck.ActiveWorkspace())
	workspace := state.deck.ActiveWorkspace()
	historyAction, detail := state.overviewOperationDetail(action, value, position)
	generation := o.generation
	// delivery 保留单台设备的投递结果，供窗口线程汇总。
	type delivery struct {
		// id 对应投递开始时的会话。
		id uint32
		// err 是协议端的发送结果。
		err error
	}
	results := make(chan delivery, len(targets))
	for id, v := range targets {
		v.desktopUserInput()
		remote := v.session
		if action == overviewClick {
			// 根据每个远端的分辨率换算相对坐标。
			pos := position
			go func() {
				width, height := remote.Size()
				if width <= 0 || height <= 0 {
					results <- delivery{id, errOverviewPicture}
					return
				}
				x, y := int(pos.X*float32(width-1)), int(pos.Y*float32(height-1))
				err := remote.SendPointer(x, y, desktop.ButtonLeft)
				if err == nil {
					err = remote.SendPointer(x, y, 0)
				}
				results <- delivery{id, err}
			}()
		} else {
			tag := v.overviewShellID
			if action == overviewLaunch && overviewIsShell(value) {
				tag = v.overviewShellTag()
			}
			go func() { results <- delivery{id, deliverOverviewInput(remote, action, value, tag)} }()
		}
	}
	go func() {
		var failures []string
		delivered := make(map[uint32]*desktopView)
		for range targets {
			result := <-results
			if result.err != nil {
				failures = append(failures, names[result.id]+" · "+result.err.Error())
			} else {
				delivered[result.id] = targets[result.id]
			}
		}
		state.aiPost(func(state *State) {
			o := &state.desktopOverview
			o.busy = false
			// 即使用户已切换到别的标签或关闭弹窗，已发出的操作仍归发起工作区。
			for id := range targets {
				if private[id] {
					continue
				}
				state.recordWorkspaceOperation(scope, names[id], historyAction, detail, delivered[id] != nil)
			}
			if action == overviewClick && state.deck.ActiveWorkspace() == workspace && state.rdpPreviewVisible() && state.modal == modalNone {
				state.status = fmt.Sprintf(state.messages.OverviewSent, len(delivered), len(targets))
				if len(failures) != 0 {
					state.showActionWarning(state.messages.OverviewClicks, strings.Join(failures, ", "))
				}
				return
			}
			if o.generation != generation || !state.desktopBroadcastVisible() {
				return
			}
			if action == overviewLaunch {
				state.rememberOverviewFileFolder(value, delivered)
			}
			if (action == overviewType || action == overviewEnter) && len(delivered) == len(targets) {
				o.command.SetText("")
			}
			o.result = fmt.Sprintf(state.messages.OverviewSent, len(delivered), len(targets))
			if len(failures) > 0 {
				o.result += " · " + strings.Join(failures, ", ")
			}
			if action == overviewRunDialog && len(delivered) > 0 {
				o.tool, o.prepared = value, delivered
			}
		})
	}()
}

// overviewOperationDetail 为命令历史区分编辑文本、提交、工具准备与一次性的同步坐标。
func (state *State) overviewOperationDetail(action overviewInput, value string, position gfx.Point) (workspaceAction, string) {
	switch action {
	case overviewEnter:
		return workspaceActionCommand, value
	case overviewReturn:
		return workspaceActionShortcut, "Enter"
	case overviewRunDialog:
		return workspaceActionShortcut, "Win+R"
	case overviewLaunch:
		return workspaceActionTool, value
	case overviewCloseShells:
		return workspaceActionCloseShell, "CMD / PowerShell"
	case overviewClick:
		return workspaceActionClick, fmt.Sprintf("%.1f%% × %.1f%%", position.X*100, position.Y*100)
	default:
		return workspaceActionText, value
	}
}

// deliverOverviewInput 将一次广播投递给指定协议连接，按键释放与按下配对。
func deliverOverviewInput(remote desktop.Session, action overviewInput, value, shellTag string) error {
	// 特殊按键始终由协议发送，用户确认运行窗口就绪后才投递启动参数。
	switch action {
	case overviewReturn:
		return tapOverviewKey(remote, desktop.KeyEvent{Key: desktop.KeyEnter})
	case overviewRunDialog:
		return overviewChord(remote, desktop.KeyMeta, 'r')
	case overviewCloseShells:
		return closeOverviewShells(remote, shellTag)
	case overviewLaunch:
		if !singleDesktopCommand(value) {
			return errOverviewInput
		}
		if overviewIsShell(value) {
			if shellTag == "" {
				return errOverviewInput
			}
			value = overviewTaggedShell(value, shellTag)
		}
		if err := overviewChord(remote, desktop.KeyControl, 'a'); err != nil {
			return err
		}
	case overviewType, overviewEnter:
		if !validOverviewText(value) {
			return errOverviewInput
		}
	default:
		return errOverviewInput
	}
	// 后端按实际换行顺序输入；草稿末尾已有回车时无需额外提交空白行。
	if err := remote.SendText(value); err != nil {
		return err
	}
	if action == overviewType || strings.HasSuffix(value, "\n") || strings.HasSuffix(value, "\r") {
		return nil
	}
	return tapOverviewKey(remote, desktop.KeyEvent{Key: desktop.KeyEnter})
}

// tapOverviewKey 发送同一个非物理按键的按下和释放，并保留后端错误。
func tapOverviewKey(remote desktop.Session, key desktop.KeyEvent) error {
	key.Down = true
	if err := remote.SendKey(key); err != nil {
		return err
	}
	key.Down = false
	return remote.SendKey(key)
}
