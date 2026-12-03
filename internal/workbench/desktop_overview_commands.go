package workbench

import (
	"fmt"
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// overviewPage 区分同一批远程桌面可以接收的三类人工操作。
type overviewPage uint8

const (
	overviewCommandsPage overviewPage = iota
	overviewAppsPage
	overviewFilesPage
)

// declareOverviewCommands 提供本地多行编辑、纯文本投递及独立的远端回车操作。
func (state *State) declareOverviewCommands(c ui.C, blocked bool) {
	o, m := &state.desktopOverview, state.messages
	// 快捷命令只填入草稿；用户可以在输入前编辑多行内容。
	choices := []int{-1}
	for i, entry := range state.snippets.list {
		if validOverviewText(entry.Command) {
			choices = append(choices, i)
		}
	}
	if len(choices) > 1 {
		box := ui.Select(c, &o.snippet, choices, func(index int) string {
			if index < 0 {
				return m.Tools.SnippetsTitle
			}
			return state.snippets.list[index].Name
		}).Label(m.Tools.SnippetsTitle).Small().FillWidth().Disabled(o.busy)
		if box.Changed() && o.snippet >= 0 && o.snippet < len(state.snippets.list) {
			o.command.SetText(state.snippets.list[o.snippet].Command)
			o.snippet = -1
		}
	}
	if o.focusCommand {
		c.Canvas().RequestFocusOnce(hitOverviewCommand)
		o.focusCommand = false
	}
	ui.TextArea(c, &o.command, m.OverviewCommand, m.OverviewCommand, ui.WithID(hitOverviewCommand)).
		FillWidth().Height(90).Disabled(o.busy)
	ui.Flow(c).FillWidth().Gap(6).Children(func() {
		if ui.Button(c, m.OverviewNewline).Small().Ghost().Disabled(o.busy).Clicked() {
			c.After(func() {
				if _, composing := o.editor.Composition(); !composing {
					o.editor.Insert("\n")
					o.focusCommand = true
				}
			})
		}
		if ui.Button(c, m.OverviewReturn).Small().Outline().Disabled(blocked).Clicked() {
			c.After(func() { state.sendOverviewInput(overviewReturn, "", gfx.Point{}) })
		}
		value := o.command.Text()
		if ui.Button(c, m.OverviewType).Small().Outline().Disabled(blocked || !validOverviewText(value)).Clicked() {
			c.After(func() { state.sendOverviewInput(overviewType, value, gfx.Point{}) })
		}
		if ui.Button(c, m.OverviewSubmit).Small().Disabled(blocked || !validOverviewText(value)).Clicked() {
			c.After(func() { state.sendOverviewInput(overviewEnter, value, gfx.Point{}) })
		}
	})
}

// declareOverviewApps 允许所选 Windows 主机打开自定义软件，或关闭由广播启动的命令行。
func (state *State) declareOverviewApps(c ui.C, blocked bool) {
	o, m := &state.desktopOverview, state.messages
	if o.tool != "" {
		// 运行框就绪后，第二次投递仅限成功准备的原连接。
		ui.Flow(c).FillWidth().Gap(6).Children(func() {
			if ui.Button(c, fmt.Sprintf(m.OverviewRun, o.tool)).Small().Disabled(o.busy).Clicked() {
				c.After(func() { state.sendOverviewInput(overviewLaunch, o.tool, gfx.Point{}) })
			}
			if ui.Button(c, m.Cancel).Small().Outline().Disabled(o.busy).Clicked() {
				c.After(func() { o.tool, o.prepared = "", nil })
			}
		})
		return
	}
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		ui.TextField(c, &o.app, m.OverviewAppName, m.OverviewAppName).Grow(1).MinWidth(0).Disabled(o.busy)
		name := strings.TrimSpace(o.app.Text())
		if ui.Button(c, m.OverviewPrepare).Small().Disabled(blocked || !singleDesktopCommand(name)).Clicked() {
			c.After(func() { state.sendOverviewInput(overviewRunDialog, name, gfx.Point{}) })
		}
	})
	ui.Flow(c).FillWidth().Gap(6).Children(func() {
		for _, app := range []string{"cmd", "powershell"} {
			if ui.Button(c, app).Small().Outline().Disabled(blocked).Clicked() {
				c.After(func() { state.sendOverviewInput(overviewRunDialog, app, gfx.Point{}) })
			}
		}
		if ui.Button(c, m.OverviewShellClose).Small().Outline().Disabled(blocked).Clicked() {
			c.After(func() { state.sendOverviewInput(overviewCloseShells, "", gfx.Point{}) })
		}
	})
}
