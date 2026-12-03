package workbench

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// directoryTreeDock 表示目录树在同一设备文件列表旁的首选位置。
type directoryTreeDock uint8

const (
	directoryTreeDockLeft directoryTreeDock = iota
	directoryTreeDockTop
	// directoryTreeMaxHeight 限制顶部树占用的空间，长目录仍在内部滚动。
	directoryTreeMaxHeight = float32(160)
)

var (
	directoryTreeHandles = tree.Sub(sftpWindowHits, tree.Name("tree-dock-handle"))
	directoryTreeLeftTargets = tree.Sub(sftpWindowHits, tree.Name("tree-dock-left"))
	directoryTreeTopTargets = tree.Sub(sftpWindowHits, tree.Name("tree-dock-top"))
)

// directoryTreeOwner 返回当前端点已有的目录浏览器，独立本机端点只持有树模型。
func (v *sftpView) directoryTreeOwner() *sftpWindow {
	// 已打开的双栏文件窗口同时管理本机和远端树。
	if v.detached != nil {
		return v.detached
	}
	return v.localTree
}

// directoryTreeToggle 返回侧栏和独立窗口共用的树开关状态。
func (w *sftpWindow) directoryTreeToggle(local bool) (string, iconButtonStyle) {
	// 当前栏的打开状态决定提示和工具按钮选中态。
	if w.directoryTree[sideIndex(local)].enabled {
		return w.owner.messages.SFTPWindow.HideDirectoryTree, iconButtonActive
	}
	return w.owner.messages.SFTPWindow.ShowDirectoryTree, iconButtonQuiet
}

// directoryPaneWidths 返回左侧树宽和文件栏宽。顶部、隐藏和窄栏模式使用整栏文件表。
func (w *sftpWindow) directoryPaneWidths(local bool, displaySide int, width float32) (float32, float32) {
	// 偏好保留在屏幕侧；临时缩窄时自动改用顶部，恢复宽度后仍按原位显示。
	if w != nil && w.directoryTree[sideIndex(local)].enabled && w.owner.sftpTreeDocks[displaySide] != directoryTreeDockTop {
		if left, fits := directoryTreePaneWidths(max(width-16, 0)); fits {
			return left, width-left-directoryTreeGap
		}
	}
	return 0, width
}

// drawDirectoryTreeDocks 在本设备可用空间内注册顶部、左侧投放区，并预览选中位置。
func (w *sftpWindow) drawDirectoryTreeDocks(d *ui.DrawContext, local bool, displaySide int) {
	drag := &w.directoryTree[sideIndex(local)].dockDrag
	bounds := d.Rect
	top := bounds
	top.Height = min(directoryTreeMaxHeight, bounds.Height*.30)
	leftWidth, fits := directoryTreePaneWidths(bounds.Width)
	left := bounds
	left.Width = leftWidth
	topID, leftID := directoryTreeTopTargets.At(displaySide), directoryTreeLeftTargets.At(displaySide)
	drop := func(_, target gfx.ID) {
		// 只在释放至本栏目标后保存。切换位置沿用原来的展开、选区和滚动状态。
		position := directoryTreeDockLeft
		if target == topID {
			position = directoryTreeDockTop
		}
		if w.owner.sftpTreeDocks[displaySide] != position {
			w.owner.sftpTreeDocks[displaySide] = position
			w.owner.save()
			w.owner.invalidateSFTPWindows()
		}
	}
	// 两个候选区的左上角优先响应顶部；窄栏只提供可完整显示的顶部位置。
	if fits {
		d.DropTarget(drag, leftID, left, nil, drop)
	}
	d.DropTarget(drag, topID, top, nil, drop)
	if !drag.Dragging() {
		return
	}
	ink := w.owner.pal.accent
	if fits {
		d.Canvas.Rounded(left.Inset(gfx.All(2)), cornerPx(6), withAlpha(ink, .06))
	}
	d.Canvas.Rounded(top.Inset(gfx.All(2)), cornerPx(6), withAlpha(ink, .06))
	// 命中后用实际停靠面积绘制边框，指针离开合法区域即取消预览。
	preview := top
	switch drag.Target() {
	case leftID:
		preview = left
	case topID:
	default:
		return
	}
	d.Canvas.RoundedBorder(preview.Inset(gfx.All(2)), cornerPx(6), 2, ink, withAlpha(ink, .12))
}
