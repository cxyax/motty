package workbench

import (
	"fmt"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var sftpWindowHits = tree.Feature("sftp-window")
var (
	hitSFTPDetach    = tree.ID(sftpHits, "detach")
	sftpWindowSides  = tree.Sub(sftpWindowHits, tree.Name("sides"))
	sftpWindowLocal  = tree.Sub(sftpWindowSides, tree.Name("local"))
	sftpWindowRemote = tree.Sub(sftpWindowSides, tree.Name("remote"))
	sftpWindowRows   = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("rows")), tree.Sub(sftpWindowRemote, tree.Name("rows"))}
	// sftpWindowListRows records the scopes the two Lists name their rows in as
	// they declare them. The window addresses rows through them, and the test
	// helpers that still speak in sftpWindowRows resolve through them too.
	sftpWindowListRows        = [2]gfx.Scope{}
	sftpWindowFilter          = [2]gfx.ID{tree.ID(sftpWindowLocal, "filter"), tree.ID(sftpWindowRemote, "filter")}
	sftpWindowFilterClear     = [2]gfx.ID{tree.ID(sftpWindowLocal, "filter-clear"), tree.ID(sftpWindowRemote, "filter-clear")}
	sftpWindowTreeToggle      = [2]gfx.ID{tree.ID(sftpWindowLocal, "tree-toggle"), tree.ID(sftpWindowRemote, "tree-toggle")}
	sftpWindowTreeRows        = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("tree-rows")), tree.Sub(sftpWindowRemote, tree.Name("tree-rows"))}
	sftpWindowTreeDisclosures = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("tree-disclosures")), tree.Sub(sftpWindowRemote, tree.Name("tree-disclosures"))}
	sftpWindowTreeViewport    = [2]gfx.ID{tree.ID(sftpWindowLocal, "tree"), tree.ID(sftpWindowRemote, "tree")}
	sftpWindowTreeBar         = [2]gfx.ID{tree.ID(sftpWindowLocal, "tree-scroll"), tree.ID(sftpWindowRemote, "tree-scroll")}
	hitSFTPWindowCoverage     = tree.ID(sftpWindowLocal, "coverage")
	sftpWindowHeaderEditor    = [2]gfx.ID{tree.ID(sftpWindowLocal, "header-editor"), tree.ID(sftpWindowRemote, "header-editor")}
	sftpWindowHidden          = [2]gfx.ID{tree.ID(sftpWindowLocal, "hidden"), tree.ID(sftpWindowRemote, "hidden")}
	sftpWindowMore            = [2]gfx.ID{tree.ID(sftpWindowLocal, "more"), tree.ID(sftpWindowRemote, "more")}
	sftpWindowFilterToggle    = [2]gfx.ID{tree.ID(sftpWindowLocal, "filter-toggle"), tree.ID(sftpWindowRemote, "filter-toggle")}
	// sftpWindowSearchButton 为左右栏地址行的搜索按钮分配独立身份。
	sftpWindowSearchButton       = [2]gfx.ID{tree.ID(sftpWindowLocal, "search"), tree.ID(sftpWindowRemote, "search")}
	hitSFTPWindowSudoMode        = tree.ID(sftpWindowRemote, "sudo-mode")
	hitSFTPWindowHeaderDismiss   = tree.ID(sftpWindowHits, "header-dismiss")
	sftpWindowPath               = [2]gfx.ID{tree.ID(sftpWindowLocal, "path"), tree.ID(sftpWindowRemote, "path")}
	sftpWindowPathEdit           = [2]gfx.ID{tree.ID(sftpWindowLocal, "path-edit"), tree.ID(sftpWindowRemote, "path-edit")}
	sftpWindowBreadcrumbs        = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("breadcrumbs")), tree.Sub(sftpWindowRemote, tree.Name("breadcrumbs"))}
	sftpWindowList               = [2]gfx.ID{tree.ID(sftpWindowLocal, "list"), tree.ID(sftpWindowRemote, "list")}
	sftpWindowSortHits           = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("sort")), tree.Sub(sftpWindowRemote, tree.Name("sort"))}
	sftpWindowActions            = [2]gfx.Scope{tree.Sub(sftpWindowLocal, tree.Name("actions")), tree.Sub(sftpWindowRemote, tree.Name("actions"))}
	sftpWindowMenuActions        = tree.Sub(sftpWindowHits, tree.Name("menu-actions"))
	sftpWindowUp                 = [2]gfx.ID{tree.ID(sftpWindowLocal, "up"), tree.ID(sftpWindowRemote, "up")}
	sftpWindowRefresh            = [2]gfx.ID{tree.ID(sftpWindowLocal, "refresh"), tree.ID(sftpWindowRemote, "refresh")}
	sftpWindowNewFile            = [2]gfx.ID{tree.ID(sftpWindowLocal, "new-file"), tree.ID(sftpWindowRemote, "new-file")}
	sftpWindowNewFolder          = [2]gfx.ID{tree.ID(sftpWindowLocal, "new-folder"), tree.ID(sftpWindowRemote, "new-folder")}
	hitSFTPWindowSplit           = tree.ID(sftpWindowHits, "split")
	hitSFTPWindowUpload          = tree.ID(sftpWindowHits, "upload")
	hitSFTPWindowDownload        = tree.ID(sftpWindowHits, "download")
	hitSFTPWindowCloseCancel     = tree.ID(sftpWindowHits, "close-cancel")
	hitSFTPWindowCloseConfirm    = tree.ID(sftpWindowHits, "close-confirm")
	hitSFTPWindowExternalReplace = tree.ID(sftpWindowHits, "external-replace")
	hitSFTPWindowExternalKeep    = tree.ID(sftpWindowHits, "external-keep")
	hitSFTPWindowMenuDismiss     = tree.ID(sftpWindowHits, "menu-dismiss")
	hitSFTPWindowMenuCopy        = tree.ID(sftpWindowHits, "menu-copy")
	hitSFTPWindowMenuCopyName    = tree.ID(sftpWindowHits, "menu-copy-name")
	sftpWindowQueueActions       = tree.Sub(sftpWindowHits, tree.Name("queue-actions"))
	sftpWindowQueueRows          = tree.Sub(sftpWindowHits, tree.Name("queue-rows"))
	sftpWindowQueueStatus        = tree.Sub(sftpWindowHits, tree.Name("queue-status"))
	hitSFTPQueueDetails          = tree.ID(sftpWindowHits, "queue-details")
	hitSFTPQueueDetailsDismiss   = tree.ID(sftpWindowHits, "queue-details-dismiss")
	hitSFTPQueueReplaceAll       = tree.ID(sftpWindowHits, "queue-replace-all")
	hitSFTPQueueSkipAll          = tree.ID(sftpWindowHits, "queue-skip-all")
	hitSFTPQueueReplaceConfirm   = tree.ID(sftpWindowHits, "queue-replace-confirm")
	hitSFTPQueueReplaceCancel    = tree.ID(sftpWindowHits, "queue-replace-cancel")
)

type sftpWindowUI struct {
	// root names this window's page in the identity tree: every window is a
	// page of its own, and no two windows may name their controls alike.
	root       string
	windowPage *ui.Page
	// panes keeps what each pane's declaration leaves for the details painted
	// after the page: the panes are keyed containers of the window page now, not
	// pages of their own. body and queue are the rectangles the page laid out
	// for the split and the transfer queue.
	panes   [2]sftpWindowScratch
	body    gfx.Rect
	queue   gfx.Rect
	connect sftpWindowConnectScratch
	size    gfx.Size
	// bounds is the rectangle the view occupies in its canvas: the whole window
	// for a native one, the tab's rectangle when hosted in the main window.
	bounds       gfx.Rect
	list         [2]gfx.Rect
	offset       [2]float32
	offsetSynced [2]float32
	typeahead    [2]components.MenuTypeahead
	treeBarDrag  int // 1: local tree, 2: remote tree; zero when idle
	treeBarGrab  float32
	// columnDragging, columnDrag and the fit fields are the file lists' column
	// dividers. The area and widths the panes last painted are kept for the
	// pointer, which has no canvas of its own.
	columnDragging   [2]bool
	columnDrag       [2]int
	columnFitPending [2]bool
	columnFitDivider [2]int
	columnArea       [2]gfx.Rect
	columnWidths     [2]sftpColumnMetrics
	columnReorder    [2]sftpColumnHeaderDrag
	// split is the divider between the panes. It holds the position in pixels and
	// keeps the share across a window resize; the page declares it as ui.Splitter.
	split             ui.SplitterState
	tooltip           components.HoverTooltip
	menuOpen          bool
	menuAt            gfx.Point
	queueBounds       gfx.Rect
	queueScroll       *ui.ScrollState
	queueEntries      []int
	queueRevision     uint64
	queueConflicts    int
	queueBatch        transferBatch
	queueDetails      transferDetails
	sort              [2]sftpWindowSort
	headerAnchor      [2]ui.Box
	selection         [2]sftpWindowSelection
	profileQuickOpen  bool
	profileQuickFocus bool
	profileQuickBox   ui.Box
}

// sftpWindowScratch is the room one pane's declaration leaves for what is
// painted by hand after the page has been laid out. Every pane keeps its own, so
// the details painted after the page read the slots of the side they belong to.
type sftpWindowScratch struct {
	// bounds is the pane's rectangle as the page sees it: a pane declared in a
	// page is not drawn in a page of its own, so it reads its size from here.
	bounds  gfx.Rect
	local   bool
	scrollX float32
	header  ui.Box
	address ui.Box
	starBox ui.Box
	// addressWidth is the width the path got in the last paint: the path folds
	// against the room it actually has, as the painted slot was measured.
	addressWidth float32
	list         ui.Box
	tree         ui.Box
	treeSet      bool
	filter       ui.Box
	sudoMode     ui.Box
	buttons      [22]sftpIconButton
	buttonCount  int
}

// sftpWindowConnectScratch is the room the connecting page leaves for its icon.
type sftpWindowConnectScratch struct{ badge ui.Box }

// pageRoot is this window's page root: unique per window, since every window
// names its controls in the window's one identity tree.
func (w *sftpWindow) pageRoot() string {
	if w.ui.root == "" {
		w.ui.root = fmt.Sprintf("sftp-window-%d", w.session.ID)
	}
	return w.ui.root
}

// windowPage is the page that declares the window's own chrome, its connecting
// state and its two panes. Config takes it as the standalone window's page.
func (w *sftpWindow) windowPage() *ui.Page {
	if w.ui.windowPage == nil {
		w.ui.windowPage = ui.NewPage(ui.PageConfig{Tree: &tree, Root: w.pageRoot(), Theme: &w.owner.theme, EditMenu: &w.owner.editMenu, View: w.declareWindow})
	}
	return w.ui.windowPage
}

func sideIndex(local bool) int {
	if local {
		return 0
	}
	return 1
}

func (w *sftpWindow) paint(canvas *gfx.Canvas, size gfx.Size) {
	canvas.SetTree(&tree)
	w.owner.noteCanvasClick(canvas, w)
	w.ui.size = size
	w.ui.bounds = w.windowBodyBounds()
	theme := w.owner.Theme()
	canvas.Fill(gfx.Rect{Width: size.Width, Height: size.Height}, theme.Background)
	// The event pass a connecting control delivers may start the browser while
	// the page declares; this paint still shows what it declared.
	connecting := w.view.worker == nil && !w.disconnected
	// The page declares the panes and keeps their slots here; the details painted
	// after it read the side they belong to.
	w.ui.panes = [2]sftpWindowScratch{}
	w.ui.body, w.ui.queue = gfx.Rect{}, gfx.Rect{}
	w.windowPage().Draw(canvas, gfx.Rect{Width: size.Width, Height: size.Height}, w.declareWindow)
	if connecting {
		w.paintConnectingDetails(canvas)
		return
	}
	w.paintFileManagerDetails(canvas, w.ui.bounds, gfx.Rect{Width: size.Width, Height: size.Height})
}

// paintPaneHeaderOverlays refreshes each pane's column header geometry and
// paints column resize dividers (when dividers is true) and reorder feedback.
func (w *sftpWindow) paintPaneHeaderOverlays(canvas *gfx.Canvas, dividers bool) {
	for side := range w.ui.panes {
		header := w.ui.panes[side].header
		if !header.Valid() {
			continue
		}
		rect := header.Rect()
		if rect.Width <= 16 || rect.Height <= 0 {
			continue
		}
		w.ui.columnArea[side] = gfx.Rect{X: rect.X + 8 - w.ui.panes[side].scrollX, Y: rect.Y, Width: rect.Width - 16, Height: rect.Height}
		if dividers && w.owner.sftpColumnResizeAvailable() {
			w.paintColumnDividers(canvas, side, rect)
		}
		w.paintColumnReorder(canvas, side)
	}
}

// The window's body is a padded column: the panes take what is left, the transfer
// queue keeps a share at the bottom when it has entries, and the status line
// closes it. The main-window tab lays the same parts out at absolute rectangles,
// so both read the same metrics.
const (
	sftpWindowPad          = float32(12)
	sftpWindowGap          = float32(8)
	sftpWindowStatusHeight = float32(20)
)

// windowBodyBounds is the room below the window's titlebar strip: the bar takes
// standaloneTitlebarHeight, and everything the window shows is laid out inside it.
func (w *sftpWindow) windowBodyBounds() gfx.Rect {
	size := w.ui.size
	return gfx.Rect{Y: standaloneTitlebarHeight, Width: size.Width, Height: max(size.Height-standaloneTitlebarHeight, 0)}
}

// declareWindow declares the window's own chrome: its titlebar and, under it,
// the connecting state while there is no browser or else the two panes, the
// transfer queue and the status line.
func (w *sftpWindow) declareWindow(c ui.C) {
	ui.Column(c).Fill().Children(func() {
		declareWindowTitlebar(c, w.owner.pal, w.owner.messages.SFTPWindow.Title, w.session.Title+" · "+w.session.Address)
		w.declareWindowBody(c)
	})
}

// declareWindowBody declares what the window shows under its bar. The panes are
// keyed containers of this page, laid out at the split's panel rectangles below
// the bar exactly as the main-window tab lays them out in its own rectangle.
func (w *sftpWindow) declareWindowBody(c ui.C) {
	size := w.ui.size
	w.declareFileManagerContent(c, w.windowBodyBounds(), false)
	w.declareFileManagerOverlays(c, gfx.Rect{Width: size.Width, Height: size.Height})
}

// sftpWindowSplitExtent is the room ui.Splitter's divider takes between the panes.
// The page declares it one pixel thick, as the painted separator was; the panes
// are worked out before the layout so a first paint knows the room it has.
const sftpWindowSplitExtent = float32(1)

// paneSplitWidth is the width the first pane takes in a body of the given width.
// The share the divider keeps is used while it has one, so a window resize keeps
// the proportion; otherwise the position in pixels is kept inside the limits.
func (w *sftpWindow) paneSplitWidth(bodyWidth float32) float32 {
	return sftpPaneSplitWidth(&w.ui.split, bodyWidth)
}

// sftpPaneSplitWidth 用文件管理器的分隔条比例为两个文件面板分配宽度。
func sftpPaneSplitWidth(split *ui.SplitterState, bodyWidth float32) float32 {
	// 窄窗口按可用空间平分，宽窗口为两个目录分别保留拖动余量。
	least := min(float32(220), max(0, (bodyWidth-sftpWindowSplitExtent)/2))
	most := max(bodyWidth-sftpWindowSplitExtent-least, least)
	width := split.Pos
	if split.Ratio > 0 {
		width = split.Ratio * (bodyWidth - sftpWindowSplitExtent)
	}
	if width <= 0 {
		width = max(min((bodyWidth-sftpWindowSplitExtent)/2, most), least)
	}
	return min(max(width, least), most)
}

// declarePanes declares the two panes and the splitter between them as a row.
func (w *sftpWindow) declarePanes(c ui.C, body gfx.Rect, firstLocal bool, parts bool) {
	w.owner.declareSFTPBrowserSplit(c, body, &w.ui.split, hitSFTPWindowSplit, w, func(side int, width float32) {
		local := firstLocal
		if side == 1 {
			local = !firstLocal
		}
		w.declarePaneSide(c, gfx.Rect{Width: width, Height: body.Height}, local, parts)
	})
}

// declareSFTPBrowserSplit 为所有文件传输组合排列相同的目录面板与可拖动分隔条。
func (state *State) declareSFTPBrowserSplit(c ui.C, body gfx.Rect, split *ui.SplitterState, id gfx.ID, w *sftpWindow, pane func(int, float32)) {
	state.measureSFTPColumnText(c.Canvas())
	if split.Ratio == 0 && split.Pos == 0 {
		split.Ratio = .5
	}
	left := sftpPaneSplitWidth(split, body.Width)
	split.Pos = left
	minimum := min(float32(220), max(0, (body.Width-sftpWindowSplitExtent)/2))
	// 宽度和分隔线只能计算一次，两个独立服务器也用同样的分栏规则。
	ui.Column(c).Height(body.Height + 2*sftpWindowPad).Shrink(0).Pad(sftpWindowPad).Children(func() {
		ui.Row(c).Grow(1).Shrink(1).Children(func() {
			pane(0, left)
			ui.Splitter(c, split).SplitterThickness(sftpWindowSplitExtent).Mins(minimum, minimum).Label(state.messages.SFTPWindow.Title).Hit(id, state.messages.SFTPWindow.Title)
			pane(1, max(0, body.Width-left-sftpWindowSplitExtent))
			state.declareSFTPSwapButton(c, left+sftpWindowSplitExtent/2, w)
		})
	})
}

// declareSFTPSwapButton 让交换操作随分隔线移动，并与两侧设备名称垂直对齐。
func (state *State) declareSFTPSwapButton(c ui.C, center float32, w *sftpWindow) {
	blocked := state.modal != modalNone
	swap := state.swapPairEndpoints
	if w != nil {
		if w.disconnected {
			return
		}
		blocked = blocked || w.localListBlocked()
		swap = w.swapFilePanes
	} else {
		if state.remotePair[0].kind == pairUnset || state.remotePair[1].kind == pairUnset || state.pairPickers[0] != nil || state.pairPickers[1] != nil {
			return
		}
		blocked = blocked || state.pairMenu.open || state.pairEditorView() != nil
	}
	// 绝对定位让两个目录仍然紧贴分隔线，按钮以外的分隔线继续接收拖动。
	const width = 32
	label := state.messages.PairSwap
	if ui.Button(c, label).Small().Outline().Icon(lucideIcons[iconForward]).IconOnly().Size(width, 28).
		Absolute().Left(max(0, center-width/2)).Top(8).Tooltip(label).Hit(tree.ID(pairPaneHits, "swap"), label).Disabled(blocked).Clicked() {
		c.After(swap)
	}
}

// declareConfirmations declares the window's alert dialogs: the question before a
// close with transfers running, and the choice an external edit of an open file
// raises. They are page dialogs, so their buttons are the application's identities.
func (w *sftpWindow) declareConfirmations(c ui.C) {
	m := w.owner.messages
	w.owner.declareTransferConflict(c, w.view)
	if w.closeConfirm {
		dialog := ui.Dialog(c, ui.DialogSpec{
			Title: m.SFTPWindow.CloseTitle, Description: w.closeDescription(), Width: 512,
			Layer: dialogLayer + 1, Scope: dialogScope, CloseID: hitSFTPWindowCloseCancel,
			InitialFocusID: hitSFTPWindowCloseCancel, NoClose: true,
		})
		dialog.Footer(func() {
			w.owner.dialogActionFooter(c,
				components.ButtonAction{ID: hitSFTPWindowCloseCancel, Label: m.Cancel, Variant: components.ButtonOutline},
				components.ButtonAction{ID: hitSFTPWindowCloseConfirm, Label: m.SFTPWindow.CloseTransfers, Variant: components.ButtonDestructive},
			)
		})
	}
	if w.sudoSFTPOpen && !w.closeConfirm {
		w.owner.declareStyledSudoDialogActions(c, &w.sudoSFTP, w.submitSudoSFTP, w.cancelSudoSFTP)
	}
	if w.externalConflict != 0 && !w.closeConfirm && !w.sudoSFTPOpen && w.view.dialog == sftpDialogNone {
		if edit := w.owner.editByID(w.externalConflict); edit != nil {
			tools := m.Tools
			dialog := ui.Dialog(c, ui.DialogSpec{
				Title: tools.ExtEditConflictTitle, Description: fmt.Sprintf(tools.ExtEditConflictDescriptionFmt, edit.name), Width: 512,
				Layer: dialogLayer + 1, Scope: dialogScope, CloseID: hitSFTPWindowExternalKeep,
				InitialFocusID: hitSFTPWindowExternalKeep, NoClose: true,
			})
			dialog.Footer(func() {
				w.owner.dialogActionFooter(c,
					components.ButtonAction{ID: hitSFTPWindowExternalKeep, Label: m.Cancel, Variant: components.ButtonOutline},
					components.ButtonAction{ID: hitSFTPWindowExternalReplace, Label: tools.ExtEditReplace, Variant: components.ButtonDestructive},
				)
			})
		}
	}
}

// declarePaneSide declares one pane as a keyed container of the window page and
// keeps the room its declaration leaves for the details the page does not paint.
// The pane is laid out by the row at the width it was given, so its declaration
// reads the room from there.
func (w *sftpWindow) declarePaneSide(c ui.C, bounds gfx.Rect, local bool, part bool) {
	if bounds.Width <= 0 || bounds.Height <= 0 {
		return
	}
	side := sideIndex(local)
	s := &w.ui.panes[side]
	*s = sftpWindowScratch{local: local, bounds: bounds}
	if part {
		name := fileTabRemotePart
		if local {
			name = fileTabLocalPart
		}
		c.Part(name)
	}
	ui.Column(c.KeyInt(side)).Width(bounds.Width).Height(bounds.Height).Shrink(0).
		Children(func() {
			if !local && w.disconnected {
				m := w.owner.messages
				if w.session.host.supportsPairSFTP() && !w.owner.terminalOnly && !w.owner.elevated {
					if w.devicePicker == nil {
						w.devicePicker = w.owner.newPairDevicePicker(false)
						w.devicePicker.origin = w
					}
					// 在当前文件窗口直接展开目录，保留本机浏览和重连原主机的入口。
					remoteSide, label := sideIndex(!w.firstLocal()), m.PairRight
					if remoteSide == 0 {
						label = m.PairLeft
					}
					ui.Column(c).Fill().Pad(8).Gap(6).Clip().Children(func() {
						w.owner.declarePairPicker(c, w.devicePicker, remoteSide, bounds.Width-16, label)
					})
				} else {
					ui.Column(c).Fill().Center().Children(func() {
						if ui.Button(c, m.ConnRetry).Small().Outline().Clicked() {
							c.After(w.resumeFileConnection)
						}
					})
				}
				return
			}
			w.declarePane(c, s)
		})
}

// declareStatusLine declares what the window says under the panes: the roots a
// browse-synchronized pair shows, else its status, error or hint.
func (w *sftpWindow) declareStatusLine(c ui.C) {
	m := w.owner.messages
	theme := w.owner.Theme()
	status := w.view.status
	// A remote deletion runs beside the window's other work; while nothing
	// else holds the remote side, the status line is the deletion's.
	deleting := w.view.deletingRemote() && !w.view.busy
	if deleting {
		status = w.owner.sftpDeleteStatus(w.view)
	}
	if w.view.errorText != "" {
		status = w.view.errorText
	}
	if !w.connected() {
		if w.ownsConnection && w.session.reconnectPending {
			status = w.owner.reconnectStatusText(c.Canvas(), &w.session)
		} else if w.connecting() {
			status = fmt.Sprintf(m.SFTPWindow.ConnectingFmt, w.session.Title)
		} else {
			status = m.SFTPWindow.Disconnected
		}
	}
	if status == "" {
		if w.browse.enabled {
			status = w.browseDescription()
		} else {
			status = m.SFTPWindow.DragHint
		}
	}
	// The deletion's own cancel: it stops the deletion and leaves the
	// transfers and listings on the connection alone.
	cancelDelete := func() {
		if !w.view.deletingRemote() {
			return
		}
		if ui.Button(c, m.SFTPCancelTransfer).XSmall().Ghost().Shrink(0).Clicked() {
			w.owner.cancelSFTPDelete(w.view)
			w.invalidate()
		}
	}
	if w.browse.enabled {
		ui.Row(c).Height(sftpWindowStatusHeight).Gap(6).Items(ui.Center).Children(func() {
			if w.view.busy || w.view.localBusy || deleting {
				ui.Spinner(c).Size(16, 16).Shrink(0)
			}
			ui.Icon(c, lucideIcons[iconSFTPBrowseSync]).Size(14, 14).Color(w.owner.pal.success)
			ui.Text(c, m.SFTPWindow.BrowseRootLabel).FontSize(theme.Metrics.FontSizeS).Color(theme.Foreground)
			ui.Text(c, w.browse.roots[0]).FontSize(theme.Metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().Grow(1)
			ui.Icon(c, lucideIcons[iconForward]).Size(12, 12).Color(theme.MutedForeground)
			ui.Text(c, w.browse.roots[1]).FontSize(theme.Metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().Grow(1)
			if status != "" && status != w.browseDescription() {
				ui.Text(c, status).FontSize(theme.Metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().Grow(1)
			}
			cancelDelete()
		})
		return
	}
	ui.Row(c).Height(sftpWindowStatusHeight).Gap(6).Items(ui.Center).Children(func() {
		if w.view.busy || w.view.localBusy || deleting {
			ui.Spinner(c).Size(16, 16).Shrink(0)
		}
		ui.Text(c, status).FontSize(theme.Metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().Grow(1).LineHeight(sftpWindowStatusHeight)
		cancelDelete()
	})
}

func (w *sftpWindow) canTransfer(local bool) bool {
	if !w.connected() || w.view.worker == nil || w.navigationBusy() || w.bookmark.open || w.fileProperties.open || w.view.dialog != sftpDialogNone || w.closeConfirm || w.sudoSFTPOpen || w.externalConflict != 0 || w.view.path == "" || w.view.lfolder.path == "" {
		return false
	}
	return !w.folder(!local).searching() && w.selection(local).count > 0
}

// paintPaneDetails paints what a pane's view lays out but does not paint itself:
// the icon buttons, the path and filter, the directory tree, the list's scroll
// bar and the empty message. It runs after the view's elements, with the room the
// declaration kept in s.
func (w *sftpWindow) paintPaneDetails(canvas *gfx.Canvas, s *sftpWindowScratch, local bool) {
	side := sideIndex(local)
	folder := w.folder(local)
	if !local {
		w.view.places.anchors[1] = s.starBox.Rect()
	} else {
		w.view.places.anchors[0] = s.starBox.Rect()
	}
	if path := s.address.Rect(); path.Width > 0 {
		s.addressWidth = path.Width
	}
	listBounds := s.list.Rect()
	w.ui.list[side] = listBounds
	if !s.treeSet {
		w.directoryTree[side].visible = w.directoryTree[side].visible[:0]
		w.directoryTree[side].bounds = gfx.Rect{}
		w.directoryTree[side].scrollOffset = 0
	} else {
		tree := &w.directoryTree[side]
		if tree.treeBox.Valid() {
			tree.bounds = tree.treeBox.Rect()
			if scroll := tree.treeBox.ScrollState(); scroll != nil {
				tree.scrollOffset = scroll.Offset
			} else {
				tree.scrollOffset = 0
			}
		} else {
			tree.bounds = s.tree.Rect()
			tree.scrollOffset = 0
		}
	}
	area := s.list.ScrollState()
	viewportHeight := listBounds.Height
	if area != nil {
		if w.ui.offset[side] != w.ui.offsetSynced[side] {
			// The model (history restore, a filter, a sort, a test) asked for an
			// offset by writing it; hand it to the List.
			area.ScrollTo(w.ui.offset[side])
		}
		folder.listScroll = area
		folder.scrollOffset = area.Offset
		folder.scrollX = area.OffsetX
		w.ui.offset[side] = area.Offset
		w.ui.offsetSynced[side] = area.Offset
		folder.first = max(0, int(area.Offset/sftpRowHeight))
		if area.Viewport > 0 {
			viewportHeight = area.Viewport
		}
		if snapSFTPScroll(area.OffsetX) != s.scrollX {
			canvas.RequestFrame()
		}
	}
	folder.visibleRows = max(1, int(viewportHeight/sftpRowHeight))
}

// declareSudoToggle declares the remote pane's sudo toggle as a page control. It is
// a two-state button: the window's click handler flips the browser's sudo mode under
// the identity it has always had.
func (w *sftpWindow) declareSudoToggle(c ui.C) ui.Box {
	theme, m := w.owner.Theme(), w.owner.messages
	label := m.SFTPModeToggle
	toggle := ui.ToggleBase(c, w.owner.pageFlag(w.view.sudo), label).
		Hit(hitSFTPWindowSudoMode, label).Width(64).Height(28).Shrink(0).
		PadX(8).Gap(4).Items(ui.Center).Radius(theme.Metrics.RadiusControl).Border(1, theme.Input)
	if w.view.sudo {
		toggle = toggle.Background(theme.Accent).Border(1, theme.Primary)
	}
	toggle.Children(func() {
		ui.Text(c, label).FontSize(theme.Metrics.FontSizeS).Color(theme.Foreground).Ellipsis()
	})
	return toggle
}

// declarePane declares one side of the window: its title and actions, the path,
// the filter, the column headers and the room the list takes. Its slots go into
// the side's own scratch, so the details painted after the page read the right
// side even when the panes swap places.
func (w *sftpWindow) declarePane(c ui.C, s *sftpWindowScratch) {
	local := s.local
	// Only the owning pane checks focus. The other pane may be declared
	// after the editor requested focus but before the frame applies it.
	if edit := w.view.rename; edit != nil && edit.local == local {
		blocked := w.localListBlocked() || !local && !w.connected()
		w.view.reconcileSFTPRename(c.Canvas(), blocked)
	}
	side := sideIndex(local)
	folder := w.folder(local)
	theme, m := w.owner.Theme(), w.owner.messages
	bounds := s.bounds
	compact := bounds.Height < 230
	_, fileWidth := w.directoryPaneWidths(local, sideIndex(local == w.firstLocal()), bounds.Width)
	columns := w.owner.sftpColumnMetrics(max(fileWidth-sftpPaneColumnInset, 0), sftpColumnNameGap)
	if w.ui.columnFitPending[side] {
		fit := w.owner.sftpColumnFitWidth(folder, c.Canvas(), w.ui.columnFitDivider[side])
		columns = w.owner.applySFTPColumnFit(columns, w.ui.columnFitDivider[side], fit)
		w.ui.columnFitPending[side] = false
	}
	w.ui.columnWidths[side] = columns
	icon := func(id gfx.ID, glyph uint8, hint string, disabled bool, style iconButtonStyle) ui.Box {
		box := w.owner.declareIconButton(c, id, glyph, hint, disabled, style).Size(28, 28)
		s.buttons[s.buttonCount] = sftpIconButton{box: box, id: id}
		s.buttonCount++
		return box
	}
	ui.Column(c).Fill().Pad(8).Gap(6).Children(func() {
		title := m.SFTPWindow.Remote
		if local {
			title = m.SFTPWindow.Local
		}
		canChoose := !w.owner.terminalOnly && !w.owner.elevated && w.session.host.supportsPairSFTP()
		if canChoose {
			var host *Host
			if !local {
				host = &w.session.host
			}
			w.owner.declareSFTPDeviceSelector(c, host, sideIndex(local == w.firstLocal()), bounds.Width,
				w.localListBlocked() || w.view.sudo, func() { w.choosePaneDevice(local, nil) })
		}
		declareSFTPPaneToolbar(c, func() {
			if !canChoose {
				ui.Text(c, title).Bold().Ellipsis().Grow(1)
			}
			if !local {
				w.declareDisconnectButton(c, tree.ID(pairPaneHits, "window-disconnect"), -1)
			}
			if !local && sudoSFTPAvailable(&w.session, w.view) {
				s.sudoMode = w.declareSudoToggle(c)
			}
			treeHint, treeStyle := w.directoryTreeToggle(local)
			icon(sftpWindowTreeToggle[sideIndex(local)], iconDirectoryTree, treeHint, false, treeStyle)
			if !local && bounds.Width >= 420 {
				icon(hitSFTPWindowUpload, iconSFTPUpload, m.SFTPWindow.Upload, !w.canTransfer(true), iconButtonQuiet)
				icon(hitSFTPWindowDownload, iconDownload, m.SFTPWindow.Download, !w.canTransfer(false), iconButtonQuiet)
			}
			if local || bounds.Width >= 340 {
				icon(sftpWindowUp[sideIndex(local)], iconSFTPUp, m.SFTPUp, folder.path == "" || !local && (w.view.busy || !w.connected()), iconButtonQuiet)
				icon(sftpWindowRefresh[sideIndex(local)], iconRefresh, m.SFTPRefresh, !local && (w.view.busy || (!w.connected() && !w.canReconnectOwned())), iconButtonQuiet)
			}
			hiddenStyle := iconButtonQuiet
			if folder.showHidden {
				hiddenStyle = iconButtonActive
			}
			icon(sftpWindowHidden[sideIndex(local)], iconEye, m.Tools.FilesShowHidden, false, hiddenStyle)
			if local {
				icon(hitSFTPLocationProfiles, iconSFTPProfiles, m.SFTPWindow.BookmarkTitle, w.browse.pending != nil, iconButtonQuiet)
				icon(hitSFTPProfileQuick, iconChevronDown, m.SFTPWindow.ProfileChoose, w.browse.pending != nil || w.visibleProfileCount() == 0, iconButtonQuiet)
				hint := m.SFTPWindow.BrowseSync
				if w.browse.enabled {
					hint = w.browseDescription()
				}
				browseStyle := iconButtonQuiet
				if w.browse.enabled {
					browseStyle = iconButtonActive
				}
				icon(hitSFTPBrowseSync, iconSFTPBrowseSync, hint, !w.browse.enabled && (w.navigationBusy() || !w.connected()), browseStyle)
			}
			icon(sftpWindowMore[sideIndex(local)], iconEllipsis, m.Tools.FilesMore, false, iconButtonQuiet)
		})
		ui.Row(c).Height(32).Gap(2).Items(ui.Center).Children(func() {
			if folder.pathEditing && !w.owner.sftpPathInput && c.Canvas().Focused() != sftpWindowPath[side] {
				folder.pathEditing = false
				folder.resetPathInput()
			}
			// The path collapses against the room the crumbs actually get: the
			// pane's padding, the star and the row's gaps, as the painted slot was
			// measured.
			addressWidth := max(bounds.Width-2*8-2*sftpButton-3*2, 80)
			if s.addressWidth > 0 {
				addressWidth = s.addressWidth
			}
			s.address = w.owner.declareSFTPAddress(c, folder, sftpWindowPath[side], sftpWindowPathEdit[side], sftpWindowBreadcrumbs[side], addressWidth, !local && w.view.busy, folder.displayFilename(folder.path)).Height(32).Grow(1)
			icon(sftpWindowSearchButton[side], iconSearch, m.Tools.FilesFilterLabel, folder.path == "", folder.filterButtonStyle())
			starID := hitSFTPBookmarkToggle
			if local {
				starID = hitSFTPLocalStar
			}
			star := uint8(iconStar)
			if w.directoryFavorite(local) {
				star = iconStarSolid
			}
			s.starBox = icon(starID, star, m.SFTPWindow.DirectoryFavorites, false, iconButtonQuiet)
		})
		if local {
			w.owner.declareLocalCoverage(c, folder, hitSFTPWindowCoverage)
		}
		kind := pairServer
		if local {
			kind = pairLocal
		}
		site := pairEndpoint{kind: kind, view: w.view}
		if folder.filterOpen {
			s.filter = w.owner.declareSFTPPaneSearch(c, site, sftpWindowFilter[side], func() { w.applyFolderFilter(local) })
		}
		w.owner.declareSFTPDirectory(c, site, side, s, columns, w)
		selection := w.selection(local)
		count := selection.count
		if !compact {
			ui.Text(c, w.owner.sftpPaneItemStatus(w.view, folder, local, count)).FontSize(theme.Metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().LineHeight(20)
		}
		if !compact {
			ui.Row(c).Height(28).Gap(2).Items(ui.Center).Children(func() {
				if count == 0 {
					return
				}
				for _, action := range w.selectionActions(local) {
					style := iconButtonQuiet
					// One remote deletion at a time: the next waits for it.
					deleteWaits := false
					if sftpWindowActionIDs[action.index] == hitSFTPDelete {
						style = iconButtonDanger
						deleteWaits = !local && w.view.deletingRemote()
					}
					icon(sftpWindowActions[sideIndex(local)].At(action.index), action.glyph, action.label, w.browse.pending != nil || w.view.busy && !local || local && w.view.localBusy || !local && !w.connected() || deleteWaits, style)
				}
			})
			if bounds.Height >= 320 {
				if count == 1 {
					ui.Text(c, w.owner.sftpDetailsLine(w.view, folder.rows[selection.index].entry)).FontSize(metrics.FontSizeS).Color(theme.MutedForeground).Ellipsis().LineHeight(18)
				} else {
					ui.Slot(c).Height(18)
				}
			}
		}
	})
	// The page needs the popup anchors before it paints, so they are taken here
	// rather than after the page has been laid out.
	for _, button := range s.buttons[:s.buttonCount] {
		switch button.id {
		case sftpWindowMore[side]:
			w.ui.headerAnchor[side] = button.box
		case hitSFTPProfileQuick:
			w.ui.profileQuickBox = button.box
		}
	}
}

// sftpPaneItemStatus 显示当前目录的条目数、筛选结果及已选数量。
func (state *State) sftpPaneItemStatus(view *sftpView, folder *sftpFolder, local bool, count int) string {
	m := state.messages
	if folder.searching() {
		return state.sftpSearchStatus(folder)
	}
	// An `ls`-derived listing counts approximately, so it says so.
	format := m.SFTPItemsFmt
	if !local && view.approximate {
		format = m.SCPItemsFmt
	}
	status := fmt.Sprintf(format, len(folder.rows))
	if folder.filterInputEditor().String() != "" {
		status = fmt.Sprintf(m.Tools.FilesFilterCountFmt, len(folder.rows), sftpVisibleRowCount(folder))
		if !local && view.approximate {
			status += " · " + fmt.Sprintf(m.SCPItemsFmt, len(folder.rows))
		}
	}
	if count > 0 {
		status += " · " + fmt.Sprintf(m.SFTPWindow.SelectedFmt, count)
	}
	return status
}

// declareSFTPPaneToolbar 为文件窗口和侧栏页排列当前位置及其操作按钮。
func declareSFTPPaneToolbar(c ui.C, content func()) {
	// 调用方提供固定标题或可切换的设备按钮，文件操作使用相同的行高和间距。
	ui.Row(c).Height(28).Gap(4).Items(ui.Center).Children(content)
}

// declareSFTPPaneColumns keeps the sortable header aligned with the scrolled rows.
func (state *State) declareSFTPPaneColumns(c ui.C, viewportWidth, contentWidth, scrollX float32, columns sftpColumnMetrics, order sftpWindowSort, sortHits gfx.Scope, side int, drag *sftpColumnHeaderDrag) ui.Box {
	theme := c.Theme()
	header := ui.Row(c).Width(viewportWidth).Height(sftpListHeaderHeight).Shrink(0).Clip().Background(theme.Muted)
	if drag != nil {
		header = header.HitWith(sftpWindowColumnHeader[side], state.messages.Tools.FilesColumns, gfx.HitOptions{Role: gfx.RoleGroup, SkipFocus: true}).
			HitOutset(24, 16, 24, 16).DropTarget(&drag.state, drag.accept, drag.drop)
	}
	header.Children(func() {
		ui.Row(c).Width(contentWidth).Height(sftpListHeaderHeight).Gap(sftpColumnNameGap).PadX(8).Items(ui.Center).Absolute().Top(0).Left(-scrollX).Children(func() {
			for _, entry := range state.sftpColumns.entries {
				if entry.Enabled {
					state.declareSFTPSortHeader(c, sortHits.At(int(entry.Key)), entry.Key, order, true, columns[entry.Key], false, false, drag)
				}
			}
		})
	})
	return header
}

// declareSFTPPaneFileList 统一绘制目录列表的边框、滚动区和多选状态。
func (state *State) declareSFTPPaneFileList(c ui.C, folder *sftpFolder, contentWidth float32, overflowX bool, parentRow func(), drawRow func(ui.ListRow)) ui.Box {
	// 在列表声明前后同步选区，让键盘和指针使用同一组文件。
	theme, label := c.Theme(), state.messages.SFTPFiles
	var list ui.Box
	ui.Column(c).Grow(1).MinHeight(0).Pad(1).Background(theme.Background).Radius(cornerPx(6)).
		Border(1, theme.Border).Children(func() {
		parentRow()
		folder.prepareSFTPList()
		folder.seedSFTPListChoice()
		bottomPad := float32(0)
		if overflowX {
			bottomPad = catalogBarGutter
		}
		list = ui.List(c, &folder.list, len(folder.shownRows()), drawRow).Grow(1).Sideways().MinContentWidth(contentWidth).
			PadSides(0, catalogBarGutter, bottomPad, 0).Label(label).AlwaysScrollbars().ScrollbarSize(catalogBarGutter).ScrollbarLabels(label, "")
		folder.seedSFTPListCurrent()
		if folder.list.Changed() {
			folder.takeSFTPListChoice()
		}
	})
	return list
}

// Account for the pane padding, list frame and scrollbar gutter before
// measuring its columns; the column row also has eight pixels of padding on each side.
const (
	sftpPaneViewportInset = float32(30)
	sftpPaneColumnInset   = sftpPaneViewportInset + 16
)

// declareSFTPDirectory 绘制所有传输端点的目录表，统一表头、行、选区、键盘提交与文件预览。
func (state *State) declareSFTPDirectory(c ui.C, site pairEndpoint, side int, s *sftpWindowScratch, columns sftpColumnMetrics, manager *sftpWindow) {
	local, folder, width := site.kind == pairLocal, site.folder(), s.bounds.Width
	order := folder.sortOrder
	if !local && manager == nil {
		order = site.view.detached.ui.sort[sideIndex(false)]
	}
	sortHits := tree.Sub(tree.Sub(pairPaneHits, gfx.Index(side)), tree.Name("sort"))
	background := pairListBackgrounds.At(side)
	owner, displaySide := site.view.directoryTreeOwner(), side
	bar := tree.ID(sortHits, "tree-scroll")
	if manager != nil {
		order, sortHits, background = manager.ui.sort[side], sftpWindowSortHits[side], sftpWindowList[side]
		owner, displaySide, bar = manager, sideIndex(local == manager.firstLocal()), sftpWindowTreeBar[side]
	}
	treeWidth, fileWidth := owner.directoryPaneWidths(local, displaySide, width)
	viewportWidth := max(0, fileWidth-sftpPaneViewportInset)
	files := func() {
		searching := folder.searching()
		contentWidth := viewportWidth
		if !searching {
			contentWidth = max(viewportWidth, state.sftpColumnTotalWidth(columns, sftpColumnNameGap)+16)
		}
		overflowX := !searching && contentWidth > viewportWidth
		s.scrollX = snapSFTPScroll(min(max(folder.scrollX, 0), max(contentWidth-viewportWidth, 0)))
		var drag *sftpColumnHeaderDrag
		if manager != nil && state.sftpColumnReorderAvailable() {
			drag = manager.ensureColumnDrag(side)
		}
		if !searching {
			s.header = state.declareSFTPPaneColumns(c, viewportWidth, contentWidth, s.scrollX, columns, order, sortHits, side, drag)
		}
		s.list = state.declareSFTPPaneFileList(c, folder, contentWidth, overflowX, func() {
			if searching {
				return
			}
			// 上级目录独立于文件选区，不能作为传输、删除或重命名目标。
			state.declareSFTPParentRow(c, tree.ID(sortHits, "parent-directory"), folder, local, func(parent string) {
				if manager != nil {
					if !manager.localListBlocked() && state.sftpNavigationReady(site.view, local) {
						manager.navigate(local, parent)
					}
				} else if state.modal == modalNone && state.pairReady(site) {
					if local {
						state.navigateLocalDirectory(site.view, parent)
					} else {
						state.openSFTPDirectory(site.view, parent)
					}
				}
			})
		}, func(row ui.ListRow) {
			// 行命中跟随当前承载的窗口或栏位，菜单不会选择另一台主机的同名文件。
			if manager != nil {
				sftpWindowListRows[side], folder.listRowsScope = row.ID.Scope(), row.ID.Scope()
			} else {
				state.remotePair[side].rowScope = row.ID.Scope()
			}
			if searching {
				// 递归命中以相对目录区分同名文件，沿用侧栏的名称高亮和结果布局。
				state.declareSFTPListRow(row, folder, site.view, true, contentWidth, columns)
			} else {
				state.declareSFTPPaneFileRow(row, site.view, folder, local, fileWidth, contentWidth, columns)
			}
		})
		if manager == nil || len(folder.shownRows()) == 0 {
			s.list.DrawOver(func(d *ui.DrawContext) {
				if manager == nil {
					// The two-endpoint page has no native-window paint pass to sync its scroll.
					if scroll := s.list.ScrollState(); scroll != nil {
						folder.listScroll, folder.scrollX = scroll, scroll.OffsetX
						if snapSFTPScroll(scroll.OffsetX) != s.scrollX {
							d.Canvas.RequestFrame()
						}
					}
				}
				if len(folder.shownRows()) != 0 {
					return
				}
				label := state.messages.SFTPEmpty
				switch {
				case searching && folder.search.failure != "":
					label = state.messages.Tools.FilesSearchUnavailable
				case searching && folder.search.running:
					label = state.messages.Tools.FilesSearchSearching
				case searching:
					label = state.messages.Tools.FilesSearchNoMatches
				case !local && site.view.busy:
					label = state.messages.SFTPLoading
				case local && folder.coverageEmpty != "":
					label = folder.coverageEmpty
				case folder.filterInputEditor().String() != "":
					label = state.messages.TerminalFindNoMatches
				}
				d.Canvas.LabelCenter(label, d.Rect, gfx.TextStyle{Size: metrics.FontSizeM, Color: state.pal.muted})
			})
		}
		if folder.list.Changed() {
			if w := site.view.detached; w != nil {
				w.selectionChanged(local)
			}
		}
		i, submitted := folder.list.Submitted()
		if !submitted || i < 0 || i >= len(folder.shownRows()) {
			return
		}
		if searching {
			if manager == nil || !manager.localListBlocked() {
				state.openSFTPEndpointSearchResult(site.view, local, i)
			}
			return
		}
		if manager != nil {
			if !manager.listBlocked() {
				manager.openEntry(local, i)
			}
			return
		}
		if !state.pairReady(site) {
			return
		}
		entry := folder.rows[i].entry
		if entry.LinkBroken || !safeSFTPName(entry.Name) {
			return
		}
		if w := site.view.detached; w != nil {
			w.openEntry(local, i)
			return
		}
		// 无服务器的本机目录同样支持双击文件或按回车预览。
		location := joinSFTPPath(true, folder.path, entry.Name)
		if entry.IsDir() {
			state.navigateLocalDirectory(site.view, location)
		} else {
			state.openFileWindow(site.view, location, true)
		}
	}
	// 表头和文件行位于同一容器，左侧树的宽度只从文件列中扣除一次。
	layout := ui.Column(c).Grow(1).MinWidth(0).MinHeight(0)
	showTree := owner != nil && owner.directoryTree[sideIndex(local)].enabled
	if showTree {
		layout.Gap(directoryTreeGap).DrawOver(func(d *ui.DrawContext) { owner.drawDirectoryTreeDocks(d, local, displaySide) })
		if treeWidth > 0 {
			layout.Row()
		}
	}
	layout.Children(func() {
		if showTree {
			s.tree = owner.declareDirectoryTreePane(c, sideIndex(local), displaySide, bar, treeWidth, max(0, width-16))
			s.treeSet = s.tree.Valid()
		}
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).
			HitWith(background, state.messages.SFTPFiles, gfx.HitOptions{Role: gfx.RoleGroup}).Children(files)
	})
}

// declareSFTPPaneFileRow 用同一文件图标、元数据列、选区与焦点样式绘制两种入口的文件行。
func (state *State) declareSFTPPaneFileRow(row ui.ListRow, view *sftpView, folder *sftpFolder, local bool, paneWidth, rowWidth float32, columns sftpColumnMetrics) {
	// 虚拟列表按当前目录的行号读取条目，目录切换后丢弃过期行号。
	if row.Index < 0 || row.Index >= len(folder.rows) {
		return
	}
	entry := &folder.rows[row.Index]
	c := row.C
	pal := state.pal
	background := state.sftpFileRowColor(row)
	// The name says what the mode says about the file; a broken link says
	// something more urgent than either tone.
	color := state.sftpEntryNameColor(entry.entry.Mode)
	if entry.entry.LinkBroken {
		color = pal.danger
	}
	if state.sftpCutRow(folder, entry.entry) {
		color = pal.muted
	}
	tint := gfx.Color{Alpha: 1}
	if entry.mono {
		tint = pal.muted
	}
	box := row.Element.Height(sftpRowHeight).Shrink(0).Width(rowWidth).Gap(8).PadX(8).Items(ui.Center).Background(background)
	if row.Focused() {
		box = box.Border(1, pal.focus)
	}
	box.Children(func() {
		state.declareSFTPRowIcon(c, entry, tint)
		if !state.declareSFTPRename(c, view, row.ID, entry.entry, local) {
			name := ui.Text(c, entry.filenameLabel()).Color(color).Ellipsis().Grow(1)
			// The row spends its padding, the icon and the gaps before the name text;
			// a name wider than what is left is the one the tooltip is for.
			available := columns[sftpColumnName] - sftpColumnIconWidth - sftpColumnNameGap
			if available > 0 && c.Canvas().TextWidth(entry.filenameLabel(), metrics.FontSizeM) > available {
				name = name.HitWith(row.ID, entry.filenameLabel(), gfx.HitOptions{Hint: entry.filenameLabel(), SkipFocus: true})
			}
		}
		for _, column := range state.sftpColumns.entries[1:] {
			if !column.Enabled {
				continue
			}
			state.declareSFTPMetadataCell(c, entry, column.Key, columns[column.Key], paneWidth < 420, false)
		}
	})
}

// sftpPaneDateWidth is the modification-time column for a list that has only one fixed
// column. It keeps the room-based default as a floor and follows the measured
// date, so a larger interface text size cannot cut the time off.
func (state *State) sftpPaneDateWidth(width float32) float32 {
	base, content := float32(118), state.sftpColumnModifiedText
	if width < 420 {
		base, content = 76, state.sftpColumnShortText
	}
	if content > 0 {
		base = max(base, content+sftpColumnNameGap)
	}
	return base
}

// windowMenuRows is the file list's right-click menu as page menu rows. The
// actions keep the identities the window's click handler dispatches.
func (w *sftpWindow) windowMenuRows() menuRows {
	rows := w.owner.sftpMenuRows(&w.session, w.view)
	for i := range rows.entries[:rows.count] {
		entry := &rows.entries[i]
		if entry.separator {
			continue
		}
		item := &entry.item
		action := item.ID
		if mapped, ok := sftpMenuAction(action); ok {
			action = mapped
		}
		if action == hitSFTPCopyName {
			item.ID = hitSFTPWindowMenuCopyName
			continue
		}
		if action == hitSFTPCopyPath {
			item.ID = hitSFTPWindowMenuCopy
			continue
		}
		if index := sftpWindowActionIndex(action); index >= 0 {
			item.ID = sftpWindowMenuActions.At(index)
			if action == hitSFTPReveal || action == hitSFTPOpenFolder {
				item.Disabled = item.Disabled || w.browse.pending != nil || w.pendingLocal != "" || w.activeLocal && w.view.localBusy || w.owner.revealBusy
			} else if action != hitSFTPProperties {
				item.Disabled = w.browse.pending != nil || w.pendingLocal != "" || w.activeLocal && w.view.localBusy || !w.activeLocal && (!w.connected() || w.view.busy)
			}
		}
	}
	return rows
}

// declarePlacesMenu declares the places menu at the directory star of the side
// that opened it.
func (w *sftpWindow) declarePlacesMenu(c ui.C) {
	if !w.view.bookmarksOpen {
		return
	}
	s := &w.ui.panes[sideIndex(w.view.local)]
	if !s.starBox.Valid() {
		return
	}
	w.placeBrowser().declareDirectoryPlaces(c, s.starBox)
}

// declareWindowMenu declares the file list's right-click menu, open at the point
// the press named.
func (w *sftpWindow) declareWindowMenu(c ui.C) {
	if !w.ui.menuOpen {
		return
	}
	rows := w.windowMenuRows()
	w.owner.declareRowsMenu(c, &w.ui.menuOpen, w.ui.menuAt, hitSFTPWindowMenuDismiss, &rows, func(id gfx.ID) { w.clickFileMenuAction(id) })
}

func (w *sftpWindow) paintDrag(canvas *gfx.Canvas) {
	local, target, row, valid := w.dropTarget(w.drag.at.X, w.drag.at.Y, w.drag.fromLocal)
	if valid {
		bounds := w.ui.list[sideIndex(local)]
		if row >= 0 {
			bounds.Y += float32(row)*sftpRowHeight - w.ui.offset[sideIndex(local)]
			bounds.Height = sftpRowHeight
		}
		canvas.Clip(w.ui.list[sideIndex(local)])
		defer canvas.Unclip()
		label, glyph := w.owner.messages.SFTPWindow.DropDownloadHint, uint8(iconDownload)
		if w.drag.fromLocal {
			label, glyph = w.owner.messages.SFTPWindow.DropUploadHint, iconSFTPUpload
		}
		w.owner.paintSFTPTransferDrop(canvas, bounds, label, target, glyph)
		return
	}
	move := w.sameSideMoveTarget(w.drag.at.X, w.drag.at.Y)
	switch move.kind {
	case sftpMoveTargetRow, sftpMoveTargetTree:
		canvas.Clip(move.clip)
		w.owner.paintSFTPTransferDrop(canvas, move.rect, w.owner.messages.SFTPWindow.DropMoveHint, move.dir, iconFolderOpen)
		canvas.Unclip()
	case sftpMoveTargetCrumb:
		paintSFTPBreadcrumbDropHighlight(canvas, move.rect, w.pal)
	}
	if !w.drag.outside && len(w.drag.entries) > 0 {
		paintSFTPDragBadge(canvas, w.drag.at, w.drag.entries, w.pal)
	}
}

// paintForeignDrag paints the pane another window's file drag would land in.
func (w *sftpWindow) paintForeignDrag(canvas *gfx.Canvas) {
	side := sideIndex(w.foreign.local)
	if w.ui.list[side].Width <= 0 {
		return
	}
	bounds := w.ui.list[side]
	if w.foreign.row >= 0 {
		bounds.Y += float32(w.foreign.row)*sftpRowHeight - w.ui.offset[side]
		bounds.Height = sftpRowHeight
	}
	label, glyph := w.owner.messages.SFTPWindow.DropUploadHint, uint8(iconSFTPUpload)
	switch {
	case !w.foreign.fromLocal && w.foreign.local:
		label, glyph = w.owner.messages.SFTPWindow.DropDownloadHint, iconDownload
	case !w.foreign.fromLocal && !w.foreign.local:
		label, glyph = w.owner.messages.SFTPWindow.DropCopyHint, iconCopy
	}
	canvas.Clip(w.ui.list[side])
	defer canvas.Unclip()
	w.owner.paintSFTPTransferDrop(canvas, bounds, label, w.foreign.target, glyph)
}
