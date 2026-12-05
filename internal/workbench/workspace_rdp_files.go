package workbench

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"openterm/internal/desktop"
	"openterm/internal/sshconn"
)

// overviewDistributionState 保留本次广播弹窗选择的本地文件与用户指定的远端文件夹。
type overviewDistributionState struct {
	// sources 是通过本机文件选择器明确选择的一批源文件。
	sources []string
	// folder 保存可选的 Windows 盘符绝对目录；留空时使用各设备的当前文件夹。
	folder ui.Field
	// opening 是已请求打开运行窗口、等待用户确认的资源管理器命令。
	opening string
	// openedCommand 和 opened 绑定已投递打开文件夹命令的路径及具体连接实例。
	openedCommand string
	opened        map[uint32]*desktopView
	// cancel 在弹窗关闭时停止尚未投递的粘贴按键。
	cancel context.CancelFunc
}

// stop 中止正在等待远端文件列表回执的分发。
func (files *overviewDistributionState) stop() {
	if files.cancel != nil {
		files.cancel()
		files.cancel = nil
	}
}

// overviewExplorerFolder 将盘符绝对路径固定为资源管理器目录参数，拒绝额外参数和控制字符。
func overviewExplorerFolder(folder string) string {
	path := strings.ReplaceAll(strings.TrimSpace(folder), "/", "\\")
	if len(path) < 3 || path[1:3] != ":\\" || !(path[0] >= 'A' && path[0] <= 'Z' || path[0] >= 'a' && path[0] <= 'z') {
		return ""
	}
	if strings.ContainsAny(path[2:], "\"<>|:*?%") || strings.ContainsFunc(path, unicode.IsControl) {
		return ""
	}
	// 末尾的目录分量保证即使误填可执行文件，也只作为目录打开。
	return "explorer.exe \"" + strings.TrimRight(path, "\\") + "\\.\""
}

// rememberOverviewFileFolder 只授权向确实收到对应打开目录命令的同一批远端连接请求粘贴。
func (state *State) rememberOverviewFileFolder(command string, delivered map[uint32]*desktopView) {
	files := &state.desktopOverview.files
	if command == files.opening {
		files.openedCommand, files.opened, files.opening = command, delivered, ""
	}
}

// declareOverviewFiles 在目标桌面预览旁提供本地多选、可选统一目录及显式的粘贴操作。
func (state *State) declareOverviewFiles(c ui.C, count int, blocked bool) {
	o, m := &state.desktopOverview, state.messages
	files := &o.files
	// 先允许准备本机文件，再决定本轮分发目标。
	ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
		if ui.Button(c, m.OverviewFileChoose).Small().Outline().Disabled(o.busy || o.tool != "").Clicked() {
			c.After(state.chooseOverviewFiles)
		}
		ui.Text(c, overviewFileNames(files.sources)).Grow(1).MinWidth(0).Ellipsis()
	})
	ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
		ui.TextField(c, &files.folder, m.OverviewFileFolder, m.OverviewFileCurrent).Grow(1).MinWidth(0).Disabled(o.busy || o.tool != "")
		command := overviewExplorerFolder(files.folder.Text())
		switch {
		case o.tool != "" && o.tool == files.opening:
			if ui.Button(c, m.OverviewFileConfirmOpen).Small().Outline().Disabled(o.busy || len(o.prepared) == 0).Clicked() {
				c.After(func() { state.sendOverviewInput(overviewLaunch, command, gfx.Point{}) })
			}
			if ui.Button(c, m.Cancel).Small().Outline().Disabled(o.busy).Clicked() {
				c.After(func() { o.tool, o.prepared, files.opening = "", nil, "" })
			}
		default:
			windows := true
			for _, s := range state.overviewSessions() {
				if s.desk != nil && !s.desk.ended && s.desk.overviewTarget && autoIconSystem(s.host.System, s.host.Protocol) != sshconn.SystemWindows {
					windows = false
				}
			}
			if ui.Button(c, m.OverviewFileOpen).Small().Outline().Disabled(blocked || !windows || command == "").Clicked() {
				c.After(func() {
					files.opening, files.openedCommand, files.opened = command, "", nil
					state.sendOverviewInput(overviewRunDialog, command, gfx.Point{})
				})
			}
		}
	})
	folder := strings.TrimSpace(files.folder.Text())
	hint := m.OverviewFileHint
	if folder != "" && overviewExplorerFolder(folder) == "" {
		hint = m.OverviewFileFolderInvalid
	}
	ui.Paragraph(c, hint, 2).Color(state.pal.muted)
	if ui.Button(c, m.OverviewFileConfirmPaste).Small().Disabled(blocked || count == 0 || len(files.sources) == 0 || !state.overviewFileFolderReady()).Clicked() {
		c.After(state.distributeOverviewFiles)
	}
}

// overviewFileFolderReady 核对手工确认目录或统一目录对应的全部已选会话，重连后需重新打开。
func (state *State) overviewFileFolderReady() bool {
	files := &state.desktopOverview.files
	if strings.TrimSpace(files.folder.Text()) == "" {
		return true
	}
	command := overviewExplorerFolder(files.folder.Text())
	if command == "" || files.openedCommand != command {
		return false
	}
	for _, s := range state.overviewSessions() {
		if s.desk != nil && !s.desk.ended && s.desk.overviewTarget && files.opened[s.ID] != s.desk {
			return false
		}
	}
	return true
}

// chooseOverviewFiles 打开原生多选文件对话框，取消选择时保留这次分发原有的源文件。
func (state *State) chooseOverviewFiles() {
	o := &state.desktopOverview
	if !state.desktopBroadcastVisible() || o.busy || o.tool != "" {
		return
	}
	paths, err := state.options.OpenFiles(app.OpenFileOptions{Title: state.messages.Tools.TransferChooseFilesTitle, AllowMultiple: true})
	if err != nil && !errors.Is(err, app.ErrCanceled) {
		o.result = err.Error()
	} else if err == nil && len(paths) > 0 {
		o.files.sources = paths
		o.result = ""
	}
}

// overviewFileNames 汇总清单中的文件名供人工核对，避免在工作区历史中记录本机私有目录。
func overviewFileNames(paths []string) string {
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}
	return strings.Join(names, ", ")
}

// distributeOverviewFiles 锁定一次人工确认的文件、目标和连接，逐台等待文件列表回执并请求粘贴。
func (state *State) distributeOverviewFiles() {
	o, m := &state.desktopOverview, state.messages
	if !state.desktopBroadcastVisible() || o.busy || o.tool != "" || len(o.files.sources) == 0 || !state.overviewFileFolderReady() {
		return
	}
	var targets []*Session
	for _, s := range state.overviewSessions() {
		if s.desk != nil && !s.desk.ended && s.desk.overviewTarget {
			targets = append(targets, s)
		}
	}
	if len(targets) == 0 {
		return
	}
	// 用户在窗口线程确认清单，工作线程只持有此次固定的路径与协议连接。
	paths := append([]string(nil), o.files.sources...)
	destination := strings.TrimSpace(o.files.folder.Text())
	if destination == "" {
		destination = m.OverviewFileCurrent
	}
	detail := overviewFileNames(paths) + " → " + destination
	scope, generation := state.workspaceHistoryScope(o.workspace), o.generation
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	o.files.cancel, o.busy = cancel, true
	success, remaining := 0, len(targets)
	var warnings []string
	for _, s := range targets {
		view, host := s.desk, s.Title
		paster, supported := view.session.(desktop.FilePaster)
		// 每台设备独立反馈，关闭弹窗只中止未发出的粘贴，已投递的操作仍进入历史。
		done := func(offer desktop.FileOffer, failure string) {
			note := detail
			if failure != "" {
				note += " · " + failure
				warnings = append(warnings, host+" · "+failure)
			} else {
				success++
				if offer.Skipped > 0 {
					skipped := fmt.Sprintf(m.Tools.DesktopFilesSkippedFmt, offer.Skipped, offer.FirstSkipped)
					note += " · " + skipped
					warnings = append(warnings, host+" · "+skipped)
				}
			}
			state.recordWorkspaceOperation(scope, host, workspaceActionFiles, note, failure == "")
			remaining--
			if remaining == 0 {
				cancel()
				// 分发期间关闭弹窗仍保留互斥，最后一台反馈必须解锁后续操作。
				o.busy = false
			}
			if o.generation != generation {
				return
			}
			if remaining == 0 {
				o.files.cancel = nil
			}
			o.result = fmt.Sprintf(m.OverviewFileSent, success, len(targets))
			if len(warnings) > 0 {
				o.result += " · " + strings.Join(warnings, ", ")
			}
		}
		switch {
		case !view.clipboard:
			done(desktop.FileOffer{}, m.Tools.DesktopFilesClipboardOff)
		case !supported:
			done(desktop.FileOffer{}, m.Tools.DesktopFilesUnsupported)
		case view.files.busy():
			done(desktop.FileOffer{}, m.OverviewFileBusy)
		default:
			view.desktopUserInput()
			state.rememberClipboardBeforeFileOffer(view)
			go func() {
				offer, err := paster.PasteClipboardFiles(ctx, paths)
				state.aiPost(func(state *State) {
					if err != nil {
						done(offer, state.desktopFilesError(err, offer))
					} else {
						done(offer, "")
					}
				})
			}()
		}
	}
}
