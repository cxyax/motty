package workbench

import (
	"fmt"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// customSchemeColors 是用户方案在配置中的颜色值，槽位依次为前景、背景、光标与 ANSI 0～15。
type customSchemeColors [19][3]uint8

// customSchemeEditor 在保存前独立编辑一种外观的 19 个颜色槽。
type customSchemeEditor struct {
	// look 固定打开编辑器时对应的外观。
	look appearance
	// colors 保存色块和预览共用的临时颜色。
	colors customSchemeColors
	// selected 指向当前可通过色盘或十六进制输入编辑的色块。
	selected int
	// picker 保存颜色面板的交互状态。
	picker ui.ColorPickerState
	// value 接收颜色面板确认的当前色值。
	value gfx.Color
	// issue 向用户显示保存失败的原因，保留草稿供重试。
	issue string
}

// customSchemeID 按外观生成固定标识，供设置和工具栏重新选用已保存的自定义方案。
func customSchemeID(look appearance) string {
	// 自定义槽使用独立前缀，避免与文件导入及社区预设同名。
	return "custom:" + look.String()
}

// customScheme 将保存的调色板转换为终端、方案卡片和工具栏共用的方案。
func (state *State) customScheme(look appearance) *colorScheme {
	colors := state.customSchemes[look]
	m := state.messages.Tools
	name := m.SchemeDark
	if look == appearanceLight {
		name = m.SchemeLight
	}
	scheme := &colorScheme{id: customSchemeID(look), name: m.SchemeCustom + " · " + name,
		foreground: colors[0], background: colors[1], cursor: colors[2]}
	// ANSI 索引遵从终端顺序，普通色与亮色各占八个槽位。
	copy(scheme.ansi[:], colors[3:])
	return scheme
}

// currentSchemeColors 复制当前终端正在使用的颜色，允许从任何内置或导入方案开始修改。
func (state *State) currentSchemeColors() customSchemeColors {
	pal := &state.termPal
	colors := customSchemeColors{rgb8(pal.termFG), rgb8(pal.terminal), rgb8(pal.cursor)}
	// 只复制颜色值，后续编辑保持预设可重复使用。
	copy(colors[3:], pal.ansi[:])
	return colors
}

// openCustomSchemeEditor 优先恢复当前外观保存的方案，首次创建时复制正在使用的方案。
func (state *State) openCustomSchemeEditor() {
	if current := state.customSchemeEditor; current != nil && current.look == state.appearance {
		return
	}
	edit := &customSchemeEditor{look: state.appearance, colors: state.currentSchemeColors()}
	if saved := state.customSchemes[edit.look]; saved != nil {
		edit.colors = *saved
	}
	// 每次打开创建临时副本，取消不会改变终端。
	state.customSchemeEditor = edit
}

// declareCustomSchemeEditor 将前景、背景、光标和 ANSI 色块接到同一拾色器与终端样例。
func (state *State) declareCustomSchemeEditor(c ui.C, edit *customSchemeEditor) {
	m, tools := state.messages, state.messages.Tools
	slotLabel := func(i int) string {
		if i < 3 {
			return [...]string{tools.SchemeForeground, tools.SchemeBackground, tools.SchemeCursor}[i]
		}
		return fmt.Sprintf("ANSI %d", i-3)
	}
	color := func(i int) gfx.Color {
		v := edit.colors[i]
		return gfx.RGB(v[0], v[1], v[2])
	}
	if edit.picker.Applied() && edit.value.Alpha > 0 {
		edit.colors[edit.selected] = rgb8(edit.value)
	}
	if !edit.picker.Open() {
		edit.value = color(edit.selected)
	}
	ui.Column(c).FillWidth().Gap(8).MarginTop(12).Children(func() {
		ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
			ui.Text(c, tools.SchemeCustom).Bold().Grow(1)
			if ui.Button(c, tools.SchemeFromCurrent).Small().Ghost().Clicked() {
				edit.colors, edit.picker = state.currentSchemeColors(), ui.ColorPickerState{}
			}
		})
		// 色块按终端索引排列；窄窗口中网格自动换行。
		ui.Grid(c, 52).FillWidth().Gap(4).Children(func() {
			for i := range edit.colors {
				label := slotLabel(i)
				ui.Column(c.KeyInt(i)).Items(ui.Center).Gap(2).Children(func() {
					if ui.ColorSwatch(c, color(i), i == edit.selected, label).Size(28, 28).Tooltip(label).Clicked() {
						edit.selected, edit.picker, edit.value = i, ui.ColorPickerState{}, color(i)
					}
					ui.Text(c, label).FontSize(metrics.FontSizeS).Ellipsis()
				})
			}
		})
		ui.Row(c).Gap(8).Items(ui.Center).Children(func() {
			label := slotLabel(edit.selected)
			ui.Text(c, label)
			ui.ColorPicker(c, &edit.picker, &edit.value, label).Size(34, 30).PanelLabels(components.ColorPickerLabels{
				Color: label, Saturation: m.ColorPickerSV, Hue: m.ColorPickerHue, Hex: m.FieldColorCustom,
				Cancel: m.Cancel, Apply: m.ColorPickerApply,
			})
			ui.Text(c, fmt.Sprintf("#%02X%02X%02X", edit.colors[edit.selected][0], edit.colors[edit.selected][1], edit.colors[edit.selected][2])).Mono()
		})
		ui.Row(c).FillWidth().MinHeight(42).PadX(12).Gap(7).Items(ui.Center).Radius(radius.item).Background(color(1)).Children(func() {
			ui.Text(c, "$").Mono().Color(color(0))
			ui.Text(c, "ls").Mono().Color(color(5))
			ui.Text(c, "--color").Mono().Color(color(9))
			ui.Text(c, "~/").Mono().Color(color(7))
			ui.Slot(c).Size(8, 15).Background(color(2))
		})
		if edit.issue != "" {
			ui.Paragraph(c, edit.issue, 2).Color(state.pal.danger)
		}
		ui.Row(c).FillWidth().Justify(ui.End).Gap(6).Children(func() {
			if ui.Button(c, m.Cancel).Small().Ghost().Clicked() {
				c.After(func() { state.customSchemeEditor = nil })
			}
			if ui.Button(c, m.ColorPickerApply).Small().Clicked() {
				c.After(func() { state.saveCustomScheme(edit) })
			}
		})
	})
}

// saveCustomScheme 一次保存调色板和所选方案，失败时保留编辑草稿。
func (state *State) saveCustomScheme(edit *customSchemeEditor) {
	if state.customSchemeEditor != edit || state.appearance != edit.look {
		return
	}
	previous, selected := state.customSchemes[edit.look], state.terminalSchemes[edit.look]
	colors := edit.colors
	state.customSchemes[edit.look], state.terminalSchemes[edit.look] = &colors, customSchemeID(edit.look)
	if err := state.saveWithResult(); err != nil {
		// 冲突恢复可能已载入另一窗口的配置，仅回退本次仍持有的值。
		if state.customSchemes[edit.look] == &colors {
			state.customSchemes[edit.look], state.terminalSchemes[edit.look] = previous, selected
		}
		edit.issue = err.Error()
		return
	}
	state.customSchemeEditor = nil
	state.rebuildTerminalLook()
}
