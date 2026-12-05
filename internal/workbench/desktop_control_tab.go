package workbench

import layoutcore "openterm/internal/workspace"

// desktopControlTab 让普通顶层窗格可以控制总览中的同一条连接，原工作区继续拥有会话。
type desktopControlTab struct {
	// source 是实际接收绘制更新、输入、重连和日志的桌面会话。
	source uint32
	// presentation 只用于布局绑定，没有独立的协议连接，也不会被持久化。
	presentation layoutcore.SessionID
}

// openDesktopControlTab 将预览对应的实时桌面放到独立标签，重复打开时激活已有标签。
func (state *State) openDesktopControlTab(sessionID uint32) {
	session, ok := state.sessionByIDPointer(sessionID)
	if !ok || session.host.Protocol != protocolRDP {
		return
	}
	// 每个拥有连接的会话至多对应一个控制标签，切换时复用画面、剪贴板与认证。
	for id, tab := range state.desktopControlTabs {
		if tab.source == sessionID {
			state.activateWorkspace(id)
			state.pendingFocus = state.activePaneContentFocus()
			return
		}
	}
	previous := state.deck.ActiveWorkspace()
	id, pane, err := state.deck.Create(session.Title)
	if err != nil {
		state.showActionError(session.Title, err.Error())
		return
	}
	presentation := layoutcore.SessionID(state.nextSessionID)
	if err := state.deck.Bind(id, pane, presentation); err != nil {
		_, _ = state.deck.RemoveWorkspace(id, nil)
		state.deck.ActivateWorkspace(previous)
		state.showActionError(session.Title, err.Error())
		return
	}
	state.nextSessionID++
	if state.desktopControlTabs == nil {
		state.desktopControlTabs = make(map[layoutcore.WorkspaceID]desktopControlTab)
	}
	state.desktopControlTabs[id] = desktopControlTab{source: sessionID, presentation: presentation}
	// 在普通工作区界面中呈现真实连接，直接使用现有桌面焦点、工具栏及键鼠路由。
	state.rebuildTabOptions()
	state.activateWorkspace(id)
	// 恢复、认证和重连阶段使用原会话的连接页面，桌面准备好后再接管键鼠。
	if session.desk != nil && !session.desk.ended {
		session.desk.released = false
	}
	state.pendingFocus = state.activePaneContentFocus()
	state.options.Invalidate()
}

// displayedSessionID 返回窗格实际展示的会话，布局和关闭操作仍使用各自独立的 ID。
func (state *State) displayedSessionID(workspace layoutcore.WorkspaceID, bound layoutcore.SessionID) uint32 {
	// 只有控制标签的呈现 ID 需要解析，原工作区所有权保持在实际连接所在窗格。
	if tab, ok := state.desktopControlTabs[workspace]; ok && tab.presentation == bound {
		return tab.source
	}
	return uint32(bound)
}

// visibleDesktopPane 找到当前视图中属于此会话的窗格，供几何与输入路由使用。
func (state *State) visibleDesktopPane(session uint32) (layoutcore.WorkspaceID, layoutcore.PaneID, bool) {
	// 以当前打开的控制标签优先，普通桌面仍使用布局记录的所属窗格。
	workspace := state.deck.ActiveWorkspace()
	if tab, ok := state.desktopControlTabs[workspace]; ok && tab.source == session {
		return workspace, state.deck.ActivePane(workspace), true
	}
	return state.deck.PaneForSession(layoutcore.SessionID(session))
}

// releaseControlInput 在离开控制标签前释放远端仍按住的键和鼠标按钮。
func (state *State) releaseControlInput(workspace layoutcore.WorkspaceID) {
	tab, ok := state.desktopControlTabs[workspace]
	if !ok {
		return
	}
	session, ok := state.sessionByIDPointer(tab.source)
	if !ok || session.desk == nil {
		return
	}
	view := session.desk
	// 鼠标拖动中切回总览时，使用原标签的画面坐标发送释放事件。
	if view.buttons != 0 && !view.ended {
		x, y := view.remote(state.desktopGeometry(session).area, view.pointer.X, view.pointer.Y)
		_ = view.session.SendPointer(x, y, 0)
	}
	view.releaseInput()
}

// removeSourceControlTab 随真实会话离开窗口而摘除它的呈现标签，不执行任何断开操作。
func (state *State) removeSourceControlTab(source uint32) {
	// 所有者负责处理连接与日志，本方法只清理顶层视图的布局及附属面板。
	for workspace, tab := range state.desktopControlTabs {
		if tab.source == source {
			state.releaseControlInput(workspace)
			_, _ = state.deck.RemoveWorkspace(workspace, nil)
			delete(state.desktopControlTabs, workspace)
			state.closeNoteSidebar(workspace)
			state.clearWorkspaceBroadcast(workspace)
			return
		}
	}
}
