package workbench

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"openterm/internal/cmdhistory"
	"openterm/internal/i18n"
)

// guideExample 是随程序发布的只读命令范例及其参数用途。
type guideExample struct {
	// line 是可复制或填入当前终端的一行示例。
	line string
	// help 按应用支持的语言解释本例使用的参数。
	help [3]string
}

// commandGuide 保存独立编写的运维示例，按命令排列，离线即可查阅。
var commandGuide = []guideExample{
	{"journalctl -u nginx --since today", [3]string{"-u selects a service. --since today limits its log to today.", "-u 指定服务，--since today 只看今天的日志。", "-u 指定服務，--since today 只看今天的日誌。"}},
	{"journalctl -b -p err", [3]string{"-b selects this boot. -p err shows errors and higher priorities.", "-b 指定本次启动，-p err 筛选错误及更高优先级。", "-b 指定本次啟動，-p err 篩選錯誤及更高優先級。"}},
	{"ss -lntp", [3]string{"List listening TCP sockets, numeric ports and their processes.", "查看正在监听的 TCP 端口，以数字显示端口并列出所属进程。", "查看正在監聽的 TCP 連接埠，以數字顯示埠號並列出所屬程序。"}},
	{"ss -s", [3]string{"-s summarizes socket usage by protocol.", "-s 按协议汇总套接字数量。", "-s 依協定彙總通訊端數量。"}},
	{"df -h .", [3]string{"Show available space on the filesystem containing this directory.", "查看当前目录所在文件系统的剩余空间，-h 使用易读单位。", "查看目前目錄所在檔案系統的剩餘空間，-h 使用易讀單位。"}},
	{"df -i .", [3]string{"Check inode use when new files cannot be created despite free space.", "磁盘有空间却无法新建文件时，用 -i 检查 inode 使用量。", "磁碟有空間卻無法新增檔案時，用 -i 檢查 inode 使用量。"}},
	{"du -sh .", [3]string{"-s totals this directory. -h uses readable units.", "-s 汇总当前目录占用量，-h 使用易读单位。", "-s 彙總目前目錄用量，-h 使用易讀單位。"}},
	{"tail -n 100 app.log", [3]string{"Read the last 100 lines. Replace app.log with the log path.", "读取日志的最后 100 行，将 app.log 换成实际日志路径。", "讀取日誌的最後 100 行，將 app.log 換成實際日誌路徑。"}},
	{"systemctl status nginx --no-pager", [3]string{"Read service state and recent messages directly in the terminal.", "查看服务状态和近期日志，--no-pager 将结果直接显示在终端。", "查看服務狀態和近期日誌，--no-pager 將結果直接顯示在終端。"}},
	{"ip -brief address", [3]string{"Summarize interface states and IP addresses on Linux.", "在 Linux 上按网卡简要列出接口状态和 IP 地址。", "在 Linux 上依網路卡簡列介面狀態與 IP 位址。"}},
}

// guideCommand 返回示例的程序名，供光标菜单精确定位条目。
func (example guideExample) guideCommand() string {
	// 内置示例均为单行命令，首个空格之前是程序名。
	name, _, _ := strings.Cut(example.line, " ")
	return name
}

// guideText 返回当前语言的说明，未知语言沿用英语。
func (example guideExample) guideText(language i18n.Language) string {
	if int(language) >= len(example.help) {
		return example.help[0]
	}
	return example.help[language]
}

// openCommandGuide 从命令面板打开手册，优先展示当前正在输入的已收录命令。
func (state *State) openCommandGuide() {
	session, _ := state.sessionByIDPointer(state.activeSessionID)
	if state.terminalPage() && session != nil && session.term != nil && session.term.screen != nil {
		line, _ := session.term.recorder.LineAllowingSuggestion(cmdhistory.TermScreen{Term: session.term.screen})
		if words := strings.Fields(line); len(words) > 0 {
			for _, entry := range commandGuide {
				if entry.guideCommand() == words[0] {
					state.showGuideExamples(session, words[0])
					return
				}
			}
		}
	}
	state.showGuideExamples(session, "")
}

// showGuideExamples 列出用法与参数说明，并把所选示例交给原终端或剪贴板。
func (state *State) showGuideExamples(session *Session, name string) {
	title := state.messages.CommandGuide
	if name != "" {
		title += " · " + name
	}
	var sessionID uint32
	var owner *terminal
	if session != nil && state.terminalPage() {
		sessionID, owner = session.ID, session.term
	}
	// 选择器只保留会话身份，避免用户切换或重连后写入别的终端。
	state.openChoices(title, func(p *commandPalette) {
		for i, example := range commandGuide {
			if name == "" || example.guideCommand() == name {
				p.addDetailed(example.line, example.guideText(state.language), hitPaletteChoices.At(i))
			}
		}
	}, func(id gfx.ID) {
		example := commandGuide[item(id)]
		state.previewGuideExample(sessionID, owner, example)
	})
}

// guideLine 获取可安全追加示例的输入前缀；无法确认输入位置时使用复制入口。
func (state *State) guideLine(id uint32, owner *terminal) (string, bool) {
	session, ok := state.sessionByIDPointer(id)
	if !ok || owner == nil || owner.screen == nil || session.term != owner || !state.terminalOwnedByShell(session) {
		return "", false
	}
	// 有 shell 集成时也能识别空命令行；没有集成时读取记录器已确认的输入。
	if line, ok := owner.recorder.LineAllowingSuggestion(cmdhistory.TermScreen{Term: owner.screen}); ok && !cmdhistory.Secret(line) {
		return line, true
	}
	if state.inputGuardAvailable(session) && owner.inputGuard.known && owner.inputGuard.prefix == "" && owner.promptReady && !owner.promptDirty {
		return "", true
	}
	return "", false
}

// previewGuideExample 展示完整参数说明，仅在用户确认后复制或填入单行命令。
func (state *State) previewGuideExample(id uint32, owner *terminal, example guideExample) {
	m := state.messages
	prefix, ready := state.guideLine(id, owner)
	insert := ready && strings.HasPrefix(example.line, prefix)
	var epoch, version uint64
	if insert {
		epoch, version = owner.inputGuard.epoch, owner.promptVersion
	}
	label := m.GuideCopy
	if insert {
		label = m.GuideInsert
	}
	state.openForm(formDialog{title: example.line, description: example.guideText(state.language), submit: label,
		run: func(state *State, f *formDialog) string {
			if !insert {
				if err := state.options.SetClipboardText(example.line); err != nil {
					return err.Error()
				}
				return ""
			}
			// 重新核对会话及当前命令行，只补齐剩余字符，不附加回车。
			state.closeModal()
			state.inputOwnerAfterDrain(id, owner)
			if current, ok := state.guideLine(id, owner); !ok || current != prefix || epoch != owner.inputGuard.epoch || version != owner.promptVersion {
				state.showActionWarning(m.CommandGuide, m.TerminalInput.Stale)
			} else if suffix := strings.TrimPrefix(example.line, prefix); suffix != "" && !owner.send([]byte(suffix)) {
				state.showActionWarning(m.CommandGuide, m.History.StatusNotConnected)
			}
			state.returnKeyboardToTerminal()
			return ""
		}})
}
