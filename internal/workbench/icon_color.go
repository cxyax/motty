// OpenTerm 对此文件作了修改。

package workbench

import (
	"slices"
	"strconv"
	"sync"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

// iconColor is a device preference, independent of the interface's light/dark
// appearance and terminal colors. Stable names keep saved choices portable.
type iconColor uint32

const (
	iconBlue iconColor = iota
	iconMint
	iconRed
	iconViolet
	iconOrange
	iconGraphite
	iconColorCount
)

// iconCustomFlag 将用户选择的 24 位 RGB 与六个固定模板区分开，包括纯黑色。
const iconCustomFlag iconColor = 1 << 24

var iconColorNames = [...]string{"blue", "mint", "red", "violet", "orange", "graphite"}

func iconColorFromString(name string) iconColor {
	// 自定义颜色沿用本机 icon_color 设置，以六位十六进制保存。
	if len(name) == 7 && name[0] == '#' {
		if rgb, err := strconv.ParseUint(name[1:], 16, 24); err == nil {
			return iconCustomFlag | iconColor(rgb)
		}
	}
	// Test builds offered sky blue in this slot before China red replaced it.
	if name == "sky" {
		return iconRed
	}
	for color, candidate := range iconColorNames {
		if name == candidate {
			return iconColor(color)
		}
	}
	return iconBlue
}

// customIconColor 将取色器返回的颜色编码为 Logo 选项，透明度由原图控制。
func customIconColor(value gfx.Color) iconColor {
	// 存储八位通道，使重启恢复的颜色与选择时可直接比较。
	rgb := rgb8(value)
	return iconCustomFlag | iconColor(rgb[0])<<16 | iconColor(rgb[1])<<8 | iconColor(rgb[2])
}

// isCustom 判断当前选项是否是有效的用户 RGB 配色。
func (color iconColor) isCustom() bool {
	return color>>24 == 1
}

// customRGB 返回取色器使用的不透明颜色，首次自定义时从原稿的品牌蓝开始。
func (color iconColor) customRGB() gfx.Color {
	if !color.isCustom() {
		return gfx.RGB(29, 100, 244)
	}
	return gfx.RGB24(uint32(color))
}

func (color iconColor) normalized() iconColor {
	if color >= iconColorCount && !color.isCustom() {
		return iconBlue
	}
	return color
}

func (color iconColor) saved() string {
	if color.isCustom() {
		return interfaceColorHex(color.customRGB())
	}
	return iconColorNames[color.normalized()]
}

func (state *State) iconColorLabel(color iconColor) string {
	m := state.messages
	if color.isCustom() {
		return m.ColorPickerChoose + " · " + color.saved()
	}
	return [...]string{m.SettingsIconBlue, m.SettingsIconMint, m.SettingsIconRed,
		m.SettingsIconViolet, m.SettingsIconOrange, m.SettingsIconGraphite}[color.normalized()]
}

type iconArtwork struct {
	window      app.WindowIcon
	dark, light gfx.Bitmap
}

// Keep brand variants apart from file icons' sequential IDs under 1<<60.
func (color iconColor) bitmapID(part uint64) uint64 {
	return uint64(1<<60|1<<55) + uint64(color.normalized())*3 + part
}

// iconImageCache 分别保留六个模板和当前自定义色的素材，取色过程中可替换自定义色。
type iconImageCache[T any] [iconColorCount + 1]struct {
	// mu 保护多窗口同时请求同一份素材的生成过程。
	mu sync.Mutex
	// color 标记此槽位中实际存放的模板或自定义 RGB。
	color iconColor
	// image 指向已生成的只读素材，旧窗口绘制中的素材可继续使用。
	image *T
}

// load 复用匹配的素材，只有尚未生成或自定义 RGB 改变时才重新着色。
func (cache *iconImageCache[T]) load(color iconColor, generate func(iconColor) T) *T {
	// 所有自定义颜色共享最后一个槽位，每个固定模板独占一个槽位。
	color = color.normalized()
	slot := &cache[min(color, iconColorCount)]
	slot.mu.Lock()
	defer slot.mu.Unlock()
	if slot.image == nil || slot.color != color {
		image := generate(color)
		slot.image, slot.color = &image, color
	}
	return slot.image
}

var iconPreviews iconImageCache[gfx.Bitmap]

// previewBitmap keeps opening the picker cheap: only its small thumbnails are
// generated. High-resolution window icons and wordmarks wait until a color is
// actually applied.
func (color iconColor) previewBitmap() gfx.Bitmap {
	return *iconPreviews.load(color, func(color iconColor) gfx.Bitmap {
		bitmap := aboutIconTile()
		if color != iconBlue {
			bitmap.Pix = slices.Clone(bitmap.Pix)
			color.recolor(bitmap.Pix, true)
			bitmap.ID = color.bitmapID(2)
		}
		return bitmap
	})
}

var iconArt iconImageCache[iconArtwork]

// artwork recolors the existing artwork once per choice. The mark's shading,
// alpha, neutral background and wordmark are preserved, and painting reuses the
// cached bitmaps with distinct renderer identities.
func (color iconColor) artwork() *iconArtwork {
	return iconArt.load(color, func(color iconColor) iconArtwork {
		art := iconArtwork{window: AppIcon(), dark: lockupDark(), light: lockupLight()}
		if color != iconBlue {
			art.window.RGBA = slices.Clone(art.window.RGBA)
			color.recolor(art.window.RGBA, false)
			art.dark.Pix, art.light.Pix = slices.Clone(art.dark.Pix), slices.Clone(art.light.Pix)
			color.recolor(art.dark.Pix, true)
			color.recolor(art.light.Pix, true)
			art.dark.ID, art.light.ID = color.bitmapID(0), color.bitmapID(1)
		}
		return art
	})
}

// recolor 为 OpenTerm 图标与字标中的蓝青色部分换色，保留字标深色笔画和背景。
func (color iconColor) recolor(pixels []byte, bgra bool) {
	r, b := 0, 2
	if bgra {
		r, b = b, r
	}
	custom := color.isCustom()
	tint := color.customRGB()
	for offset := 0; offset+4 <= len(pixels); offset += 4 {
		p := pixels[offset : offset+4]
		red, green, blue := float32(p[r]), float32(p[1]), float32(p[b])
		// 品牌蓝和青色的蓝通道接近满值；中性的底色和深藏蓝字形保留原色。
		chroma := blue - red
		if blue < green || chroma < 4 || chroma < (float32(p[3])-red)*0.52 {
			continue
		}
		low := red
		var nr, ng, nb float32
		switch color {
		case iconMint: // hue 155
			nr, ng, nb = low, blue, low+chroma*7/12
		case iconRed: // warm, saturated China red, hue about 7
			base := max(0, low-chroma*0.75)
			nr, ng, nb = blue, base+(blue-base)*0.12, base
		case iconViolet: // hue 265
			nr, ng, nb = low+chroma*5/12, low, blue
		case iconOrange: // hue 28
			nr, ng, nb = blue, low+chroma*7/15, low
		case iconGraphite:
			nr = red*0.2126 + green*0.7152 + blue*0.0722
			ng, nb = nr, nr
		default:
			if !custom {
				continue
			}
			// 原稿用蓝色 (29,100,244) 和青色 (9,173,226) 混合底色产生抗锯齿。
			// 由通道差还原两种颜色的覆盖率，蓝色笔画使用选定 RGB，青色略向中灰过渡。
			const blueSpan, cyanSpan = 244 - 29, 226 - 9
			const blueGreenRatio = (100.0 - 29) / blueSpan
			cyanInk := min(chroma/cyanSpan, max(0, (green-red-chroma*blueGreenRatio)/(173-9-cyanSpan*blueGreenRatio)))
			blueInk := (chroma - cyanInk*cyanSpan) / blueSpan
			neutral := max(0, red-29*blueInk-9*cyanInk)
			const accentMix = 0.24
			base := neutral + cyanInk*accentMix*160
			scale := 255 * (blueInk + cyanInk*(1-accentMix))
			limit := float32(255)
			if bgra {
				// 画布存储预乘透明度，边缘的颜色通道不能超过原始透明度。
				limit = float32(p[3])
			}
			nr, ng, nb = min(limit, base+scale*tint.Red), min(limit, base+scale*tint.Green), min(limit, base+scale*tint.Blue)
		}
		p[r], p[1], p[b] = byte(nr+0.5), byte(ng+0.5), byte(nb+0.5)
	}
}

// WindowIcon is the chosen artwork for a new or running window.
func (state *State) WindowIcon() app.WindowIcon { return state.iconColor.artwork().window }

func (state *State) setIconColor(color iconColor) bool {
	color = color.normalized()
	if color.isCustom() {
		state.lastCustomIconColor = color
	}
	if state.iconColor == color {
		return false
	}
	state.iconColor = color
	if state.options.SetAppIcon != nil {
		state.options.SetAppIcon(state.WindowIcon())
	}
	return true
}
