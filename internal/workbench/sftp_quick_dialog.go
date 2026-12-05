package workbench

import (
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/text"
	"github.com/vivaui/viva/ui"
)

var sftpQuickSides = tree.Sub(pairPaneHits, tree.Name("quick-side"))
var hitSFTPQuickSave = tree.ID(pairPaneHits, "quick-save")

// sftpConnectionForm keeps one dialog's two alternative drafts until it closes.
// Passwords, including those embedded in a URL, are wiped on cancel or submit.
type sftpConnectionForm struct {
	side      int
	origin    *sftpWindow
	issue     string
	focus     bool
	byURL     bool
	save      bool
	address   ui.Field
	host      ui.Field
	port      ui.Field
	user      ui.Field
	password  ui.Field
	directory ui.Field
	rows      [5]ui.FormFieldState
	fields    [5]ui.Box
	modeBox   ui.Box
	sidesBox  ui.Box
	saveBox   ui.Box
	scrollBox ui.Box
	modeIDs   [2]gfx.ID
	scroll    *ui.ScrollState
}

func (form *sftpConnectionForm) wipe() {
	if form == nil {
		return
	}
	form.address.Wipe()
	form.password.Wipe()
	form.host.Wipe()
	form.port.Wipe()
	form.user.Wipe()
	form.directory.Wipe()
	form.origin, form.scroll = nil, nil
}

func (form *sftpConnectionForm) showIssue(issue string) {
	form.issue = issue
	if form.scroll != nil {
		form.scroll.ScrollTo(0)
	}
}

// editor returns only the currently visible field, including after switching modes.
func (form *sftpConnectionForm) editor(id gfx.ID) *text.Editor {
	if form == nil {
		return nil
	}
	index, ok := id.In(sftpConnectionFields)
	if !ok {
		return nil
	}
	var field *ui.Field
	switch index {
	case 0:
		field = &form.host
		if form.byURL {
			field = &form.address
		}
	case 1:
		field = &form.user
	case 2:
		field = &form.password
	case 3:
		field = &form.port
	case 4:
		field = &form.directory
	}
	if field == nil || form.byURL && index != 0 {
		return nil
	}
	input := ui.Fields(field)(app.TextInputContext{ID: id})
	if input == nil {
		return nil
	}
	return input.Editor
}

// openSFTPQuick opens the same dialog in the sidebar, a file tab or a native window.
func (state *State) openSFTPQuick(w *sftpWindow, side int) {
	if side < 0 || side > 1 || state.modal != modalNone || w != nil && w.localListBlocked() {
		return
	}
	form := &sftpConnectionForm{side: side, origin: w, focus: true}
	if w != nil {
		w.cancelDrag()
	}
	if w != nil && w.window != nil {
		w.quickConnect = form
		w.invalidate()
		return
	}
	state.clearDrop()
	state.aiDropHover(false)
	state.pairQuick.wipe()
	state.pairQuick = form
	state.modal = modalSFTPQuick
}

func (state *State) closeSFTPQuick(w *sftpWindow) {
	if w != nil && w.quickConnect != nil {
		w.quickConnect.wipe()
		w.quickConnect = nil
		w.pendingFocus = hitSFTPQuickOpen
		w.invalidate()
		return
	}
	if state.modal == modalSFTPQuick {
		state.closeModal()
		state.pendingFocus = hitSFTPQuickOpen
		state.showNextPrompt()
	}
}

// submitSFTPQuick validates before changing either pane. A native file window
// returns to the main workbench only after the user confirms a valid address.
func (state *State) submitSFTPQuick(form *sftpConnectionForm) {
	if form == nil {
		return
	}
	address, ok := form.serverAddress()
	if !ok || form.side < 0 || form.side > 1 {
		issue := state.messages.PairBadLink
		if !form.byURL {
			issue = state.messages.PairBadParameters
		}
		form.showIssue(issue)
		form.focus = true
		return
	}
	if w := form.origin; w != nil && (w.window != nil || state.activeSection != sectionRemotePair || state.pairFileManager() != w) {
		// Check the destination before moving a file window into the workbench.
		host := state.pairLinkHost(address)
		if !host.supportsPairSFTP() {
			form.showIssue(state.messages.PairUnsupported)
			return
		}
		if !w.disconnected && form.side == sideIndex(w.firstLocal()) && state.samePairHost(host, w.session.host) {
			form.showIssue(state.messages.PairPeerUsed)
			return
		}
		native := w.window != nil
		if native && state.modal != modalNone {
			form.showIssue(state.messages.PairQuickMainDialog)
			return
		}
		// The native dialog itself must not block its own pane transition.
		if native {
			w.quickConnect = nil
		}
		if !w.choosePaneDevice((form.side == 0) == w.firstLocal(), nil) {
			if native {
				w.quickConnect = form
			}
			form.showIssue(state.messages.PairQuickUnavailable)
			return
		}
		if native {
			state.pairQuick, state.modal = form, modalSFTPQuick
		}
	}
	form.origin = nil
	if issue := state.connectPairAddress(form.side, address, form.save); issue != "" {
		form.showIssue(issue)
	} else {
		state.closeSFTPQuick(nil)
	}
}

func (state *State) clickSFTPQuick(w *sftpWindow, id gfx.ID) {
	form := state.pairQuick
	if w != nil && w.quickConnect != nil {
		form = w.quickConnect
	}
	switch id {
	case hitFormCancel, hitFormClose:
		state.closeSFTPQuick(w)
	case hitFormSubmit:
		state.submitSFTPQuick(form)
	}
}

// reveal keeps a focused control inside a clipped dialog body after keyboard navigation.
func (form *sftpConnectionForm) reveal(box ui.Box) {
	if form.scroll == nil || !form.scrollBox.Valid() || !box.Valid() {
		return
	}
	viewport, control := form.scrollBox.Rect(), box.Rect()
	const gap = float32(4)
	if control.Y < viewport.Y+gap {
		form.scroll.ScrollTo(form.scroll.Offset + control.Y - viewport.Y - gap)
	} else if bottom := control.Y + control.Height; bottom > viewport.Y+viewport.Height-gap {
		form.scroll.ScrollTo(form.scroll.Offset + bottom - viewport.Y - viewport.Height + gap)
	}
}

// tabKey keeps even offscreen fields and choices reachable in a short window.
func (form *sftpConnectionForm) tabKey(event gfx.KeyEvent) gfx.EventResult {
	if form.scroll == nil || form.scroll.Content <= form.scroll.Viewport || event.Key != gfx.KeyTab || event.Modifiers&^gfx.ModifierShift != 0 {
		return gfx.EventResult{}
	}
	reverse := event.Modifiers&gfx.ModifierShift != 0
	order := []int{0, 3, 1, 2, 4}
	if form.byURL {
		order = []int{0}
	}
	focus := func(id gfx.ID, box ui.Box) gfx.EventResult {
		form.reveal(box)
		return gfx.EventResult{Handled: true, Repaint: true, Focus: id, FocusVisible: true}
	}
	for at, index := range order {
		if event.Target != sftpConnectionFields.At(index) {
			continue
		}
		if reverse {
			if at > 0 {
				previous := order[at-1]
				if previous == 0 {
					form.scroll.ScrollTo(0)
				}
				return focus(sftpConnectionFields.At(previous), form.fields[previous])
			}
			mode := 0
			if form.byURL {
				mode = 1
			}
			if !form.modeIDs[mode].IsZero() {
				return focus(form.modeIDs[mode], form.modeBox)
			}
			return gfx.EventResult{}
		}
		if at+1 < len(order) {
			next := order[at+1]
			return focus(sftpConnectionFields.At(next), form.fields[next])
		}
		return focus(sftpQuickSides.At(form.side), form.sidesBox)
	}
	if _, onSide := event.Target.In(sftpQuickSides); onSide {
		if reverse {
			last := order[len(order)-1]
			return focus(sftpConnectionFields.At(last), form.fields[last])
		}
		return focus(hitSFTPQuickSave, form.saveBox)
	}
	if event.Target == hitSFTPQuickSave && reverse {
		return focus(sftpQuickSides.At(form.side), form.sidesBox)
	}
	if event.Target == hitFormCancel && reverse {
		return focus(hitSFTPQuickSave, form.saveBox)
	}
	return gfx.EventResult{}
}

func (state *State) sftpQuickKey(w *sftpWindow, event gfx.KeyEvent) gfx.EventResult {
	form := state.pairQuick
	if w != nil && w.quickConnect != nil {
		form = w.quickConnect
	}
	if form == nil || event.Release || event.Repeat {
		return gfx.EventResult{}
	}
	if editor := form.editor(event.Target); editor != nil {
		if _, composing := editor.Composition(); composing {
			return gfx.EventResult{}
		}
	}
	if result := form.tabKey(event); result.Handled {
		return result
	}
	if event.Modifiers != 0 {
		return gfx.EventResult{}
	}
	switch {
	case event.Key == gfx.KeyEscape:
		state.closeSFTPQuick(w)
		return gfx.EventResult{Handled: true, Repaint: true, Focus: hitSFTPQuickOpen, FocusVisible: true}
	case event.Key == gfx.KeyEnter && editingConnectionField(event.Target):
		state.submitSFTPQuick(form)
		return gfx.EventResult{Handled: true, Repaint: true}
	}
	return gfx.EventResult{}
}

// declareSFTPQuickDialog keeps connection fields out of the toolbar and fits or
// scrolls its body when the window is too small for all the labelled inputs.
func (state *State) declareSFTPQuickDialog(c ui.C, form *sftpConnectionForm) {
	if form == nil {
		return
	}
	m := state.messages
	initial := sftpConnectionFields.At(0)
	if form.focus {
		if form.scroll != nil {
			form.scroll.ScrollTo(0)
		}
		c.Canvas().RequestFocusOnce(initial)
		form.focus = false
	}
	viewport := dialogViewport(c)
	compact := viewport.Width < 470
	rowHeight := dialogRowHeight(c.Theme())
	rows := 3
	if compact {
		rows = 5
	}
	if form.byURL {
		rows = 1
	}
	bodyHeight := float32(32+32+32+12) + float32(rows)*rowHeight + float32(rows+2)*8 + state.formProblemHeight(c.Canvas(), form.issue)
	layout := dialogContentRect(c.Canvas(), *c.Theme(), viewport, formWidth, "", bodyHeight)
	height := layout.Content.Height
	scrolling := layout.Body.Height+0.5 < bodyHeight
	dialog := ui.Dialog(c, ui.DialogSpec{
		Title: m.PairQuickConnect, Width: formWidth, Height: height, Layer: dialogLayer,
		Scope: dialogScope, CloseID: hitFormClose, InitialFocusID: initial,
	})
	dialog.Body(func() {
		area := ui.Scroll(c).Fill().ScrollbarLabels(m.PairQuickConnect, "")
		padRight := float32(4)
		if scrolling {
			area.AlwaysScrollbars()
			padRight += 12
		} else {
			area.Scrollbars()
		}
		form.scroll, form.scrollBox = area.ScrollState(), area
		area.Children(func() {
			ui.Column(c).FillWidth().PadSides(4, padRight, 8, 4).Gap(8).Children(func() {
				state.problemWrapC(c, form.issue)
				mode := ui.Choice(c, &form.byURL, []bool{false, true}, func(byURL bool) string {
					if byURL {
						return "SFTP URL"
					}
					return m.PairConnectionFields
				}).FillWidth().Height(32)
				form.modeBox = mode
				mode.DrawOver(func(d *ui.DrawContext) {
					for _, hit := range d.Canvas.Hits() {
						center := gfx.Point{X: hit.Bounds.X + hit.Bounds.Width/2, Y: hit.Bounds.Y + hit.Bounds.Height/2}
						if !pointInRect(center.X, center.Y, d.Rect) {
							continue
						}
						switch hit.Label {
						case m.PairConnectionFields:
							form.modeIDs[0] = hit.ID
						case "SFTP URL":
							form.modeIDs[1] = hit.ID
						}
					}
				})
				if mode.Changed() {
					form.issue = ""
					c.Canvas().RequestFocusOnce(initial)
				}
				field := func(index int, value *ui.Field, label, placeholder string, secure bool) ui.Box {
					row := ui.FormField(c, &form.rows[index], label).Height(rowHeight).MinWidth(0)
					form.fields[index] = row
					row.Children(func() {
						input := ui.TextField(c, value, label, placeholder, ui.WithID(sftpConnectionFields.At(index)))
						if secure {
							input.Secure()
						}
					})
					return row
				}
				if form.byURL {
					field(0, &form.address, "SFTP URL", "sftp://user@host:22/path", false).FillWidth()
				} else if compact {
					field(0, &form.host, m.FieldAddress, "sftp.example.com", false).FillWidth()
					field(3, &form.port, m.FieldPort, "22", false).FillWidth()
					field(1, &form.user, m.FieldUser, m.FieldUser, false).FillWidth()
					field(2, &form.password, m.FieldPassword, m.FieldPassword, true).FillWidth()
					field(4, &form.directory, m.SFTPWindow.BookmarkRemote, "/", false).FillWidth()
				} else {
					ui.Row(c).FillWidth().Height(rowHeight).Gap(8).Children(func() {
						field(0, &form.host, m.FieldAddress, "sftp.example.com", false).Grow(1).Basis(0)
						field(3, &form.port, m.FieldPort, "22", false).Width(110)
					})
					ui.Row(c).FillWidth().Height(rowHeight).Gap(8).Children(func() {
						field(1, &form.user, m.FieldUser, m.FieldUser, false).Grow(1).Basis(0)
						field(2, &form.password, m.FieldPassword, m.FieldPassword, true).Grow(1).Basis(0)
					})
					field(4, &form.directory, m.SFTPWindow.BookmarkRemote, "/", false).FillWidth()
				}
				ui.Row(c).FillWidth().Height(32).Gap(16).Items(ui.Center).Children(func() {
					ui.Text(c, m.PairTargetSide)
					form.sidesBox = ui.RadioGroup(c).Row().Height(32).Gap(18).Items(ui.Center)
					form.sidesBox.Children(func() {
						ui.Radio(c, &form.side, 0, m.PairTargetLeft, ui.WithID(sftpQuickSides.At(0)))
						ui.Radio(c, &form.side, 1, m.PairTargetRight, ui.WithID(sftpQuickSides.At(1)))
					})
				})
				form.saveBox = ui.Row(c).FillWidth().Height(32).Items(ui.Center)
				form.saveBox.Children(func() {
					ui.Checkbox(c, &form.save, m.PairSaveLink).Hit(hitSFTPQuickSave, m.PairSaveLink)
				})
			})
		})
	})
	dialog.Footer(func() {
		state.dialogActionFooter(c,
			components.ButtonAction{ID: hitFormCancel, Label: m.Cancel, Variant: components.ButtonSecondary},
			components.ButtonAction{ID: hitFormSubmit, Label: m.Connect, Variant: components.ButtonDefault},
		)
	})
}
