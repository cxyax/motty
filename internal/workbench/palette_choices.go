package workbench

import "github.com/vivaui/viva/gfx"

// hitCommandGuide 是打开离线命令手册的稳定入口。
var hitCommandGuide = tree.ID(commandPaletteHits, "command-guide")

// hitRemotePair 从传输中心切换到双栏文件传输页面。
var hitRemotePair = tree.ID(commandPaletteHits, "remote-pair")

// hitServiceEnvironment 是打开客户环境选择器的命令。
var hitServiceEnvironment = tree.ID(commandPaletteHits, "service-environment")

// hitPaletteChoices 为临时选择器中的选项分配标识。
var hitPaletteChoices = tree.Sub(commandPaletteHits, tree.Name("choices"))

// paletteChoices 在现有可搜索命令面板中承载一次业务选择。
type paletteChoices struct {
	// title 说明本次将要选择的内容。
	title string
	// placeholder 和 empty 可按业务场景说明搜索范围和无结果的原因。
	placeholder, empty string
	// fill 根据当前业务状态填充可搜索选项。
	fill func(*commandPalette)
	// choose 将确认的稳定标识交还给业务入口。
	choose func(gfx.ID)
}

// openChoices 用独立的选项集合打开搜索面板，并清除上一次选择的搜索和焦点。
func (state *State) openChoices(title string, fill func(*commandPalette), choose func(gfx.ID)) {
	// 复用原面板的搜索、滚动、键盘访问以及关闭逻辑。
	state.closeCommandPalette()
	state.commandPalette.choices = &paletteChoices{title: title, fill: fill, choose: choose}
	state.modal = modalCommandPalette
	state.rebuildCommandPalette()
	state.options.Invalidate()
}
