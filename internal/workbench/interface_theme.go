package workbench

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// interfaceColorRole 标识窗口主题中可独立覆盖的颜色。
type interfaceColorRole uint8

const (
	interfaceAccent interfaceColorRole = iota
	interfaceNavigation
	interfaceBackground
	interfaceColorCount
)

// interfaceThemePreset 记录 OpenTerm 的稳定主题标识与原始界面色值。
type interfaceThemePreset struct {
	// id 用于在切换语言和重启后识别同一预设。
	id string
	// colors 依次保存主色、导航栏及工作区背景的 RGB 整数。
	colors [interfaceColorCount]uint32
}

// interfaceThemePresets 保留 OpenTerm 系统主题面板中的预设顺序；暗夜使用其默认导航栏色。
var interfaceThemePresets = [...]interfaceThemePreset{
	{"light", [3]uint32{0x4A67D6, 0xE2E7EF, 0xFFFFFF}},
	{"dark", [3]uint32{0x5B9BFF, 0x313131, 0x141414}},
	{"red", [3]uint32{0xFD4F71, 0xFDADBC, 0xFDDEE4}},
	{"green", [3]uint32{0x6FB572, 0x77BA7A, 0xC2DFC3}},
	{"gray", [3]uint32{0x9093A2, 0xA6AAB6, 0xD7D8DD}},
	{"blue", [3]uint32{0x558CE3, 0x83ACE8, 0xC9DAF5}},
	{"yellow", [3]uint32{0xF6C85A, 0xF8DFA2, 0xFFFBE6}},
	{"orange", [3]uint32{0xF69441, 0xF8CBA2, 0xFFF3E6}},
	{"vibrant-red", [3]uint32{0xF04D4D, 0xF8A2A2, 0xFFE6E6}},
	{"warm-pink", [3]uint32{0xF48FB1, 0xF8C2D2, 0xFFF0F5}},
	{"mellow-purple", [3]uint32{0xA17DC9, 0xBBA6D1, 0xF5EEFF}},
	{"fresh-cyan", [3]uint32{0x4AB3A6, 0x7AC1BA, 0xE6FFF8}},
	{"deep-blue", [3]uint32{0x4E6DBD, 0x8C9AC9, 0xE6EAFD}},
	{"steady-brown", [3]uint32{0x8C6D5B, 0xBAAFA4, 0xFBEFE7}},
	{"ink-black", [3]uint32{0x2C3E50, 0x546E7A, 0xECEFF1}},
	{"jade-green", [3]uint32{0x00796B, 0x4DB6AC, 0xE0F2F1}},
	{"ruby-red", [3]uint32{0xC62828, 0xEF5350, 0xFFEBEE}},
	{"indigo-blue", [3]uint32{0x303F9F, 0x7986CB, 0xE8EAF6}},
	{"tea-brown", [3]uint32{0x795548, 0xA1887F, 0xEFEBE9}},
	{"snow-white", [3]uint32{0xB0BEC5, 0xCFD8DC, 0xFFFFFF}},
}

// interfaceThemeChoice 保存一种明暗模式的预设及用户手动覆盖的颜色。
type interfaceThemeChoice struct {
	// Preset 为空时，以 Motty 自带的当前明暗主题为基础。
	Preset string `json:"preset,omitempty"`
	// Colors 按固定角色记录可选 RGB 覆盖值，空槽沿用预设。
	Colors [interfaceColorCount]*[3]uint8 `json:"colors"`
}

// interfaceThemeSettings 持有窗口主题偏好以及设置页正在编辑的取色器。
type interfaceThemeSettings struct {
	// profiles 分别保留深色和浅色模式下最后一次选择。
	profiles [2]*interfaceThemeChoice
	// pickers 保存各颜色的弹出层编辑状态。
	pickers [interfaceColorCount]ui.ColorPickerState
	// values 接收各颜色选择器确认的值。
	values [interfaceColorCount]gfx.Color
	// saveError 在配置写入失败时向正在编辑配色的用户显示原因。
	saveError string
}

// rgb 将预设中的十六进制原色映射到界面组件可使用的不透明颜色。
func (preset interfaceThemePreset) rgb(role interfaceColorRole) gfx.Color {
	n := preset.colors[role]
	return gfx.RGB(uint8(n>>16), uint8(n>>8), uint8(n))
}

// navigation 返回 OpenTerm 实际用于窗口栏的 colorBgBar，预设缩略图单独使用原始 borderColor。
func (preset interfaceThemePreset) navigation() gfx.Color {
	switch preset.id {
	case "light":
		return gfx.RGB(0xF3, 0xF5, 0xF9)
	case "dark", "red":
		return preset.rgb(interfaceNavigation)
	default:
		// 其余亮色方案沿用 OpenTerm 浅色主题的导航基色。
		return gfx.RGB(0xFA, 0xFF, 0xFC)
	}
}

// interfaceInk 保留符合对比度的既有文字色，背景发生大幅变化时选取更清晰的黑白文字。
func interfaceInk(background, preferred gfx.Color) gfx.Color {
	bg := rgb8(background)
	if contrastRatio(bg, rgb8(preferred)) >= 4.5 {
		return preferred
	}
	// 黑、白中选择对比度更高的一端，使任意自定义导航色与主色均可辨认。
	black, white := [3]uint8{}, [3]uint8{255, 255, 255}
	if contrastRatio(bg, black) >= contrastRatio(bg, white) {
		return gfx.RGB(0, 0, 0)
	}
	return gfx.RGB(255, 255, 255)
}

// interfacePalette 将预设、自定义覆盖和 OpenTerm 的背景与主色层级映射为工作台界面配色。
func (choice interfaceThemeChoice) interfacePalette(base *palette) palette {
	colors := [interfaceColorCount]gfx.Color{base.accent, base.shell, base.workspace}
	for _, p := range interfaceThemePresets {
		if p.id == choice.Preset {
			for role := interfaceColorRole(0); role < interfaceColorCount; role++ {
				colors[role] = p.rgb(role)
			}
			colors[interfaceNavigation] = p.navigation()
			break
		}
	}
	originalBackground := colors[interfaceBackground]
	for role, rgb := range choice.Colors {
		if rgb != nil {
			colors[role] = gfx.RGB(rgb[0], rgb[1], rgb[2])
		}
	}
	accent, nav, bg := colors[interfaceAccent], colors[interfaceNavigation], colors[interfaceBackground]
	// 与 OpenTerm 相同，界面文字和语义色跟随实际背景的相对亮度。
	dark := contrastRatio(rgb8(bg), [3]uint8{}) < 11
	pal := lightPalette
	ink, selected, hover, border := gfx.RGB(0, 0, 0), float32(.09), float32(.15), float32(.32)
	if dark {
		pal = darkPalette
		ink, selected, hover, border = gfx.RGB(255, 255, 255), .18, .26, .45
	}
	pal.hideApplicationBackground = base.hideApplicationBackground
	if bg != originalBackground && choice.Colors[interfaceNavigation] == nil {
		// 用户只改背景时，导航栏沿用参考实现的 3.5% 头部层级。
		nav = mixColor(bg, ink, .035)
	}
	pal.shell, pal.workspace = nav, bg
	pal.surface, pal.line = mixColor(bg, ink, .05), mixColor(bg, ink, .16)
	pal.surfaceSoft, pal.surfaceHot = mixColor(bg, accent, selected), mixColor(bg, accent, hover)
	pal.windowStroke, pal.focus = mixColor(nav, interfaceInk(nav, pal.text), .22), mixColor(bg, accent, border)
	pal.tab, pal.tabHover = mixColor(nav, bg, .35), mixColor(nav, accent, hover)
	pal.tabActive, pal.tabCloseHot = mixColor(nav, bg, .8), mixColor(nav, accent, border)
	pal.text, pal.muted = interfaceInk(bg, pal.text), interfaceInk(bg, pal.muted)
	pal.accent, pal.accentSoft, pal.accentHot = accent, pal.surfaceSoft, mixColor(accent, ink, .12)
	pal.onAccent = interfaceInk(accent, pal.onAccent)
	pal.selection = accent
	return pal
}

// activeInterfaceTheme 返回当前明暗模式独立保存的窗口配色；跟随终端时交由终端方案决定。
func (state *State) activeInterfaceTheme() *interfaceThemeChoice {
	if state.appearanceFollowTerminal {
		return nil
	}
	return state.interfaceThemes.profiles[state.appearance]
}

// savedInterfaceThemes 仅在已选过界面配色时生成快照，旧版默认配置维持原格式。
func (state *State) savedInterfaceThemes() *[2]*interfaceThemeChoice {
	profiles := state.interfaceThemes.profiles
	if profiles == [2]*interfaceThemeChoice{} {
		return nil
	}
	return &profiles
}

// saveInterfaceTheme 保存当前明暗模式的窗口配色，并在写入成功后刷新各窗口。
func (state *State) saveInterfaceTheme(look appearance, choice *interfaceThemeChoice) {
	if look != state.appearance || state.appearanceFollowTerminal {
		return
	}
	// 清除默认方案的最后一个覆盖后，恢复 Motty 原有的全部界面层级。
	if choice != nil && choice.Preset == "" && choice.Colors == [interfaceColorCount]*[3]uint8{} {
		choice = nil
	}
	previous := state.interfaceThemes.profiles[look]
	state.interfaceThemes.profiles[look] = choice
	if err := state.saveWithResult(); err != nil {
		// 冲突恢复可能已载入其它窗口的配色，只回滚仍属于本次写入的值。
		if state.interfaceThemes.profiles[look] == choice {
			state.interfaceThemes.profiles[look] = previous
		}
		state.interfaceThemes.saveError = err.Error()
		return
	}
	state.interfaceThemes.saveError = ""
	state.rebuildTerminalLook()
}

// setInterfaceColor 将快捷色、拾色器确认和单项恢复应用到当前方案的同一颜色槽。
func (state *State) setInterfaceColor(look appearance, role interfaceColorRole, color gfx.Color) {
	choice := interfaceThemeChoice{}
	if saved := state.interfaceThemes.profiles[look]; saved != nil {
		choice = *saved
	}
	// 透明值是取色器的「清除」，该槽重新使用预设或 Motty 默认颜色。
	choice.Colors[role] = nil
	if color.Alpha > 0 {
		rgb := rgb8(color)
		choice.Colors[role] = &rgb
	}
	state.saveInterfaceTheme(look, &choice)
}

// chromeInk 按实际导航区域或标签的底色选择可读前景，并保留内建主题原有的文字层级。
func (state *State) chromeInk(fill, preferred gfx.Color) gfx.Color {
	if state.activeInterfaceTheme() == nil {
		return preferred
	}
	// 无底色的工具按钮和菜单项直接落在窗口导航底色上。
	if fill.Alpha == 0 {
		fill = state.pal.shell
	}
	return interfaceInk(fill, preferred)
}
