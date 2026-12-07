package workbench

import (
	"errors"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"openterm/internal/sessionlog"
	"openterm/internal/sftpclient"
	"openterm/internal/sshconn"
)

// A host-menu connection has no terminal, pane or persisted session. SSH's
// existing authentication dialogs and vault still own host trust and secrets.
func (state *State) openHostSFTPWindow(host Host) {
	if !host.isSSH() || host.bootTerminal() || host.ID == localHostID || !state.sftpManagersAvailable() {
		return
	}
	for _, w := range state.sftpWindows {
		// A host with no ID is a one-off link target. Every such target shares
		// ID 0, so reusing by ID would show a window opened for another host.
		if host.ID != 0 && !w.closed && w.session.HostID == host.ID {
			w.reveal()
			if w.disconnected {
				w.resumeFileConnection()
			}
			return
		}
	}
	w := state.newHostFileManager(host)
	if state.sftpOpenMode == sftpOpenTab {
		w.openTab()
	} else {
		w.show()
	}
	w.connect()
}

// newHostFileManager 为独立文件页分配 SSH 会话，沿用现有认证与任务生命周期。
func (state *State) newHostFileManager(host Host) *sftpWindow {
	// 每个文件会话有独立编号，使验证提示和传输队列能找到原连接。
	source := Session{ID: state.nextSessionID, HostID: host.ID, Title: host.Label, Address: state.sessionAddress(host), host: host, phase: sshconn.PhaseConnecting}
	state.nextSessionID++
	w := state.newSFTPWindow(&source)
	w.ownsConnection = true
	return w
}

// Keep connection progress and errors in the transfer window. A retry replaces
// only its initial handshake or reconnects a dropped standalone window.
func (w *sftpWindow) connect() {
	if w.closed || w.view.worker != nil {
		return
	}
	w.dialOwned(false)
}

// disconnectBusy 表示仍有传输、远程编辑或目录写操作占用此端点。
func (w *sftpWindow) disconnectBusy() bool {
	// 与关闭窗口的任务判定共用同一来源，并覆盖仍打开的远程文档。
	if w.hasWork() || w.view.localBusy || w.view.busy && w.view.worker != nil && w.view.operation != sftpclient.OperationList || w.localListBlocked() {
		return true
	}
	for _, doc := range w.owner.fileWindows.documents {
		if !doc.closed && !doc.local && doc.origin == w {
			return true
		}
	}
	return false
}

// declareDisconnectButton 在所有文件视图中使用同一入口，仅允许断开所选的服务器端。
func (w *sftpWindow) declareDisconnectButton(c ui.C, id gfx.ID, side int) {
	m := w.owner.messages
	blocked := w.disconnectBusy()
	hint := m.MenuDisconnect
	if blocked {
		hint = m.PairDisconnectBusy
	}
	if w.owner.declareIconButton(c, id, iconPlug, hint, blocked, iconButtonQuiet).Size(28, 28).Clicked() {
		c.After(func() { w.disconnectFiles(side) })
	}
}

// disconnectFiles 关闭文件子系统和独占连接，终端借出的 SSH 连接仅解除绑定。
func (w *sftpWindow) disconnectFiles(side int) {
	if w.closed || w.disconnected || w.disconnectBusy() {
		return
	}
	state := w.owner
	// 将按钮绑定到实际设备，避免换栏后迟到的点击断开其他连接。
	if side >= 0 && (state.remotePair[side].view != w.view || state.remotePair[side].kind != pairServer) {
		return
	}
	w.disconnected = true
	// 独立的搜索通道也归该端点所有，先取消它再释放登录连接。
	stopSFTPSearch(&w.view.sftpFolder)
	state.endFileJournal(w.view)
	state.cancelReconnect(&w.session)
	if w.ownsConnection && state.modalSession == w.session.ID {
		state.closeModal()
	}
	w.cancelDrag()
	w.clearDirectoryTreeRequests()
	w.browse.enabled, w.browse.pending = false, nil
	if w.view.worker != nil {
		w.view.worker.Close()
		state.refreshSFTPTransfers(w.view)
		state.archiveTransfers(w.view)
		w.view.worker = nil
	}
	w.view.resetSharedFiles()
	w.view.openFiles, w.view.busy = nil, false
	w.activeLocal, w.view.local = true, true
	w.view.remoteSeq++
	w.view.forgetListings()
	w.view.sftpFolder.selection.Clear()
	w.view.sftpFolder.rows, w.view.sftpFolder.allRows = nil, nil
	w.view.sftpFolder.selected = -1
	w.ui.list[sideIndex(false)] = gfx.Rect{}
	state.clearSFTPRemoteClipboardFrom(w.view)
	if w.ownsConnection && w.session.conn != nil {
		w.session.conn.Cancel()
	}
	w.session.conn, w.sourceConn, w.boundConn = nil, nil, nil
	w.session.phase, w.phase = sshconn.PhaseClosed, sshconn.PhaseClosed
	state.recordSFTPOperation(w.view, pairServer, state.messages.SFTPWindow.Disconnected, false)
	for index, site := range state.remotePair {
		if site.kind == pairServer && site.view == w.view {
			state.remotePair[index] = pairEndpoint{}
			state.pairPickers[index] = nil
		}
	}
	state.invalidatePairPickers()
	state.bindPairFileManager()
	w.invalidate()
}

// resumeFileConnection 仅在用户请求重连时重新获取文件子系统。
func (w *sftpWindow) resumeFileConnection() {
	if w.closed || !w.disconnected {
		return
	}
	// 借用会话必须仍在线；独立连接沿用原有认证流程。
	if !w.ownsConnection {
		source, ok := w.owner.sessionByIDPointer(w.session.ID)
		if !ok || source.conn == nil || source.conn.Status().Phase != sshconn.PhaseConnected {
			w.owner.showActionWarning(w.session.Title, w.owner.messages.SFTPWindow.Disconnected)
			return
		}
	}
	w.disconnected, w.devicePicker = false, nil
	if w.ownsConnection {
		w.dialOwned(false)
	} else {
		w.syncBorrowedConnection()
	}
	w.invalidate()
}

func (w *sftpWindow) canReconnectOwned() bool {
	return w.ownsConnection && !w.closed && !w.disconnected && !w.connected() &&
		(w.session.phase == sshconn.PhaseClosed || w.session.phase == sshconn.PhaseFailed)
}

func (w *sftpWindow) connecting() bool {
	return w.session.phase == sshconn.PhaseConnecting || isPromptPhase(w.session.phase)
}

func (w *sftpWindow) dialOwned(automatic bool) {
	if w.closed || !w.ownsConnection {
		return
	}
	state, s := w.owner, &w.session
	if !automatic {
		state.beginFileJournal(w.view, s)
		state.cancelReconnect(s)
	}
	if s.conn != nil {
		s.conn.Cancel()
		s.conn = nil
	}
	if state.modalSession == s.ID {
		state.closeModal()
	}
	state.recordSFTPOperation(w.view, pairServer, state.messages.HostStateConnecting, false)
	s.phase, s.version, s.answered, s.prompt, s.otpSent, s.passwordSaveChoice = sshconn.PhaseConnecting, 0, 0, 0, nil, false
	s.attempt, s.round, s.questions, s.role = 0, 0, nil, sshconn.EndpointTarget
	s.err, s.hostKey, s.identity = nil, sshconn.HostKeyInfo{}, ""
	s.pendingSecretName, s.pendingSecretValue = "", ""
	s.endpoint = sshconn.Endpoint{Host: s.host.Address, Port: s.host.Port, User: state.login(s.host)}
	s.freezeDialedSSHPolicy(s.host)
	config, valid := state.sshConfigFor(s, s.host)
	if !valid {
		s.phase, s.err = sshconn.PhaseFailed, errors.New(state.status)
		state.finishSessionLog(w.view.journal, sessionlog.StatusFailed, sessionlog.ReasonConnectFailed)
		state.recordSFTPOperation(w.view, pairServer, state.status, true)
		w.invalidate()
		return
	}
	if state.shareConnections == shareConnectionsOn {
		s.conn, _ = state.shareFrom(s, s.host)
	}
	if s.conn == nil {
		s.conn = state.options.Dial(config)
	}
	state.pumpSFTPConnections()
	w.invalidate()
}

func (state *State) raiseSFTPAuthentication(session *Session) {
	if state.options.Raise == nil {
		return
	}
	if w := state.sftpWindows[session.ID]; w != nil && w.ownsConnection && !w.closed {
		state.options.Raise()
		return
	}
	if state.dedicatedFileSession(session.ID) != nil {
		state.options.Raise()
	}
}

func (state *State) pumpSFTPConnections() {
	for _, w := range state.sftpWindows {
		if w.closed || !w.ownsConnection || w.session.conn == nil {
			continue
		}
		status := w.session.conn.Status()
		s := &w.session
		if s.version == status.Version && s.phase == status.Phase {
			continue
		}
		previousPhase := s.phase
		s.version, s.phase, s.attempt, s.round, s.prompt = status.Version, status.Phase, status.Attempt, status.Round, status.Prompt
		s.hostKey, s.questions, s.identity = status.HostKey, status.Questions, status.IdentityPath
		s.role, s.err = status.EndpointRole, status.Err
		if status.Endpoint.Host != "" {
			s.endpoint = status.Endpoint
		}
		if shouldAdoptSystem(s.host.System, status.System, status.SystemProvisional) {
			s.host.System = status.System
		}
		if state.modalSession == s.ID && !isPromptPhase(s.phase) {
			state.closeModal()
		}
		state.updateReconnect(s, status)
		switch status.Phase {
		case sshconn.PhaseHostKeyPrompt:
			state.submitSessionLogEvent(w.view.journal, sessionlog.EventHostKeyPrompt, 0)
		case sshconn.PhaseAuthenticating, sshconn.PhasePasswordPrompt, sshconn.PhaseKeyPassphrasePrompt:
			state.submitSessionLogEvent(w.view.journal, sessionlog.EventAuthenticating, 0)
		case sshconn.PhaseClosed, sshconn.PhaseFailed:
			state.journalConnectionOutcome(w.view.journal, status)
		}
		if s.phase != previousPhase {
			switch s.phase {
			case sshconn.PhaseConnected:
				state.recordSFTPOperation(w.view, pairServer, state.messages.HostStateConnected, false)
			case sshconn.PhaseFailed, sshconn.PhaseClosed:
				detail, _ := state.sessionStatus(s)
				if reason := state.failureLine(s); reason != "" {
					detail += " · " + reason
				}
				state.recordSFTPOperation(w.view, pairServer, detail, s.phase == sshconn.PhaseFailed)
			}
		}
		if s.phase == sshconn.PhaseConnected {
			w.reveal()
			state.rememberSecret(s)
			if w.view.worker == nil && w.view.lfolder.path == "" {
				w.startBrowser()
			} else if w.boundConn != s.conn || w.view.worker == nil {
				w.reconnectBrowser(s)
			}
		} else if s.phase == sshconn.PhaseFailed {
			w.reveal()
		}
		w.view.invalidateDetached()
	}
}

// Keep a standalone connection alive for remote documents opened from it, even
// after its file browser closes. Local documents do not hold the connection.
func (w *sftpWindow) releaseConnection() {
	if !w.closed {
		return
	}
	// A server-to-server copy that started here still reads through this
	// connection. Its last transfer releases the connection when it settles.
	if len(w.view.outgoingCopies) > 0 {
		return
	}
	if w.ownsConnection {
		for _, d := range w.owner.fileWindows.documents {
			if d.origin == w && !d.local && !d.closed {
				return
			}
		}
		w.ownsConnection = false
		if w.session.conn != nil && w.session.conn.Status().Phase != sshconn.PhaseClosed {
			w.session.conn.Cancel()
		}
	}
	if w.owner.sftpWindows[w.session.ID] == w {
		delete(w.owner.sftpWindows, w.session.ID)
	}
	if session, ok := w.owner.sessionByIDPointer(w.session.ID); ok {
		w.owner.releaseKeptConnection(session)
	}
}

func (state *State) releaseClosedSFTPConnections() {
	for _, w := range state.sftpWindows {
		if w.closed {
			w.releaseConnection()
		}
	}
}

// Include standalone SSH authentication without adding invisible terminal tabs.
func (state *State) connectionSessions() func(func(*Session) bool) {
	return func(yield func(*Session) bool) {
		for _, source := range state.dashboard.sources {
			if !yield(&source.session) {
				return
			}
		}
		for i := range state.sessions {
			if !yield(&state.sessions[i]) {
				return
			}
			// A file panel's own connection asks through the same prompts as
			// every other connection.
			if files := state.sessions[i].files; files != nil && files.dedicated != nil && !files.dedicated.ready {
				if !yield(&files.dedicated.session) {
					return
				}
			}
		}
		for _, tunnel := range state.forwardTunnels {
			if !yield(&tunnel.session) {
				return
			}
		}
		for _, w := range state.sftpWindows {
			if w.ownsConnection && !w.closed {
				if !yield(&w.session) {
					return
				}
			}
		}
	}
}
