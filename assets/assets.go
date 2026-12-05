// OpenTerm 对此文件作了修改。

package assets

import _ "embed"

// Icon 是用于程序包、窗口和 Dock 的纯图形标识，Viva 根据平台裁出图标外形。
//
//go:embed icon-mark.png
var Icon []byte

// IconTile 是从应用原稿提取的终端符号，用于关于页和图标颜色预览的小尺寸圆角图标。
//
//go:embed icon-tile.png
var IconTile []byte

// LockupDark 是深色背景的 OpenTerm 横排标识，保留原稿的终端符号和字形。
//
//go:embed lockup-dark.png
var LockupDark []byte

// LockupLight 是浅色背景的 OpenTerm 横排标识，与深色版共用绘制尺寸。
//
//go:embed lockup-light.png
var LockupLight []byte

// VivaTile is the Viva framework's mark on the white rounded tile the other
// marks on the About page stand on, four times the size it is drawn (26
// points). It is Viva's own logo (the red V) drawn at 60% of the tile, not a
// second artwork.
//
//go:embed viva-tile.png
var VivaTile []byte

// SymbolsNerdFontMono is the Nerd Fonts symbols-only face: the private-use icon
// glyphs programs print in a terminal (Powerline separators, Devicons, Font
// Awesome, Octicons and the like). Neither Windows, macOS nor Linux is
// guaranteed to have a font that draws them, and the terminal's own font almost
// never does. It is icon-only, and every terminal face puts it last: it draws
// what the chosen font lacks and changes nothing else.
//
//go:embed fonts/SymbolsNerdFontMono-Regular.ttf
var SymbolsNerdFontMono []byte
