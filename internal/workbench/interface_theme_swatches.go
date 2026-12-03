package workbench

import (
	"math"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// interfaceQuickPalettes 保存 OpenTerm 外观设置中按展示顺序排列的主题色和导航栏快捷色。
var interfaceQuickPalettes = func() [2][11]gfx.Color {
	accent := [...]gfx.Color{
		gfx.RGB(0x5B, 0x9B, 0xFF), gfx.RGB(0x31, 0x31, 0x31), gfx.RGB(0x14, 0x14, 0x14),
		gfx.RGB(0x76, 0x88, 0xC9), gfx.RGB(0x58, 0x7D, 0xF1), gfx.RGB(0xB5, 0x9A, 0x6D),
		gfx.RGB(0x00, 0x9C, 0xC7), gfx.RGB(0xFF, 0xA9, 0x40), gfx.RGB(0xE8, 0x6C, 0xA4),
		gfx.RGB(0xFD, 0x68, 0x74), gfx.RGB(0xC3, 0xB7, 0xA4),
	}
	// 导航栏首项取自明亮预设，其余十种与主题色共用相同顺序。
	navigation := accent
	navigation[0] = interfaceThemePresets[0].rgb(interfaceNavigation)
	return [2][11]gfx.Color{interfaceAccent: accent, interfaceNavigation: navigation}
}()

// interfaceQuickColors 返回该颜色用途可直接点选的色板；背景只使用自定义取色器。
func interfaceQuickColors(role interfaceColorRole) []gfx.Color {
	if role >= interfaceBackground {
		return nil
	}
	return interfaceQuickPalettes[role][:]
}

// drawInterfaceColorWheel 为自定义取色入口绘制色相环面，焦点与点击均由下方原生取色按钮处理。
func drawInterfaceColorWheel(d *ui.DrawContext) {
	// 在 36 像素的点击区内画 28 像素的色盘，留出按钮自身的键盘焦点环。
	radius := min(d.Rect.Width, d.Rect.Height)/2 - 4
	if radius <= 0 {
		return
	}
	const sectors = 36
	center := gfx.Point{X: d.Rect.X + d.Rect.Width/2, Y: d.Rect.Y + d.Rect.Height/2}
	previous := gfx.Point{X: center.X, Y: center.Y - radius}
	tone := components.ColorPickerValue{Saturation: 1, Brightness: 1, Alpha: 1}
	from := tone.Color()
	// 从正上方的红色顺时针扫过完整色谱，仅对圆周边缘启用抗锯齿。
	for i := 1; i <= sectors; i++ {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / sectors)
		next := gfx.Point{X: center.X + radius*float32(sin), Y: center.Y - radius*float32(cos)}
		tone.Hue = 360 * float32(i) / sectors
		to := tone.Color()
		d.Canvas.AppendTriangle(gfx.Triangle{
			Points: [3]gfx.Point{center, previous, next},
			Color:  mixColor(from, to, .5), Shade: [2]gfx.Color{from, to}, Shaded: true, EdgeMask: 2,
		})
		previous, from = next, to
	}
}
