package workbench

import (
	"fmt"
	"slices"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var hostJumpHits = tree.Feature("host-jump")

var hitHostJumpConfigure = tree.ID(hostJumpHits, "host-jump-configure")
var hitHostJumpDirect = tree.ID(hostJumpHits, "host-jump-direct")

// hostFormJumpRoute 返回当前主机草稿显示的路由，供摘要、清除按钮和桌面隧道互斥判断共用。
func (state *State) hostFormJumpRoute() (proxyRecord, bool) {
	// 新建和复制的主机还没有自己的路由。
	if state.hostDialogMode != hostDialogEdit {
		return proxyRecord{}, false
	}
	route, ok := state.proxyRouteForTarget(state.hostDialogID)
	return route, ok && (state.editor.removeJumpID == 0 || route.ID != state.editor.removeJumpID)
}

// hostDraftRoutes 生成此次编辑使用的路由列表，并返回待解除路由在原列表中的位置。
func (state *State) hostDraftRoutes() ([]proxyRecord, int) {
	if id := state.editor.removeJumpID; id != 0 {
		// 只解除打开表单时选中的这台主机及路由，预览连接与提交共用同一份规则。
		for i, route := range state.proxies {
			if route.ID == id && route.TargetID == state.hostDialogID {
				return slices.Delete(slices.Clone(state.proxies), i, i+1), i
			}
		}
	}
	return state.proxies, -1
}

// hostJumpDescription is the row's summary: whether the saved host is reached
// directly, through another host, or not yet at all because the form is for an
// unsaved copy.
func (state *State) hostJumpDescription() string {
	messages := state.messages.Tools
	host, ok := state.hostByID(state.hostDialogID)
	if state.hostDialogMode != hostDialogEdit || !ok || !host.isRouteTarget() {
		return messages.HostJumpDescriptionUnsaved
	}
	if route, ok := state.hostFormJumpRoute(); ok {
		jump, found := state.hostByID(route.JumpID)
		if !found {
			return messages.HostJumpDescriptionMissing
		}
		return fmt.Sprintf(messages.HostJumpDescriptionFmt, jump.Label)
	}
	if host.isSSH() {
		if state.sshHostCount() < 2 {
			return messages.HostJumpDescriptionUnavailable
		}
	} else if state.sshHostCount() == 0 {
		// A remote desktop needs only the jump host the route signs in to.
		return messages.HostJumpDescriptionUnavailableDesktop
	}
	return messages.HostJumpDescriptionDirect
}

// hostJumpConfigureEnabled reports whether the row's button can open a route:
// the host must be saved and reachable by a route, with a jump host available.
func (state *State) hostJumpConfigureEnabled() bool {
	host, ok := state.hostByID(state.hostDialogID)
	if state.hostDialogMode != hostDialogEdit || !ok || !host.isRouteTarget() {
		return false
	}
	if _, ok := state.proxyRouteForTarget(host.ID); ok {
		return true
	}
	if host.isSSH() {
		return state.sshHostCount() >= 2
	}
	return state.sshHostCount() >= 1
}

// desktopRouteConfigured reports whether the desktop form's saved host has a
// route: the route then owns its connection, and the same-machine ViaSSH switch
// cannot also apply.
func (state *State) desktopRouteConfigured() bool {
	_, ok := state.hostFormJumpRoute()
	return ok
}

// openHostJumpRoute opens the route dialog for the host the form edits, and
// marks it so closing the route dialog returns to the form rather than to the
// page. An existing route opens for editing; otherwise a new one starts with
// this host as its target.
func (state *State) openHostJumpRoute() {
	if !state.hostJumpConfigureEnabled() {
		return
	}
	targetID := state.hostDialogID
	if route, ok := state.proxyRouteForTarget(targetID); ok {
		state.openEditProxyID(route.ID)
		state.proxyEditor.fromHostForm = true
		return
	}
	state.openProxyDialogForHost(targetID, true)
}

// declareHostJumpRow declares the host form's Jump route row: a form field
// whose control is the route summary and its Configure button.
func (state *State) declareHostJumpRow(c ui.C) ui.Box {
	messages, form := state.messages.Tools, &state.editor.form
	field := ui.FormField(c, &form.jumpField, messages.HostJumpRow).Height(float32(hostFormRowHeight))
	field.Children(func() {
		// The summary sits in a box like the other fields' inputs, with its
		// button inside, so the row has the same edge and height as they do.
		form.body.jumpRow = ui.Row(c).Fill().Items(ui.Center).Gap(8).PadSides(0, 4, 0, 12).
			Background(state.pal.surface).Border(1, state.pal.line).Radius(radius.control).Children(func() {
			ui.Text(c, state.hostJumpDescription()).FontSize(metrics.FontSizeS).Color(state.pal.muted).Ellipsis().Grow(1)
			if _, ok := state.hostFormJumpRoute(); ok {
				form.body.jumpDirect = ui.Button(c, messages.HostProxyDirect).XSmall().Ghost().Shrink(0).
					Hit(hitHostJumpDirect, messages.HostProxyDirect)
			}
			form.body.jumpAction = ui.Button(c, messages.ProxyConfigure).XSmall().Outline().Shrink(0).
				Hit(hitHostJumpConfigure, messages.ProxyConfigure).Disabled(!state.hostJumpConfigureEnabled())
		})
	})
	return field
}

// paintHostJumpRow keeps the Configure button in the form's tab ring once the page has
// laid it out. A disabled control is not a tab stop: cycling into it would leave the
// form's focus where it was and skip the fields after it.
func (state *State) paintHostJumpRow(canvas *gfx.Canvas) {
	if _, ok := state.hostFormJumpRoute(); ok {
		state.rememberHostControl(hitHostJumpDirect, state.editor.form.body.jumpDirect.Rect())
	}
	if state.hostJumpConfigureEnabled() {
		state.rememberHostControl(hitHostJumpConfigure, state.editor.form.body.jumpAction.Rect())
	}
}
