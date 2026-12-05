// OpenTerm 对此文件作了修改。

package workbench

import (
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"

	"openterm/internal/workbench/icons"
)

var iconColorPickerHits = tree.Feature("icon-color-picker")

var (
	hitSettingsIconColorChoose = tree.ID(settingsHits, "settings-icon-color-choose")
	hitSettingsIconColors      = tree.Sub(iconColorPickerHits, tree.Name("color"))
	hitIconColorCustom         = tree.ID(iconColorPickerHits, "custom")
	hitIconColorEdit           = tree.ID(iconColorPickerHits, "edit-custom")
	hitIconColorDismiss        = tree.ID(iconColorPickerHits, "dismiss")
	hitIconColorClose          = tree.ID(iconColorPickerHits, "close")
	hitIconColorCancel         = tree.ID(iconColorPickerHits, "cancel")
	hitIconColorConfirm        = tree.ID(iconColorPickerHits, "confirm")
)

func (state *State) paintIconColorSetting(page *settingsPage) {
	m := state.messages
	page.valueActionRow(m.SettingsIconColor, m.SettingsIconColorDescription, state.iconColorLabel(state.iconColor), false,
		components.ButtonAction{ID: hitSettingsIconColorChoose, Label: m.Tools.FontChoose, Variant: components.ButtonOutline})
}

func (state *State) openIconColorPicker() {
	state.iconColorChoice = state.iconColor
	// 重新打开时丢弃上次未确认的修改，从已保存的自定义颜色继续编辑。
	state.iconColorDraft = state.lastCustomIconColor.customRGB()
	if state.iconColor.isCustom() {
		state.iconColorDraft = state.iconColor.customRGB()
	}
	state.iconColorPicker = ui.ColorPickerState{}
	state.modal = modalIconColorPicker
}

func (state *State) confirmIconColor() {
	choice := state.iconColorChoice
	state.closeModal()
	if state.setIconColor(choice) {
		state.save()
	}
}

func (state *State) clickIconColorPicker(id gfx.ID) {
	switch id {
	case hitIconColorDismiss, hitIconColorClose, hitIconColorCancel:
		state.closeModal()
	case hitIconColorConfirm:
		state.confirmIconColor()
	}
}

func (state *State) declareIconColorPicker(c ui.C) {
	m := state.messages
	// 色盘在上一帧提交，先更新草稿，让模板与自定义预览在同一帧显示正确的选中状态。
	if state.iconColorPicker.Applied() {
		if state.iconColorDraft.Alpha == 0 {
			state.iconColorChoice = iconBlue
			state.iconColorDraft = state.lastCustomIconColor.customRGB()
		} else {
			state.iconColorChoice = customIconColor(state.iconColorDraft)
		}
	}
	const width, bodyHeight = float32(560), float32(292)
	layout := dialogContentRect(c.Canvas(), *c.Theme(), dialogViewport(c), width, m.SettingsIconColorDescription, bodyHeight)
	initial := hitIconColorCustom
	if !state.iconColorChoice.isCustom() {
		initial = hitSettingsIconColors.At(int(state.iconColorChoice))
	}
	dialog := ui.Dialog(c, ui.DialogSpec{
		Title: m.SettingsIconColor, Description: m.SettingsIconColorDescription, Width: width, Height: layout.Content.Height, Layer: dialogLayer,
		Scope: dialogScope, DismissID: hitIconColorDismiss, CloseID: hitIconColorClose,
		InitialFocusID: initial,
	})
	dialog.Body(func() {
		content := func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				state.declareIconColorChoices(c, max(88, (layout.Body.Width-20)/3))
				state.declareCustomIconColor(c)
			})
		}
		// 短窗口中仅滚动选项区，保留底部的确定和取消按钮。
		if layout.Body.Height < bodyHeight || layout.Body.Width < 284 {
			ui.Scroll(c).Fill().Scrollbars().Children(content)
		} else {
			content()
		}
	})
	dialog.Footer(func() {
		state.dialogActionFooter(c,
			components.ButtonAction{ID: hitIconColorCancel, Label: m.Cancel, Variant: components.ButtonSecondary},
			components.ButtonAction{ID: hitIconColorConfirm, Label: m.ColorPickerApply, Variant: components.ButtonDefault},
		)
	})
}

func (state *State) declareIconColorChoices(c ui.C, cellWidth float32) {
	pal := state.pal
	ui.Grid(c, cellWidth).FillWidth().Gap(10).Children(func() {
		for color := range iconColorCount {
			label := state.iconColorLabel(color)
			selected := state.iconColorChoice == color
			tabStop := selected || (state.iconColorChoice.isCustom() && color == iconBlue)
			border, fill, borderWidth := pal.line, pal.workspace, float32(1)
			if selected {
				border, fill, borderWidth = pal.text, pal.surfaceSoft, 2
			}
			card := ui.Column(c).Height(110).PadY(10).Gap(8).Items(ui.Center).Justify(ui.Center).
				Background(fill).Radius(radius.control).Border(borderWidth, border).
				Hover(ui.Look{}.Background(pal.surfaceSoft)).Pressed(ui.Look{}.Background(pal.surfaceHot)).
				Focus(ui.Look{}.Ring(2, pal.focus)).
				HitWith(hitSettingsIconColors.At(int(color)), label, gfx.HitOptions{
					Role: gfx.RoleRadio, Checked: selected, Selected: selected, SkipTab: !tabStop, Cursor: gfx.PointerCursorHand,
				})
			card.Children(func() {
				ui.Image(c, color.previewBitmap()).Size(64, 64).Shrink(0)
				ui.Text(c, label).FontSize(metrics.FontSizeS).Weight(gfx.WeightMedium).Color(pal.text).LineHeight(18).TextCenter()
				if selected {
					ui.Row(c).Absolute().Top(6).Right(6).Size(16, 16).Radius(8).Background(pal.text).Center().Children(func() {
						ui.Icon(c, lucideIcons[iconCheck]).Size(10, 10).Color(pal.workspace)
					})
				}
			})
			if card.Clicked() {
				state.iconColorChoice = color
			}
		}
	})
}

// declareCustomIconColor 将可复选的自定义 Logo 预览和色盘放在同一行，外层确定后才更新应用图标。
func (state *State) declareCustomIconColor(c ui.C) {
	m, pal := state.messages, state.pal
	// 色盘打开时预览当前编辑的颜色，关闭后预览已确定的草稿。
	shown := state.iconColorDraft
	if draft, open := state.iconColorPicker.Draft(); open {
		shown = draft
	}
	selected := state.iconColorChoice.isCustom()
	border, fill := pal.line, pal.workspace
	if selected {
		border, fill = pal.text, pal.surfaceSoft
	}
	ui.Row(c).FillWidth().Gap(10).Items(ui.Center).Children(func() {
		choice := ui.Row(c).Grow(1).Height(52).PadX(10).Gap(10).Items(ui.Center).
			Background(fill).Radius(radius.control).Border(1, border).
			Hover(ui.Look{}.Background(pal.surfaceSoft)).Focus(ui.Look{}.Ring(2, pal.focus)).
			HitWith(hitIconColorCustom, m.ColorPickerChoose, gfx.HitOptions{
				Role: gfx.RoleRadio, Checked: selected, Selected: selected, Cursor: gfx.PointerCursorHand,
			})
		choice.Children(func() {
			ui.Image(c, customIconColor(shown).previewBitmap()).Size(36, 36).Shrink(0)
			ui.Text(c, m.ColorPickerChoose).Grow(1).Ellipsis()
			ui.Text(c, interfaceColorHex(shown)).Mono().FontSize(metrics.FontSizeS).Color(pal.muted)
			if selected {
				ui.Icon(c, lucideIcons[iconCheck]).Size(14, 14).Color(pal.text)
			}
		})
		if choice.Clicked() {
			state.iconColorChoice = customIconColor(state.iconColorDraft)
		}
		ui.ColorPicker(c, &state.iconColorPicker, &state.iconColorDraft, m.FieldColorCustom, ui.WithID(hitIconColorEdit)).
			RoundTrigger().TriggerIcon(&icons.Pipette).Size(36, 36).
			PanelLabels(components.ColorPickerLabels{
				Color: m.ColorPickerChoose, Saturation: m.ColorPickerSV, Hue: m.ColorPickerHue, Hex: m.FieldColorCustom,
				Clear: m.ColorPickerClear, Cancel: m.Cancel, Apply: m.ColorPickerApply,
			})
	})
}

func (state *State) iconColorKey(event gfx.KeyEvent) (gfx.EventResult, bool) {
	if state.modal != modalIconColorPicker || event.Release || state.iconColorPicker.Open() {
		return gfx.EventResult{}, false
	}
	index, found := event.Target.In(hitSettingsIconColors)
	if event.Key == gfx.KeyEscape {
		state.closeModal()
		return gfx.EventResult{Handled: true, Repaint: true}, true
	}
	if event.Key == gfx.KeyEnter && (found || event.Target.IsZero()) {
		if !event.Repeat {
			state.confirmIconColor()
		}
		return gfx.EventResult{Handled: true, Repaint: true}, true
	}
	if !found || index < 0 || index >= int(iconColorCount) {
		return gfx.EventResult{}, false
	}
	var options [iconColorCount]components.RadioOption
	for color := range iconColorCount {
		options[color].ID = hitSettingsIconColors.At(int(color))
	}
	if next, handled := components.RadioGroupKeyDown(event.Target, options[:], components.DirectionLTR, event.Key); handled {
		return gfx.EventResult{Handled: true, Repaint: true, Focus: next, FocusVisible: true, Activate: next}, true
	}
	return gfx.EventResult{}, false
}
