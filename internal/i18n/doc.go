// OpenTerm 对此文件作了修改。

// Package i18n holds the workbench string catalog. Language selection is
// plain data: the state carries one Messages value and every paint reads
// from it, so switching languages is one assignment plus a repaint.
//
// The catalogs live one per language: english.go, chinese.go, and the
// generated traditional.go (see tools/zhtw/gen.py). The message structs stay
// with the area they describe (terminal_tools.go, ai_panel.go, and so on);
// adding a string touches its struct and every catalog.
// RDP 工作区的预览手势、广播命令、软件启动和文件派送共用各语言的操作名称。
// 语言目录为工作区、文件传输、窗口主题预设及自定义颜色、终端文件列表着色和规则编辑提供控件名称。
// 操作历史按窗口语言展示工作区范围及投递状态，持久化数据保持语言无关。
// 关于页翻译版权文件名称和阅读操作，许可证及署名原文由分发包提供。
package i18n
