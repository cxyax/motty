package workbench

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	layoutcore "openterm/internal/workspace"
)

var (
	hitOverviewGround  = tree.ID(workspaceHeaderHits, "rdp-preview-area")
	hitOverviewCommand = tree.ID(workspaceHeaderHits, "rdp-command-editor")
)

// overviewSelection 记录总览卡片上的本地选择手势，整个拖动期间都不向远端发送指针。
type overviewSelection struct {
	// workspace 固定手势所属的工作区，防止换页后误用旧坐标。
	workspace layoutcore.WorkspaceID
	// source 是起点所在的会话，空白区域对应零。
	source uint32
	// start 是按下时的窗口坐标。
	start gfx.Point
	// current 是拖动时最新的窗口坐标。
	current gfx.Point
	// dragging 区分框选和单击。
	dragging bool
	// additive 表示保留框选范围以外的原选区。
	additive bool
}

// bounds 返回四个拖选方向共用的窗口坐标矩形。
func (selection overviewSelection) bounds() gfx.Rect {
	a, b := selection.start, selection.current
	return gfx.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), Width: max(a.X, b.X) - min(a.X, b.X), Height: max(a.Y, b.Y) - min(a.Y, b.Y)}
}

// rdpPreviewVisible 表示当前展示工作区的小窗总览，普通远程控制标签仍归桌面输入层管理。
func (state *State) rdpPreviewVisible() bool {
	if state.activeSection != sectionTerminal {
		return false
	}
	id := state.deck.ActiveWorkspace()
	return state.workspaceManaged(id) && state.workspaceModeOf(id) == workspaceRDP
}

// declareOverviewPicture 在总览和广播弹窗中共享活跃会话的同一帧，并记录可用于同步点击的画面边界。
func (state *State) declareOverviewPicture(c ui.C, s *Session, height float32, main bool) {
	ui.Slot(c).FillWidth().Height(height).Background(state.termPal.terminal).Draw(func(d *ui.DrawContext) {
		v := s.desk
		if v == nil || v.width <= 0 || v.height <= 0 {
			return
		}
		// 黑边仅用于等比缩放，不参与远端坐标换算。
		scale := min(d.Rect.Width/float32(v.width), d.Rect.Height/float32(v.height))
		w, h := float32(v.width)*scale, float32(v.height)*scale
		picture := gfx.Rect{X: d.Rect.X + (d.Rect.Width-w)/2, Y: d.Rect.Y + (d.Rect.Height-h)/2, Width: w, Height: h}
		if main {
			v.overviewPicture = picture
		}
		v.surface.Draw(d.Canvas, picture)
	})
}

// declareOverviewBoard 显示工作区已有布局内的只读实时小窗；每台机器的连接和画面归原会话所有。
func (state *State) declareOverviewBoard(c ui.C, frame gfx.Rect) {
	o, m := &state.desktopOverview, state.messages
	sessions := state.overviewSessions()
	count := 0
	for _, s := range sessions {
		if s.desk != nil && !s.desk.ended && s.desk.overviewTarget {
			count++
		}
	}
	spec := state.workspaceLayoutSpec(state.deck.ActiveWorkspace())
	cells := workspaceLayoutCells(len(sessions), spec)
	hint := m.OverviewPreviewHint
	if o.clickWorkspace == state.deck.ActiveWorkspace() {
		hint = m.OverviewClickHint
	}
	ui.Column(c).Absolute().Left(frame.X).Top(frame.Y).Size(frame.Width, frame.Height).Clip().Background(state.pal.workspace).Children(func() {
		ui.Row(c).FillWidth().Height(34).PadX(12).Gap(10).Items(ui.Center).Children(func() {
			ui.Text(c, hint).FontSize(metrics.FontSizeS).Color(state.pal.muted).Grow(1).MinWidth(0).Ellipsis()
			ui.Text(c, fmt.Sprintf(m.OverviewTargets, count)).FontSize(metrics.FontSizeS).Color(state.pal.text).Shrink(0)
		})
		// 按布局保留主栏/分栏比例，只有一台设备时也维持缩略图尺寸。
		width := max(float32(1), frame.Width-22)
		widest := float32(0)
		for _, cell := range cells {
			widest = max(widest, cell.Width)
		}
		if widest > 0 {
			width = min(width, 390/widest)
		}
		height := float32(1)
		for _, cell := range cells {
			cardWidth := min(float32(380), width*cell.Width-10)
			height = max(height, (cardWidth*9/16+43)/cell.Height)
		}
		ui.Scroll(c).Grow(1).FillWidth().Scrollbars().Label(m.DesktopOverview).Children(func() {
			ui.Stack(c).FillWidth().Height(max(height, frame.Height-34)).HitWith(hitOverviewGround, m.DesktopOverview, gfx.HitOptions{SkipFocus: true}).Children(func() {
				for index, cell := range cells {
					s := sessions[index]
					w := max(float32(1), min(float32(380), width*cell.Width-10))
					ink := state.pal.line
					live := s.desk != nil && !s.desk.ended
					selected := live && s.desk.overviewTarget
					if selected {
						ink = state.pal.accent
					}
					status, color := state.sessionStatus(s)
					key := c.KeyInt(int(s.ID))
					card := ui.Column(key).Absolute().Left(10+width*cell.X).Top(4+height*cell.Y).Size(w, w*9/16+31).
						Radius(radius.control).Border(1, ink).Clip().Background(state.pal.surface).
						HitWith(overviewPictures.At(int(s.ID)), s.Title, gfx.HitOptions{Role: gfx.RoleButton, Selected: selected, Description: hint, Cursor: gfx.PointerCursorHand}).
						Draw(func(d *ui.DrawContext) {
							if v := s.desk; v != nil {
								v.overviewCard = d.Rect
							}
						})
					card.Children(func() {
						ui.Row(key).FillWidth().Height(28).PadX(7).Items(ui.Center).Gap(6).Children(func() {
							icon, glyphColor := uint8(iconDesktop), state.pal.muted
							if selected {
								icon, glyphColor = iconCircleCheck, state.pal.accent
							}
							ui.Icon(key, lucideIcons[icon]).Size(15, 15).Color(glyphColor)
							ui.Text(key, s.Title).Grow(1).MinWidth(0).Ellipsis()
							ui.Text(key, status).FontSize(metrics.FontSizeS).Color(color)
						})
						state.declareOverviewPicture(key, s, w*9/16, true)
					})
				}
			})
		})
	})
}

// overviewPointer 将单击、双击和框选分别路由至选择、控制标签与广播收件人。
func (state *State) overviewPointer(event gfx.PointerEvent) bool {
	o := &state.desktopOverview
	if !state.rdpPreviewVisible() || state.modal != modalNone || state.workspaceHeaderMenu != workspaceHeaderMenuNone {
		o.selection = overviewSelection{}
		return false
	}
	workspace := state.deck.ActiveWorkspace()
	id, card := event.Target.In(overviewPictures)
	at := gfx.Point{X: event.X, Y: event.Y}
	selection := &o.selection
	switch event.Kind {
	case gfx.PointerDown:
		if event.Button != gfx.PointerButtonPrimary || (!card && event.Target != hitOverviewGround) {
			return false
		}
		*selection = overviewSelection{workspace: workspace, start: at, current: at, additive: event.Modifiers&(gfx.ModifierControl|gfx.ModifierMeta|gfx.ModifierShift) != 0}
		if card {
			selection.source = uint32(id)
		}
	case gfx.PointerMove, gfx.PointerUp:
		if selection.workspace != workspace {
			return false
		}
		selection.current = at
		dx, dy := at.X-selection.start.X, at.Y-selection.start.Y
		selection.dragging = selection.dragging || dx*dx+dy*dy >= tabDragThreshold*tabDragThreshold
		if event.Kind == gfx.PointerUp {
			gesture := *selection
			*selection = overviewSelection{}
			state.finishOverviewSelection(gesture, event.DoubleClick())
		}
	case gfx.PointerExit:
		*selection = overviewSelection{}
		return false
	default:
		return false
	}
	return true
}

// finishOverviewSelection 在鼠标释放后才打开标签或提交一次同步点击，避免双击的尾部事件进入远端。
func (state *State) finishOverviewSelection(gesture overviewSelection, twice bool) {
	o := &state.desktopOverview
	syncClick := o.clickWorkspace == gesture.workspace
	o.clickWorkspace = 0
	s, ok := state.sessionByIDPointer(gesture.source)
	if !gesture.dragging && ok {
		if twice && !syncClick {
			// 撤回组成双击的第一次单击，把广播选择与打开桌面分开。
			if s.desk != nil && o.lastToggle == s.desk {
				s.desk.overviewTarget = !s.desk.overviewTarget
			}
			o.lastToggle = nil
			state.openDesktopControlTab(s.ID)
			return
		}
		if v := s.desk; v != nil && !v.ended {
			if syncClick {
				r, p := v.overviewPicture, gesture.current
				if v.overviewTarget && pointInRect(p.X, p.Y, r) && r.Width > 0 && r.Height > 0 {
					state.sendOverviewInput(overviewClick, "", gfx.Point{X: (p.X - r.X) / r.Width, Y: (p.Y - r.Y) / r.Height})
				}
				return
			}
			v.overviewTarget = !v.overviewTarget
			o.lastToggle = v
		}
		return
	}
	// 框选仅取预览滚动区域内当前可见的卡片，修饰键允许追加选择。
	frame := state.workspacePixelBounds(state.viewport)
	frame.Y += 34
	frame.Height = max(0, frame.Height-34)
	area := intersectRect(gesture.bounds(), frame)
	for _, s := range state.overviewSessions() {
		if v := s.desk; v != nil && !v.ended {
			hit := intersectRect(area, v.overviewCard)
			v.overviewTarget = gesture.additive && v.overviewTarget || gesture.dragging && hit.Width > 0 && hit.Height > 0
		}
	}
}

// overviewPreviewKey 允许通过键盘选择有焦点的预览卡或进入该机器的控制标签。
func (state *State) overviewPreviewKey(event gfx.KeyEvent) gfx.EventResult {
	id, card := event.Target.In(overviewPictures)
	if !card || event.Release || event.Modifiers != 0 || state.modal != modalNone || !state.rdpPreviewVisible() {
		return gfx.EventResult{}
	}
	s, ok := state.sessionByIDPointer(uint32(id))
	if !ok {
		return gfx.EventResult{}
	}
	// 空格只更改选区，Enter 与双击共用控制标签打开逻辑。
	switch event.Key {
	case gfx.KeySpace:
		if !event.Repeat && s.desk != nil && !s.desk.ended {
			state.desktopOverview.clickWorkspace = 0
			s.desk.overviewTarget = !s.desk.overviewTarget
		}
	case gfx.KeyEnter:
		if !event.Repeat {
			state.openDesktopControlTab(s.ID)
		}
	default:
		return gfx.EventResult{}
	}
	return gfx.EventResult{Handled: true, Repaint: true}
}
