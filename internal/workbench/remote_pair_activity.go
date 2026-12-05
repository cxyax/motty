package workbench

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"openterm/internal/sftpclient"
)

// sftpActivityRows 为截断的日志行提供完整操作详情。
var sftpActivityRows = tree.Sub(pairPaneHits, tree.Name("activity-rows"))

// sftpActivityEntry 保留一次已发生的文件操作，切换设备后仍可辨认来源。
type sftpActivityEntry struct {
	// clock 是该事件在当前窗口出现的本地时间。
	clock string
	// device 是事件发生时关联的设备名称。
	device string
	// detail 描述操作对象和实际结果。
	detail string
	// failed 区分需要关注的失败和普通状态更新。
	failed bool
}

// sftpActivityDevice 从实际文件会话取得日志来源，涵盖终端面板、传输页和独立窗口。
func (state *State) sftpActivityDevice(view *sftpView, kind pairEndpointKind) string {
	if view == nil {
		return ""
	}
	// 本机任务可在发起它的面板关闭后结束，仍应保留结果。
	if kind == pairLocal {
		return state.messages.SFTPWindow.Local
	}
	if session, ok := state.sftpSession(view); ok {
		return session.Title
	}
	return view.transferServer
}

// recordSFTPOperation 将当前端点的目录、文件或连接结果写入日志。
func (state *State) recordSFTPOperation(view *sftpView, kind pairEndpointKind, detail string, failed bool) {
	// 在发起操作时识别设备，切换页面不会改变已记录的来源。
	state.appendSFTPActivity(state.sftpActivityDevice(view, kind), detail, failed)
}

// appendSFTPActivity 保留本窗口最近的八十条记录，并按时间从旧到新存储。
func (state *State) appendSFTPActivity(device, detail string, failed bool) {
	if device == "" || detail == "" {
		return
	}
	const limit = 80
	if len(state.sftpActivity) == limit {
		// 原地淘汰最旧事件，连续传输不会持续增长内存。
		copy(state.sftpActivity, state.sftpActivity[1:])
		state.sftpActivity = state.sftpActivity[:limit-1]
	}
	state.sftpActivity = append(state.sftpActivity, sftpActivityEntry{
		clock: state.wallNow().Format("15:04:05"), device: device, detail: detail, failed: failed,
	})
	state.invalidateSFTPActivity()
}

// recordSFTPDirectory 记录已展示的新目录或本机读取目录时遇到的问题。
func (state *State) recordSFTPDirectory(view *sftpView, kind pairEndpointKind, path, issue string) {
	device := state.sftpActivityDevice(view, kind)
	if device == "" {
		return
	}
	// 成功时记录已打开的路径，读取失败时保留路径与系统反馈。
	if issue != "" {
		state.appendSFTPActivity(device, path+" · "+issue, true)
		return
	}
	state.appendSFTPActivity(device, fmt.Sprintf(state.messages.PairDirectoryFmt, path), false)
}

// recordSFTPRemoteResult 将服务器已经回应的文件变更写入日志，队列状态由传输中心记录。
func (state *State) recordSFTPRemoteResult(view *sftpView, result sftpclient.Result) {
	device := state.sftpActivityDevice(view, pairServer)
	if device == "" || result.TransferID != 0 {
		return
	}
	if result.Err != nil {
		// 提前返回，失败操作不能显示为已完成。
		state.appendSFTPActivity(device, result.Path+" · "+state.formatSFTPError(result.Err), true)
		return
	}
	m := state.messages
	var detail string
	switch result.Operation {
	case sftpclient.OperationCreateFile:
		detail = fmt.Sprintf(m.SFTPFileCreatedFmt, result.Path)
	case sftpclient.OperationCreateDirectory:
		detail = fmt.Sprintf(m.SFTPDirectoryCreatedFmt, result.Path)
	case sftpclient.OperationRename:
		label := m.SFTPRenamedFmt
		if view.moveAfterRename {
			label = m.SFTPMovedFmt
		}
		detail = fmt.Sprintf(label, result.Path, result.Destination)
	case sftpclient.OperationMoveSelection:
		detail = fmt.Sprintf(m.SFTPMovedCountFmt, result.Files, result.Destination)
	case sftpclient.OperationRemoveFile, sftpclient.OperationRemoveDirectory:
		detail = fmt.Sprintf(m.SFTPDeletedFmt, result.Path)
	case sftpclient.OperationChmod:
		detail = fmt.Sprintf(m.SFTPPermissionsChangedFmt, result.Path, result.Mode.Perm())
	case sftpclient.OperationChmodSelection:
		detail = fmt.Sprintf(m.SFTPPermissionsChangedCountFmt, result.Files, result.Mode.Perm())
	case sftpclient.OperationChown:
		detail = fmt.Sprintf(m.SFTPOwnershipChangedFmt, result.Owner, result.Group, result.Path)
	case sftpclient.OperationSymlink:
		detail = fmt.Sprintf(m.Tools.LinkCreatedFmt, result.Path, result.Destination)
	case sftpclient.OperationSaveText:
		detail = result.Path + " · " + m.SFTPEditSaved
	}
	state.appendSFTPActivity(device, detail, false)
}

// sftpActivityHeight 为当前宿主预留日志表头及记录所需的高度。
func (state *State) sftpActivityHeight(available float32) float32 {
	// 矮窗口优先将空间留给文件列表。
	if state.sftpActivityCollapsed {
		return 29
	}
	return 29 + min(float32(128), max(0, available*.22))
}

// declareSFTPActivity 为所有文件浏览入口绘制同一份可收起的操作日志。
func (state *State) declareSFTPActivity(c ui.C, available float32) {
	label, pal := state.messages.PairActivity, state.pal
	ui.Row(c).Height(1).FillWidth().Shrink(0).Background(pal.line)
	header := ui.ButtonBase(c, label).Height(28).FillWidth().Shrink(0).PadX(8).Gap(6).Items(ui.Center).
		Hover(ui.Look{}.Background(pal.surfaceHot)).Focus(ui.Look{}.Ring(1.5, pal.focus)).
		HitWith(tree.ID(pairPaneHits, "activity"), label, gfx.HitOptions{Role: gfx.RoleButton, Expandable: true, Expanded: !state.sftpActivityCollapsed})
	header.Children(func() {
		ui.Icon(c, lucideIcons[iconHistory]).Size(15, 15).Color(pal.muted)
		ui.Text(c, label).Bold().Grow(1).Color(pal.text)
		chevron := iconChevronDown
		if state.sftpActivityCollapsed {
			chevron = iconChevronRight
		}
		ui.Icon(c, lucideIcons[chevron]).Size(14, 14).Color(pal.muted)
	})
	if header.Clicked() {
		c.After(func() { state.sftpActivityCollapsed = !state.sftpActivityCollapsed; state.invalidateSFTPActivity() })
	}
	if state.sftpActivityCollapsed {
		return
	}
	// 限制日志占用的高度，列表较长时独立滚动，文件区继续使用剩余空间。
	height := state.sftpActivityHeight(available) - 29
	ui.Scroll(c).Height(height).FillWidth().Shrink(0).PadX(8).Scrollbars().Label(label).Children(func() {
		if len(state.sftpActivity) == 0 {
			ui.Text(c, state.messages.PairActivityEmpty).Color(pal.muted).LineHeight(24)
		}
		for i := len(state.sftpActivity) - 1; i >= 0; i-- {
			entry := state.sftpActivity[i]
			ui.Row(c).FillWidth().MinWidth(0).Gap(10).Items(ui.Center).Height(21).Shrink(0).
				HitWith(sftpActivityRows.At(i), entry.detail, gfx.HitOptions{Role: gfx.RoleGroup, Hint: entry.detail, SkipFocus: true}).Children(func() {
				ui.Text(c, entry.clock).FontSize(metrics.FontSizeS).Color(pal.muted).Shrink(0)
				ui.Text(c, entry.device).MaxWidth(160).FontSize(metrics.FontSizeS).Ellipsis().Color(pal.muted)
				ink := pal.text
				if entry.failed {
					ink = pal.danger
				}
				ui.Text(c, entry.detail).FontSize(metrics.FontSizeS).Grow(1).Ellipsis().Color(ink)
			})
		}
	})
}

// invalidateSFTPActivity 在操作发生或日志展开状态变化时通知正在显示的文件窗口。
func (state *State) invalidateSFTPActivity() {
	// 任务可在后台会话完成，所有显示日志的宿主都需要刷新。
	if state.options.Invalidate != nil {
		state.options.Invalidate()
	}
	for _, w := range state.sftpWindows {
		if w.window != nil && !w.closed {
			w.window.Invalidate()
		}
	}
}
