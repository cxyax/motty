package workbench

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

// TestInterfaceThemeIndependentFromTerminal 验证窗口预设、终端跟随和持久化可以分别切换。
func TestInterfaceThemeIndependentFromTerminal(t *testing.T) {
	options := testOptions(t)
	state := newTestState(t, options)
	// 同一外观下启用深色界面预设，应保留已有终端的前景、背景及 ANSI 色表。
	state.setTerminalScheme(colorSchemes[1].id)
	before := state.termPal
	nav := [3]uint8{240, 245, 250}
	choice := &interfaceThemeChoice{Preset: "dark"}
	choice.Colors[interfaceNavigation] = &nav
	state.saveInterfaceTheme(appearanceDark, choice)
	if state.pal.workspace != gfx.RGB(20, 20, 20) || rgb8(state.pal.shell) != nav ||
		contrastRatio(nav, rgb8(state.chromeInk(gfx.Color{}, state.pal.text))) < 4.5 {
		t.Fatal("窗口预设、导航栏自定义或跨明暗文字对比度未生效")
	}
	if state.termPal.terminal != before.terminal || state.termPal.termFG != before.termFG || state.termPal.ansi != before.ansi {
		t.Fatal("仅更改界面主题影响了终端内容配色")
	}
	state.Close()
	reloaded := newTestState(t, options)
	if reloaded.activeInterfaceTheme() == nil || rgb8(reloaded.pal.shell) != nav {
		t.Fatal("重开后未恢复导航栏覆盖颜色")
	}
	// 跟随终端暂时取代界面预设，关闭后应恢复此前选中的自定义主题。
	reloaded.Click(hitSettingsAppearanceFollowTerminal)
	if reloaded.pal.workspace != reloaded.termPal.terminal {
		t.Fatal("跟随终端时未使用终端背景")
	}
	reloaded.Click(hitSettingsAppearanceFollowTerminal)
	if rgb8(reloaded.pal.shell) != nav {
		t.Fatal("停止跟随后丢失了界面预设")
	}
	reloaded.saveInterfaceTheme(appearanceDark, nil)
	if reloaded.savedInterfaceThemes() != nil || reloaded.pal != appearanceDark.palette() {
		t.Fatal("恢复默认后仍然保留自定义界面主题")
	}
}

// TestInterfaceThemePickerPersistsAfterPaint 验证外观页接受的预设、快捷色与自选颜色在重绘、重选及重启后仍然生效。
func TestInterfaceThemePickerPersistsAfterPaint(t *testing.T) {
	system := &fakeSystem{look: app.AppearanceDark}
	options := system.options(freshOptions(t))
	state := newTestState(t, options)
	state.chooseAppearanceMode(appearanceFollowSystem)
	state.Click(hitSettings)
	state.selectSettingsCategory(settingsAppearance)
	driver := paneDriver(t, state, gfx.Size{Width: 1440, Height: 1800})
	labels := state.messages.InterfaceThemes
	preset := labels.Presets[2]
	// 在深色系统上选择朱红预设，仍应跟随系统并编辑当前深色配置。
	clickPaintedLabel(t, driver, preset)
	if state.appearanceMode != appearanceFollowSystem || state.appearance != appearanceDark {
		t.Fatal("选择预设意外切换了明暗模式")
	}
	// 两个独立的颜色槽分别使用快捷色和自选颜色，确认其中一个不会覆盖另一个。
	swatch, found := settingsChoiceInHits(driver.Snapshot().Hits, labels.Colors[interfaceAccent]+" #FFA940", true)
	if !found {
		t.Fatal("找不到主题色的橙色快捷色块")
	}
	clickPaintedHit(t, driver, swatch.ID)
	accent := [3]uint8{0xff, 0xa9, 0x40}
	if rgb8(state.pal.accent) != accent {
		t.Fatal("未应用快捷主题色")
	}
	clickPaintedLabel(t, driver, labels.Colors[interfaceNavigation])
	clickPaintedHit(t, driver, state.interfaceThemes.pickers[interfaceNavigation].GetLayout().IDs.Hex)
	if err := driver.SelectText(0, len("#RRGGBB")); err != nil {
		t.Fatal(err)
	}
	if err := driver.Type("#663399"); err != nil {
		t.Fatal(err)
	}
	clickPaintedLabel(t, driver, state.messages.ColorPickerApply)
	// 显式触发普通重绘，覆盖确认事件已经过去、界面重新读取持久化颜色的路径。
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	nav := [3]uint8{0x66, 0x33, 0x99}
	if rgb8(state.pal.shell) != nav {
		t.Fatal("确认自定义导航色后，界面重绘时恢复了旧颜色")
	}
	clickPaintedLabel(t, driver, preset)
	saved, _, err := loadState(options.StatePath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Theme != "system" || saved.InterfaceThemes == nil || saved.InterfaceThemes[appearanceDark] == nil {
		t.Fatal("外观模式或深色主题配置未写入设置")
	}
	profile := saved.InterfaceThemes[appearanceDark]
	if profile.Preset != "red" || profile.Colors[interfaceNavigation] == nil || *profile.Colors[interfaceNavigation] != nav ||
		profile.Colors[interfaceAccent] == nil || *profile.Colors[interfaceAccent] != accent {
		t.Fatal("重选当前预设后，保存的配色未保留两个自定义色槽")
	}
	state.Close()
	reloaded := newTestState(t, options)
	if reloaded.appearanceMode != appearanceFollowSystem || rgb8(reloaded.pal.shell) != nav || rgb8(reloaded.pal.accent) != accent {
		t.Fatal("重开后未恢复选择的颜色或跟随系统模式")
	}
}
