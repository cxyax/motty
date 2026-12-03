package workbench

import (
	"fmt"
	"slices"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// declareInterfaceThemeSettings 将明暗模式、配色来源与当前模式的窗口配色集中在外观设置中。
func (state *State) declareInterfaceThemeSettings(page *settingsPage) {
	m, look := state.messages, state.appearance
	// 拾色器在上一帧绘制结束时提交。普通重绘也必须消费确认，随后才能同步色块。
	for role := range interfaceColorCount {
		if state.interfaceThemes.pickers[role].Applied() {
			state.setInterfaceColor(look, role, state.interfaceThemes.values[role])
			page.canvas().RequestFrame()
		}
	}
	page.group(m.InterfaceThemes.Title, func() {
		settingsChoiceRow(page, m.SettingsAppearance, "", &state.appearanceMode, settingsAppearanceChoices[:], state.settingsAppearanceLabel,
			func() { state.chooseAppearanceMode(state.appearanceMode); state.save() }, nil)
		hint := ""
		if state.appearanceFollowTerminal {
			hint = m.InterfaceThemes.FollowHint
		}
		page.toggleRow(m.SettingsAppearanceFollowTerminal, hint, state.appearanceFollowTerminal, hitSettingsAppearanceFollowTerminal)
		if !state.appearanceFollowTerminal {
			state.declareInterfacePresets(page.c)
		}
	})
	if state.appearanceFollowTerminal {
		return
	}
	// 每种颜色单独成组，顺序与窗口导航、主要操作和工作区背景对应。
	for _, role := range [...]interfaceColorRole{interfaceNavigation, interfaceAccent, interfaceBackground} {
		page.group("", func() { state.declareInterfaceColorRow(page.c.KeyInt(int(role)), role) })
	}
}

// declareInterfacePresets 展示当前明暗模式可用的窗口配色方案和整组恢复入口。
func (state *State) declareInterfacePresets(c ui.C) {
	m, pal, look := state.messages, state.pal, state.appearance
	labels, choice := m.InterfaceThemes, state.activeInterfaceTheme()
	mode := m.SettingsAppearanceDark
	if look == appearanceLight {
		mode = m.SettingsAppearanceLight
	}
	ui.Column(c).FillWidth().Gap(10).Pad(12).Children(func() {
		ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf(labels.ProfileHintFmt, mode)).Grow(1).FontSize(metrics.FontSizeS).Color(pal.muted)
			if choice != nil && ui.Button(c, labels.Restore).Small().Ghost().Clicked() {
				c.After(func() { state.saveInterfaceTheme(look, nil) })
			}
		})
		// 每张卡片使用同一套颜色源绘制导航、工作区与主色按钮，并随窗口宽度换行。
		ui.Grid(c, 112).FillWidth().Gap(8).Children(func() {
			for i, preset := range interfaceThemePresets {
				key := c.KeyInt(i)
				label := labels.Presets[i]
				selected := choice != nil && preset.id == choice.Preset
				border := pal.line
				if selected {
					border = pal.accent
				}
				card := ui.ButtonBase(key, label).Column().FillWidth().Pad(5).Gap(4).Radius(radius.control).
					Border(1, border).Background(pal.workspace).
					Hover(ui.Look{}.Background(pal.surfaceHot)).Focus(ui.Look{}.Ring(2, pal.focus))
				card.Children(func() {
					accent, nav, bg := preset.rgb(interfaceAccent), preset.rgb(interfaceNavigation), preset.rgb(interfaceBackground)
					if selected && choice.Colors != [interfaceColorCount]*[3]uint8{} {
						// 已选方案同时预览三个颜色槽的实时覆盖值。
						accent, nav, bg = pal.accent, pal.shell, pal.workspace
					}
					ui.Slot(key).FillWidth().Height(46).Draw(func(d *ui.DrawContext) {
						drawInterfaceThemePreview(d, accent, nav, bg)
					})
					ui.Row(key).FillWidth().Gap(4).Items(ui.Center).Children(func() {
						ui.Text(key, label).Grow(1).FontSize(metrics.FontSizeS).Ellipsis()
						if selected {
							ui.Icon(key, lucideIcons[iconCheck]).Size(13, 13).Color(pal.text)
						}
					})
				})
				if card.Clicked() && !selected {
					c.After(func() { state.saveInterfaceTheme(look, &interfaceThemeChoice{Preset: preset.id}) })
				}
			}
		})
		if state.interfaceThemes.saveError != "" {
			ui.Paragraph(c, fmt.Sprintf(m.StatusSaveFailedFmt, state.interfaceThemes.saveError), 2).Color(pal.danger)
		}
	})
}

// declareInterfaceColorRow 展示对应区域的快捷色、当前色值及支持十六进制输入的拾色器。
func (state *State) declareInterfaceColorRow(c ui.C, role interfaceColorRole) {
	m, pal, look := state.messages, state.pal, state.appearance
	label := m.InterfaceThemes.Colors[role]
	picker, target := &state.interfaceThemes.pickers[role], &state.interfaceThemes.values[role]
	current := [interfaceColorCount]gfx.Color{pal.accent, pal.shell, pal.workspace}[role]
	*target = current
	// 编辑时预览色值；打开、取消和关闭弹层都不会写入设置。
	shown := current
	if draft, open := picker.Draft(); open {
		shown = draft
	}
	quick := interfaceQuickColors(role)
	choice := state.activeInterfaceTheme()
	custom := choice != nil && choice.Colors[role] != nil
	pickerButton := func() {
		ui.Stack(c).Size(36, 36).Shrink(0).Children(func() {
			ui.ColorPicker(c, picker, target, label).RoundTrigger().Fill().NoColor(!custom || slices.Contains(quick, current)).
				PanelLabels(components.ColorPickerLabels{
					Color: label, Saturation: m.ColorPickerSV, Hue: m.ColorPickerHue, Hex: m.FieldColorCustom,
					Clear: m.ColorPickerClear, Cancel: m.Cancel, Apply: m.ColorPickerApply,
				})
			// 色轮只负责绘制，底层按钮继续提供点击、键盘焦点及无障碍名称。
			ui.Slot(c).Fill().Draw(drawInterfaceColorWheel)
		})
	}
	ui.Column(c).FillWidth().Gap(6).Pad(12).Children(func() {
		ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
			ui.Text(c, label).Bold()
			if custom && ui.Button(c, m.SettingsRestoreDefaults).Small().Ghost().Clicked() {
				c.After(func() { state.setInterfaceColor(look, role, gfx.Color{}) })
			}
			ui.Slot(c).Grow(1)
			ui.Text(c, interfaceColorHex(shown)).Mono().FontSize(metrics.FontSizeS).Color(pal.muted)
			if role == interfaceBackground {
				pickerButton()
			}
		})
		ui.Text(c, m.InterfaceThemes.ColorHints[role]).FontSize(metrics.FontSizeS).Color(pal.muted)
		if len(quick) > 0 {
			ui.Flow(c).FillWidth().Items(ui.Center).Gap(2).LineGap(2).Children(func() {
				for i, color := range quick {
					name := label + " " + interfaceColorHex(color)
					selected := current == color
					cell := ui.Row(c.KeyInt(i)).Size(36, 36).Shrink(0).Center()
					if selected {
						// 选中圈只绘制外沿，保持色块与未选中时相同的布局中心。
						cell.Draw(func(d *ui.DrawContext) {
							d.Canvas.RoundedOutline(d.Rect, d.Rect.Width/2, 2, pal.accent)
						})
					}
					cell.Children(func() {
						swatch := ui.ColorSwatch(c, color, selected, name).Size(28, 28).Flush().Tooltip(name)
						if swatch.Clicked() {
							c.After(func() { state.setInterfaceColor(look, role, color) })
						}
					})
				}
				pickerButton()
			})
		}
	})
}

// interfaceColorHex 生成颜色控件与辅助技术共用的十六进制色值。
func interfaceColorHex(color gfx.Color) string {
	return fmt.Sprintf("#%X", rgb8(color))
}

// drawInterfaceThemePreview 使用实际颜色绘制缩略窗口，让导航栏、背景与主要按钮可分别辨认。
func drawInterfaceThemePreview(d *ui.DrawContext, accent, nav, bg gfx.Color) {
	box := d.Rect
	edge := mixColor(bg, interfaceInk(bg, accent), .23)
	d.Canvas.RoundedBorder(box, 4, 1, edge, bg)
	// 为不同尺寸的卡片保留同样的栏宽和内容比例。
	side := gfx.Rect{X: box.X + 1, Y: box.Y + 1, Width: box.Width * .22, Height: max(0, box.Height-2)}
	d.Canvas.Rounded(side, 3, nav)
	panel := gfx.Rect{X: box.X + box.Width*.30, Y: box.Y + 7, Width: box.Width * .64, Height: box.Height - 14}
	d.Canvas.RoundedBorder(panel, 3, 1, edge, bg)
	button := gfx.Rect{X: panel.X + panel.Width*.55, Y: panel.Y + panel.Height*.57, Width: panel.Width * .35, Height: 5}
	d.Canvas.Rounded(button, 2, accent)
}
