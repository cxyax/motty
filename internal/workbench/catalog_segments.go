package workbench

import (
	"time"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

const (
	catalogSegmentPadding = 2
	catalogSegmentBorder  = 1
	catalogSegmentInset   = catalogSegmentPadding + catalogSegmentBorder
)

// declareCatalogSegments 为主机和工作区目录绘制同一款分段器，并用独立标识记录各自的滑块位置。
func (state *State) declareCatalogSegments(c ui.C, width float32, options []components.SegmentOption, active int, indicator gfx.ID, choose func(int)) ui.Box {
	pal := state.pal
	return ui.Row(c).Width(max(0, width)).Shrink(0).Height(32).Pad(catalogSegmentPadding).Radius(radius.control).Border(catalogSegmentBorder, pal.line).
		Background(pal.surfaceSoft).Draw(func(d *ui.DrawContext) {
		// 滑块在等宽命中区之间平移，选项文字和键盘焦点保持在原位。
		position := d.Canvas.Animate(indicator, 0, float32(active), gfx.Motion{Duration: 180 * time.Millisecond, Easing: gfx.EaseOut})
		inner := d.Rect.Inset(gfx.All(catalogSegmentInset))
		inner.Width /= float32(len(options))
		inner.X += position * inner.Width
		d.Canvas.RoundedBorder(inner, radius.item, 1, pal.line, pal.surface)
	}).Children(func() {
		for index, option := range options {
			selected := index == active
			button := ui.ButtonBase(c.KeyInt(index), option.Label).Grow(1).Basis(0).MinWidth(0).FillHeight().Center().
				Radius(radius.item).Focus(ui.Look{}.Ring(1.5, pal.focus)).
				HitWith(option.ID, option.Label, gfx.HitOptions{Role: gfx.RoleRadio, Checked: selected, Selected: selected, SkipTab: !selected, Cursor: gfx.PointerCursorHand})
			button.Children(func() { ui.Text(c, option.Label).Weight(gfx.WeightMedium).Ellipsis() })
			if button.Clicked() {
				c.After(func() { choose(index) })
			}
		}
	})
}

// hostCatalogProtocols 沿用主机编辑器的连接类型顺序，末项 WSL 本机环境归入“全部”。
var hostCatalogProtocols = hostConnectionChoices[:len(hostConnectionChoices)-1]

var hostProtocolSegments = tree.Feature("host-protocol-filter")
var hostProtocolIndicator = tree.ID(hostProtocolSegments, "indicator")

// hostProtocolOptions 将当前语言的协议标签和选中位置用于鼠标、键盘与辅助功能。
func (state *State) hostProtocolOptions() ([len(hostConnectionChoices)]components.SegmentOption, int) {
	var options [len(hostConnectionChoices)]components.SegmentOption
	options[0] = components.SegmentOption{ID: hostProtocolSegments.At(0), Label: state.messages.HostFilterAll}
	active := 0
	// 第一项代表所有协议，其余稳定索引对应已保存主机的实际连接类型。
	for i, kind := range hostCatalogProtocols {
		options[i+1] = components.SegmentOption{ID: hostProtocolSegments.At(i + 1), Label: state.hostConnectionChoiceLabel(kind)}
		if state.hostProtocolFilter != nil && *state.hostProtocolFilter == kind {
			active = i + 1
		}
	}
	return options, active
}

// chooseHostProtocolSegment 将分段序号转换为目录条件，交给目录统一更新可见行和选区。
func (state *State) chooseHostProtocolSegment(index int) {
	// “全部”使用空条件，与普通 SSH 的枚举零值区分。
	if index == 0 {
		state.setHostProtocolFilter(nil)
	} else if index > 0 && index <= len(hostCatalogProtocols) {
		state.setHostProtocolFilter(&hostCatalogProtocols[index-1])
	}
}

// hostProtocolSegmentKey 按分段器键盘约定移动焦点，同时切换可见主机。
func (state *State) hostProtocolSegmentKey(event gfx.KeyEvent) (gfx.EventResult, bool) {
	if event.Release || event.Modifiers != 0 || event.Target.Scope() != hostProtocolSegments {
		return gfx.EventResult{}, false
	}
	// 方向键与 Home、End 共用原生分段器的导航规则。
	options, _ := state.hostProtocolOptions()
	next, ok := components.SegmentedControlKeyDown(event.Target, options[:], components.DirectionLTR, event.Key)
	if !ok {
		return gfx.EventResult{}, false
	}
	state.chooseHostProtocolSegment(item(next))
	return gfx.EventResult{Handled: true, Repaint: true, Focus: next, FocusVisible: true}, true
}
