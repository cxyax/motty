package workbench

import (
	"unicode/utf8"

	"github.com/vivaui/viva/ui"
	"openterm/internal/highlight"
)

// highlightExample 表示用户可选取并继续编辑的自定义高亮规则样例。
type highlightExample uint8

const (
	exampleBlank highlightExample = iota
	examplePermission
	examplePath
	exampleKeyword
	exampleString
	exampleFlag
	exampleNumber
)

// declareHighlightExamples 用终端常见输出填充新增规则的表达式、颜色与预览样例。
func (state *State) declareHighlightExamples(c ui.C) {
	form, labels := &state.highlighting, state.messages.Tools.HighlightExamples
	choices := [...]highlightExample{exampleBlank, examplePermission, examplePath, exampleKeyword, exampleString, exampleFlag, exampleNumber}
	menu := ui.Select(c, &form.example, choices[:], func(i highlightExample) string { return labels[i] }).
		Label(labels[0]).Height(30).FillWidth().MarginSides(0, 0, 8, 0)
	if !menu.Changed() || form.example == exampleBlank {
		return
	}
	// 示例只初始化草稿，保存前任何表达式和颜色都可修改。
	rule := highlightRule{Name: labels[form.example], Regex: true, CaseSensitive: true}
	var sample string
	switch form.example {
	case examplePermission:
		rule.Pattern, rule.Color, sample = `[dlbcps-]([r-][w-][xSsTt-]){3}|\b(root|sudo)\b`, highlight.Yellow, "-rwxr-xr-x root deploy.sh"
	case examplePath:
		rule.Pattern, rule.Color, sample = `(~/|\.\.?/|/)[^\s"']+`, highlight.Cyan, "cd /var/log"
	case exampleKeyword:
		rule.Pattern, rule.Color, sample = `\b(if|then|elif|else|fi|for|in|do|done|while|case|esac|function)\b`, highlight.Magenta, "if test -f app.log; then echo ok; fi"
	case exampleString:
		rule.Pattern, rule.Color, sample = `"[^"]*"|'[^']*'`, highlight.Green, "echo 'hello world'"
	case exampleFlag:
		rule.Pattern, rule.Color, sample = `\$[A-Za-z_][A-Za-z_0-9]*|--?[A-Za-z][A-Za-z0-9_-]*`, highlight.Yellow, "ls --color $HOME"
	case exampleNumber:
		rule.Pattern, rule.Color, sample = `\b[0-9]+(\.[0-9]+)?([KMGT]i?B|B|ms|s)?\b`, highlight.Cyan, "128MiB 2.5s"
	}
	state.fillHighlightForm(rule)
	form.sample.SetText(sample)
}

// declareHighlightSample 用实际匹配器将示例渲染在当前终端底色上，帮助用户调整模式与颜色。
func (state *State) declareHighlightSample(c ui.C) {
	form, m := &state.highlighting, state.messages.Tools
	ui.TextField(c, &form.sample, m.HighlightSample, m.HighlightSample).FillWidth().Height(30).MarginTop(8)
	value := form.sample.Text()
	if value == "" {
		return
	}
	// 限制交互预览长度，终端正文仍由各行原有的缓存处理。
	if len(value) > 512 {
		end := 512
		for !utf8.RuneStart(value[end]) {
			end--
		}
		value = value[:end]
	}
	rule := state.highlightFormRule()
	if form.previewSet == nil || form.previewRule != rule {
		form.previewSet = highlight.Compile([]highlight.Rule{rule.compiled()})
		form.previewRule = rule
	}
	marks := make([]highlight.Color, len(value))
	form.previewSet.Mark([]byte(value), marks)
	ui.Row(c).FillWidth().Height(30).PadX(8).Items(ui.Center).Clip().Radius(radius.item).Background(state.termPal.terminal).Children(func() {
		for start := 0; start < len(value); {
			end := start + 1
			for end < len(value) && marks[start] == marks[end] {
				end++
			}
			color := state.termPal.termFG
			if marks[start] != highlight.None {
				color = state.ruleColor(marks[start])
			}
			ui.Text(c, value[start:end]).Mono().Color(color).Shrink(0)
			start = end
		}
	})
}
