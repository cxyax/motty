package workbench

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/vivaui/viva/ui"
	"openterm/internal/cmdhistory"
	"openterm/internal/i18n"
	"openterm/internal/sessionlog"
	layoutcore "openterm/internal/workspace"
)

// workspaceAction 与本机日志共用动作定义，供 SSH 和 RDP 两种工作区调用。
type workspaceAction = sessionlog.WorkspaceAction

const (
	workspaceActionCommand    = sessionlog.WorkspaceCommand
	workspaceActionText       = sessionlog.WorkspaceText
	workspaceActionShortcut   = sessionlog.WorkspaceShortcut
	workspaceActionTool       = sessionlog.WorkspaceTool
	workspaceActionClick      = sessionlog.WorkspaceClick
	workspaceActionFiles      = sessionlog.WorkspaceFiles
	workspaceActionCloseShell = sessionlog.WorkspaceCloseShell
)

var (
	hitWorkspaceHistoryClose   = tree.ID(workspaceHits, "history-close")
	hitWorkspaceHistoryDismiss = tree.ID(workspaceHits, "history-dismiss")
	hitWorkspaceHistoryLibrary = tree.ID(workspaceHits, "library-history")
	hitWorkspaceHistoryDetail  = tree.Sub(workspaceHits, tree.Name("history-detail"))
)

// workspaceOperationScope 在操作启动时冻结工作区身份和时间，重命名或关闭不改变投递归属。
type workspaceOperationScope struct {
	// key 区分模板与名字可能相同的临时工作区。
	key string
	// title 保留操作发生时的工作区显示名。
	title string
	// at 表示本次操作的发起时间。
	at time.Time
}

// workspaceHistoryView 为窗口维护日志范围、异步查询代次和已准备的记录。
type workspaceHistoryView struct {
	// keys 保存当前窗口内工作区与持久化范围的对应关系。
	keys map[layoutcore.WorkspaceID]string
	// current 是弹窗打开时的工作区。
	current workspaceOperationScope
	// all 决定是否包含已关闭或其他工作区。
	all bool
	// generation 使慢查询不能覆盖后来一次筛选的结果。
	generation uint64
	// rows 保存已从本机日志库读回的投递记录。
	rows []sessionlog.WorkspaceOperation
	// status 为加载或存储不可用时的提示。
	status string
	// expanded 是正在查阅完整多行命令的行号加一，零表示全部折叠。
	expanded int
}

// setWorkspaceHistoryKey 将已有日志身份附加到恢复、跨窗口移动或刚建立的工作区。
func (state *State) setWorkspaceHistoryKey(id layoutcore.WorkspaceID, key string) {
	if key == "" {
		delete(state.workspaceAudit.keys, id)
		return
	}
	// 按需分配，普通独立终端无需建立日志映射。
	if state.workspaceAudit.keys == nil {
		state.workspaceAudit.keys = make(map[layoutcore.WorkspaceID]string)
	}
	state.workspaceAudit.keys[id] = key
}

// bindWorkspaceHistory 使用模板身份或随机实例身份，区分同名工作区及进程重启后的序号复用。
func (state *State) bindWorkspaceHistory(id layoutcore.WorkspaceID, template string) {
	if template != "" {
		state.setWorkspaceHistoryKey(id, "template/"+template)
		return
	}
	// 使用与会话日志相同的随机 ID，老版本没有日志身份的标签也能按需接入。
	if key, err := sessionlog.NewID(); err == nil {
		state.setWorkspaceHistoryKey(id, "temporary/"+key)
	}
}

// workspaceHistoryScope 在投递前捕获工作区，即使异步结果迟到也使用同一归属。
func (state *State) workspaceHistoryScope(id layoutcore.WorkspaceID) workspaceOperationScope {
	if !state.workspaceManaged(id) {
		return workspaceOperationScope{}
	}
	// 老版本保存的布局首次记录时建立独立身份。
	if state.workspaceAudit.keys[id] == "" {
		state.bindWorkspaceHistory(id, "")
	}
	return workspaceOperationScope{key: state.workspaceAudit.keys[id], title: state.workspaceTitle(id), at: state.wallNow()}
}

// recordWorkspaceOperation 过滤隐私信息后，将一台接收主机的投递结果交给本机有序写入队列。
func (state *State) recordWorkspaceOperation(scope workspaceOperationScope, host string, action workspaceAction, detail string, delivered bool) {
	if scope.key == "" || !state.sessionLogsRecording() {
		return
	}
	// 文本输入可能用于凭据框，保留字符数。显式执行的命令逐行检查，再保存允许展示的正文。
	switch {
	case action == workspaceActionText:
		detail = strconv.Itoa(utf8.RuneCountInString(detail))
	case action == workspaceActionCommand:
		detail = strings.ReplaceAll(strings.ReplaceAll(detail, "\r\n", "\n"), "\r", "\n")
		if state.historyClearing() || !validOverviewText(detail) || cmdhistory.Secret(detail) {
			detail = ""
		}
		for line := range strings.SplitSeq(detail, "\n") {
			if cmdhistory.Secret(line) || cmdhistory.PasswordPrompt(line) {
				detail = ""
				break
			}
		}
	case cmdhistory.Secret(detail) || strings.IndexFunc(detail, unicode.IsControl) >= 0:
		detail = ""
	}
	op := sessionlog.WorkspaceOperation{Scope: scope.key, Workspace: scope.title, Host: host, At: scope.at, Action: action, Detail: detail, Delivered: delivered}
	state.submitSessionLog(sessionlog.Operation{Kind: sessionlog.OpWorkspace, Workspace: op})
}

// sendWorkspaceKeys 按原流程投递键盘输入，仅为已参与广播的 SSH 工作区记录可验证的命令结果。
func (state *State) sendWorkspaceKeys(session *Session, input, logical []byte, typing, unknown bool) bool {
	t := session.term
	if t.transferHoldsInput {
		return false
	}
	// 非广播、主机禁止历史或本机日志关闭时，发送流程不额外读取命令行。
	if !state.broadcastOn() || !state.sessionLogsRecording() || session.host.NoHistory || !session.host.isSSH() || !state.broadcasting(session.ID) {
		return t.sendLogicalInput(input, logical, true, typing, unknown)
	}
	id, _, ok := state.deck.PaneForSession(layoutcore.SessionID(session.ID))
	if !ok || !state.workspaceManaged(id) {
		return t.sendLogicalInput(input, logical, true, typing, unknown)
	}
	// 命令行在终端交付回执之前已按该接收主机的提示和回显分别完成校验。
	return t.sendLogicalInputWithReceipt(input, logical, true, typing, unknown, func(command string, accepted bool) {
		// SSH 输入由终端观察到，用户启用命令历史后才允许保存其正文。
		if !state.history.on {
			command = ""
		}
		state.recordWorkspaceOperation(state.workspaceHistoryScope(id), session.host.Label, workspaceActionCommand, command, accepted)
	})
}

// openWorkspaceHistory 打开操作历史，从当前工作区或工作区主页进入时自动选择对应范围。
func (state *State) openWorkspaceHistory() {
	view := &state.workspaceAudit
	view.current = workspaceOperationScope{}
	if state.activeSection == sectionTerminal {
		view.current = state.workspaceHistoryScope(state.deck.ActiveWorkspace())
	}
	// 工作区主页可直接查询已关闭会话的投递记录。
	view.all = view.current.key == ""
	state.modal = modalWorkspaceHistory
	state.loadWorkspaceHistory()
}

// loadWorkspaceHistory 等待本窗口已提交的写入后异步读取，保持界面可交互。
func (state *State) loadWorkspaceHistory() {
	view, journal := &state.workspaceAudit, &state.sessionLogs
	view.generation++
	view.expanded = 0
	view.rows = nil
	if journal.store == nil || journal.queue == nil {
		view.status = state.messages.SessionLogs.Unavailable
		return
	}
	scope := view.current.key
	if view.all {
		scope = ""
	}
	view.status = state.messages.SessionLogs.Loading
	store, fence, generation := journal.store, journal.queue.Fence(), view.generation
	go func() {
		// Fence 在队列从未提交操作时可以为空。
		if fence != nil {
			<-fence
		}
		rows, err := store.WorkspaceOperations(scope)
		state.aiPost(func(state *State) {
			if state.modal != modalWorkspaceHistory || generation != state.workspaceAudit.generation {
				return
			}
			state.workspaceAudit.status = ""
			if err != nil {
				state.workspaceAudit.status = state.messages.SessionLogs.Unavailable
				return
			}
			state.workspaceAudit.rows = rows
		})
	}()
}

// declareWorkspaceHistory 显示逐主机的操作时间、工作区、详情与投递结果。
func (state *State) declareWorkspaceHistory(c ui.C) {
	if state.modal != modalWorkspaceHistory {
		return
	}
	view := &state.workspaceAudit
	labels := i18n.WorkspaceHistoryLabels(state.language)
	dialog := ui.Dialog(c, ui.DialogSpec{Title: state.messages.OverviewHistory,
		Width: min(float32(850), max(float32(1), c.Bounds().Width-28)), Scope: dialogScope, Layer: dialogLayer,
		CloseID: hitWorkspaceHistoryClose, DismissID: hitWorkspaceHistoryDismiss, InitialFocusID: hitWorkspaceHistoryClose})
	dialog.Body(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			if view.current.key != "" {
				// 仅有当前工作区时展示范围选择器，主页默认展示全部。
				before := view.all
				ui.Tabs(c, &view.all, []bool{false, true}, func(all bool) string {
					if all {
						return labels.All
					}
					return labels.Current
				}).Line().FillWidth()
				if before != view.all {
					c.After(state.loadWorkspaceHistory)
				}
			}
			ui.Scroll(c).FillWidth().Height(min(float32(420), max(float32(60), c.Bounds().Height-160))).Scrollbars().Children(func() {
				ui.Column(c).FillWidth().Gap(7).Children(func() {
					if len(view.rows) == 0 {
						label := view.status
						if label == "" {
							label = labels.Empty
						}
						ui.Text(c, label).Color(state.pal.muted)
					}
					for index, row := range view.rows {
						// 窄窗以两行显示主机与正文，换行后仍可读取完整操作详情。
						ui.Column(c.KeyInt(index)).FillWidth().Gap(3).Children(func() {
							ui.Row(c).FillWidth().Gap(8).Children(func() {
								ui.Text(c, row.At.Local().Format("2006-01-02 15:04:05")).Color(state.pal.muted)
								ui.Text(c, row.Workspace+" · "+row.Host).Grow(1).MinWidth(0).Ellipsis()
								if row.Delivered {
									ui.Text(c, labels.Sent).Color(state.pal.success)
								} else {
									ui.Text(c, labels.Failed).Color(state.pal.danger)
								}
							})
							detail := row.Detail
							if row.Action == workspaceActionText {
								detail = fmt.Sprintf(labels.TextLength, detail)
							} else if row.Action == workspaceActionCommand && detail == "" {
								detail = labels.Hidden
							}
							if row.Action > 0 && int(row.Action) < len(labels.Actions) {
								lines := 0
								if strings.Contains(detail, "\n") || utf8.RuneCountInString(detail) > 96 {
									label := state.messages.SessionLogs.CloseDetail
									if view.expanded != index+1 {
										lines = 2
										label = labels.Expand
									}
									ui.Button(c, label).XSmall().Outline().Hit(hitWorkspaceHistoryDetail.At(index), label)
								}
								ui.Paragraph(c, strings.TrimSpace(labels.Actions[row.Action]+"  "+detail), lines).FillWidth()
							}
						})
					}
				})
			})
		})
	})
}
