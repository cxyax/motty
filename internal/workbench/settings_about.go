// OpenTerm 对此文件作了修改。

package workbench

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"time"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	notices "openterm"
	"openterm/assets"
	"openterm/internal/buildinfo"
	"openterm/internal/i18n"
)

// 上游代码和桌面框架的来源，与本地可阅读的分发声明对应。
const (
	aboutRepoURL   = "https://github.com/t8y2/motty"
	aboutVivaURL   = "https://vivaui.dev"
	aboutLicense   = "Apache License 2.0"
	aboutCopyright = "Copyright 2026 Motty contributors"
)

// linkMark 保存上游项目卡片使用的图标及其绘制参数，支持矢量图标与品牌位图。
type linkMark struct {
	icon    uint8
	chip    gfx.Color
	ink     gfx.Color
	size    float32
	picture func() gfx.Bitmap
}

// 关于页保留上游源码和桌面框架的来源标识。
var (
	aboutRepoMark = linkMark{icon: iconGitHub, chip: gfx.RGB(0xFF, 0xFF, 0xFF), ink: gfx.RGB(0x18, 0x17, 0x17), size: 17}
	aboutVivaMark = linkMark{picture: aboutVivaTile}
)

// aboutIconTile 提供品牌图标的方形预览，供外观设置展示图标配色。
var aboutIconTile = embeddedBitmap(assets.IconTile, 1<<60|3)

// aboutVivaTile is Viva's logo on its own rounded tile, drawn at the same size.
var aboutVivaTile = embeddedBitmap(assets.VivaTile, 1<<60|4)

var (
	hitAboutCopyInfo   = tree.ID(settingsHits, "settings-about-copy")
	hitAboutLicense    = tree.ID(settingsHits, "settings-about-license")
	hitAboutNotice     = tree.ID(settingsHits, "settings-about-notice")
	hitAboutThirdParty = tree.ID(settingsHits, "settings-about-third-party")
	hitAboutRepo       = tree.ID(settingsHits, "settings-about-repo")
	hitAboutViva       = tree.ID(settingsHits, "settings-about-viva")
)

// aboutBuildInfo is what this copy of the program is: its version, the platform
// it was built for, the Go runtime under it and the commit it came from.
type aboutBuildInfo struct {
	version     string
	versionText string // the version as the page shows it
	platform    string
	build       string // the commit and its date, or "" without one
	runtime     string
	copyText    string // the same facts as one block for a bug report
}

// aboutFacts reads the build once. The strings are made here, not on a paint,
// because a settings page repaints on every pointer move and must not allocate.
var aboutFacts = sync.OnceValue(func() aboutBuildInfo {
	info, _ := debug.ReadBuildInfo()
	return readAboutFacts(info)
})

func readAboutFacts(info *debug.BuildInfo) aboutBuildInfo {
	facts := aboutBuildInfo{
		version:  buildinfo.Version,
		platform: aboutPlatform(runtime.GOOS, runtime.GOARCH),
		runtime:  runtime.Version(),
	}
	facts.versionText = "v" + facts.version
	if info != nil {
		var revision, when string
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs.revision":
				revision = setting.Value
			case "vcs.time":
				when = setting.Value
			}
		}
		if len(revision) > 7 {
			revision = revision[:7]
		}
		if revision != "" {
			facts.build = revision
			if stamp, err := time.Parse(time.RFC3339, when); err == nil {
				facts.build += " · " + stamp.Format("2006-01-02")
			}
		}
	}
	facts.copyText = buildinfo.ProductName + " " + facts.version + "\nplatform: " + facts.platform + "\nruntime: " + facts.runtime + "\n"
	if facts.build != "" {
		facts.copyText += "build: " + facts.build + "\n"
	}
	return facts
}

// aboutPlatform names the operating system and architecture as a person reads
// them, while keeping the runtime's own names for anything unrecognised.
func aboutPlatform(goos, goarch string) string {
	system := goos
	switch goos {
	case "darwin":
		system = "macOS"
	case "windows":
		system = "Windows"
	case "linux":
		system = "Linux"
	case "freebsd":
		system = "FreeBSD"
	}
	switch goarch {
	case "amd64":
		goarch = "x86-64"
	case "386":
		goarch = "x86"
	}
	return system + " · " + goarch
}

// buildText names the build, with a word of its own when no commit was recorded.
func (facts aboutBuildInfo) buildText(m i18n.AboutMessages) string {
	if facts.build == "" {
		return m.BuildUnavailable
	}
	return facts.build
}

// Tiles are two to a row whenever the page is at least this wide; below it one
// tile per row keeps each one readable. The page width is known while it is
// declared, so the layout is chosen rather than approximated by a minimum cell.
const aboutTwoColumnMin = float32(460)

// A card's mark sits on a chip of its own color: 26 pixels is enough for the
// hue to read beside the name, yet small enough that the two lines of a card
// keep their room. A mark without a color of its own takes a quiet share of the
// page's ink instead, so the community's hues stay the ones that stand out.
const linkMarkSize = float32(26)

// tileBox is the inset grid of a group's card: rows of tiles with room between
// them. It takes the place of a row, so whatever follows it gets a hairline.
func (page *settingsPage) tileBox(children func()) {
	page.separator()
	ui.Column(page.c).FillWidth().Pad(14).Gap(10).Children(children)
}

// pair places two tiles side by side, or one above the other when the page is
// too narrow for two.
func (page *settingsPage) pair(first, second func()) {
	if page.width < aboutTwoColumnMin {
		ui.Column(page.c).FillWidth().Gap(10).Children(func() {
			first()
			second()
		})
		return
	}
	ui.Row(page.c).FillWidth().Gap(10).Children(func() {
		ui.Column(page.c).Grow(1).Basis(0).Children(first)
		ui.Column(page.c).Grow(1).Basis(0).Children(second)
	})
}

// factTile is one fact of the build: its name above its value.
func (page *settingsPage) factTile(icon uint8, label, value string) {
	c, pal := page.c, page.state.pal
	tile := ui.Column(c).FillWidth().Height(60).PadSides(10, 12, 10, 12).Justify(ui.Center).Gap(3).Background(pal.surfaceSoft).Radius(radius.item)
	page.matchAnchor(label, tile, 0)
	tile.Children(func() {
		ui.Row(c).Items(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, lucideIcons[icon]).Size(14, 14).Color(pal.muted).Shrink(0)
			ui.Text(c, label).FontSize(metrics.FontSizeS).Color(pal.muted).LineHeight(15)
		})
		ui.Text(c, value).Mono().FontSize(metrics.FontSizeM).Color(pal.text).LineHeight(19).Ellipsis()
	})
}

// linkCard is one place to go: its mark, its name, what it is for, and a sign
// that it opens outside the window. The whole card is the target.
func (page *settingsPage) linkCard(id gfx.ID, mark linkMark, label, description string) {
	c, pal := page.c, page.state.pal
	canvas := page.canvas()
	background := pal.surfaceSoft
	if canvas.Hovered() == id {
		background = pal.surfaceHot
	}
	border := withAlpha(pal.line, 0.85)
	if canvas.Focused() == id {
		border = pal.focus
	}
	card := ui.Column(c).FillWidth().Height(86).PadSides(12, 12, 12, 12).Gap(5).Justify(ui.Center).Background(background).Radius(radius.control).Border(1, border)
	page.matchAnchor(label, card, 0)
	page.hitOn(card, id, label, gfx.HitOptions{Role: gfx.RoleLink, Cursor: gfx.PointerCursorHand, Description: description})
	card.Children(func() {
		ui.Row(c).Items(ui.Center).Gap(8).Children(func() {
			page.linkMarkIcon(mark)
			ui.Text(c, label).FontSize(metrics.FontSizeM).Weight(gfx.WeightMedium).Color(pal.text).LineHeight(20).Grow(1).Ellipsis()
			ui.Icon(c, lucideIcons[iconLink]).Size(12, 12).Color(pal.faint).Shrink(0)
		})
		ui.Paragraph(c, description, 2).FontSize(metrics.FontSizeS).Color(pal.muted).LineHeight(15)
	})
}

// linkMarkIcon draws a card's mark: its glyph, at the size that mark takes, on
// the chip of its service, or the picture that brings its own tile.
func (page *settingsPage) linkMarkIcon(mark linkMark) {
	c := page.c
	if mark.picture != nil {
		ui.Image(c, mark.picture()).Size(linkMarkSize, linkMarkSize).Shrink(0)
		return
	}
	chip := ui.Row(c).Size(linkMarkSize, linkMarkSize).Shrink(0).Center().Radius(radius.item).Background(mark.chip)
	chip.Children(func() {
		ui.Icon(c, lucideIcons[mark.icon]).Size(mark.size, mark.size).Color(mark.ink).Shrink(0)
	})
}

// noticeRow 在设置页内展开所选版权文件，以便用户离线阅读随程序分发的原文。
func (page *settingsPage) noticeRow(id gfx.ID, title, description, body string) {
	// 按当前展开状态提供操作，让键盘和鼠标均可读完并收起正文。
	open := page.state.settings.aboutDocument == id
	action := page.state.messages.About.Read
	if open {
		action = page.state.messages.About.Collapse
	}
	page.actionRow(title, description, false, components.ButtonAction{ID: id, Label: action, Variant: components.ButtonOutline})
	if open {
		page.hintRow(body)
	}
}

// paintAboutSettings 展示当前构建信息、随程序分发的版权文件和上游项目来源。
func (state *State) paintAboutSettings(page *settingsPage) {
	m, pal := state.messages, state.pal
	facts := aboutFacts()
	copyAction := m.About.CopyAction
	if state.settings.aboutCopied {
		copyAction = m.About.CopiedAction
	}
	c := page.c
	page.groups(func() {
		page.group("", func() {
			// The wordmark is a picture, so it keeps a slot the page paints
			// once it is laid out, as the sidebar header does.
			// A narrow page puts the copy button under the wordmark.
			head := func() {
				ui.Column(c).Grow(1).Children(func() {
					page.add(settingsControl{kind: controlLogo, slot: ui.Slot(c).Size(lockupWidth, lockupHeight).Shrink(0)})
					ui.Paragraph(c, m.About.Tagline, 2).FontSize(metrics.FontSizeS).Color(pal.muted).LineHeight(16).MarginSides(6, 0, 0, 0)
				})
			}
			if page.width < aboutTwoColumnMin-120 {
				ui.Column(c).FillWidth().MinHeight(96).PadSides(14, 18, 14, 18).Gap(10).Children(func() {
					head()
					page.button(hitAboutCopyInfo, copyAction, aiButtonOutline, false).Shrink(0)
				})
				return
			}
			ui.Row(c).Height(96).PadX(18).Gap(16).Items(ui.Center).Children(func() {
				head()
				page.button(hitAboutCopyInfo, copyAction, aiButtonOutline, false).Shrink(0)
			})
		})
		page.group(m.About.InfoTitle, func() {
			page.tileBox(func() {
				ui.TextSelectionArea(c, &state.settings.aboutSelection).FillWidth().Gap(10).Children(func() {
					page.pair(func() {
						page.factTile(iconInfo, m.About.Version, facts.versionText)
					}, func() {
						page.factTile(iconDesktop, m.About.Platform, facts.platform)
					})
					page.pair(func() {
						page.factTile(iconWrench, m.About.Build, facts.buildText(m.About))
					}, func() {
						page.factTile(iconTerminal, m.About.Runtime, facts.runtime)
					})
				})
			})
		})
		// 仅为明确接入当前产品更新渠道的构建展示更新操作。
		if state.options.CheckUpdate != nil {
			page.group(m.Tools.GeneralUpdate, func() { state.paintUpdateRows(page) })
		}
		page.group(m.About.Notices, func() {
			page.noticeRow(hitAboutLicense, aboutLicense, "", notices.License)
			page.noticeRow(hitAboutNotice, m.About.Attribution, aboutCopyright, notices.Attribution)
			page.noticeRow(hitAboutThirdParty, m.About.ThirdParty, "", notices.ThirdParty)
		})
		page.group(m.About.ProjectTitle, func() {
			page.tileBox(func() {
				page.pair(func() {
					page.linkCard(hitAboutRepo, aboutRepoMark, m.About.Repo, aboutRepoURL)
				}, func() {
					page.linkCard(hitAboutViva, aboutVivaMark, m.About.Viva, aboutVivaURL)
				})
			})
		})
	})
}

// clickAboutSettings handles the presses of the About page. It reports whether
// the identity was one of them.
func (state *State) clickAboutSettings(id gfx.ID) bool {
	switch id {
	case hitAboutCopyInfo:
		state.copyAboutInfo()
	case hitAboutLicense, hitAboutNotice, hitAboutThirdParty:
		// 一次展示一份完整的本地文件，再次点击即可收起。
		if state.settings.aboutDocument == id {
			state.settings.aboutDocument = gfx.ID{}
		} else {
			state.settings.aboutDocument = id
		}
	case hitAboutRepo:
		state.openExternal(aboutRepoURL)
	case hitAboutViva:
		state.openExternal(aboutVivaURL)
	default:
		return false
	}
	return true
}

// copyAboutInfo puts the build's facts on the clipboard, ready to paste into a
// bug report.
func (state *State) copyAboutInfo() {
	if err := state.options.SetClipboardText(aboutFacts().copyText); err != nil {
		state.settings.aboutCopied = false
		state.status = fmt.Sprintf(state.messages.StatusClipboardFailedFmt, err)
		return
	}
	state.settings.aboutCopied = true
	state.status = state.messages.About.Copied
}
