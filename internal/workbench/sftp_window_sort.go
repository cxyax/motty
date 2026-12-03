package workbench

import (
	"cmp"
	"slices"
	"strings"
)

type sftpWindowSort struct {
	column     int
	descending bool
}

func (order *sftpWindowSort) toggle(column int) {
	if order.column == column {
		order.descending = !order.descending
	} else {
		order.column, order.descending = column, false
	}
}

func (w *sftpWindow) sortFolder(local bool) {
	w.folder(local).sortRows(w.ui.sort[sideIndex(local)])
	w.selectionChanged(local)
}

func (folder *sftpFolder) sortRows(order sftpWindowSort) {
	selected, anchor, top := "", "", ""
	if folder.first >= 0 && folder.first < len(folder.rows) {
		top = folder.rows[folder.first].entry.Name
	}
	if folder.selected >= 0 && folder.selected < len(folder.rows) {
		selected = folder.rows[folder.selected].entry.Name
	}
	if folder.anchor >= 0 && folder.anchor < len(folder.rows) {
		anchor = folder.rows[folder.anchor].entry.Name
	}
	for i := range folder.rows {
		if folder.rows[i].sortName == "" {
			folder.rows[i].sortName = strings.ToLower(folder.rows[i].filenameLabel())
		}
	}
	slices.SortStableFunc(folder.rows, func(a, b sftpRow) int {
		if a.entry.IsDir() != b.entry.IsDir() {
			if a.entry.IsDir() {
				return -1
			}
			return 1
		}
		result := 0
		switch order.column {
		case int(sftpColumnSize):
			result = cmp.Compare(a.entry.Size, b.entry.Size)
		case int(sftpColumnModified):
			result = a.entry.ModTime.Compare(b.entry.ModTime)
		case int(sftpColumnType):
			// 同类条目再按扩展名和文件名排列，符号链接仍作为独立类型。
			result = cmp.Compare(a.entry.Mode.Type(), b.entry.Mode.Type())
			if result == 0 {
				result = strings.Compare(a.typeExtension, b.typeExtension)
			}
		default:
			result = strings.Compare(a.sortName, b.sortName)
		}
		if result == 0 {
			result = strings.Compare(a.sortName, b.sortName)
		}
		if result == 0 {
			result = strings.Compare(a.entry.Name, b.entry.Name)
		}
		if order.descending {
			return -result
		}
		return result
	})
	for i := range folder.rows {
		if folder.rows[i].entry.Name == top {
			folder.first = i
		}
		if folder.rows[i].entry.Name == selected {
			folder.selected = i
		}
		if folder.rows[i].entry.Name == anchor {
			folder.anchor = i
		}
	}
	folder.listNeedsSeed = true
	folder.listPendingFirst = folder.first
}

func (view *sftpView) sortFilteredFolder(local bool) {
	if view.detached != nil {
		view.detached.sortFolder(local)
	} else {
		folder := &view.sftpFolder
		if local {
			folder = &view.lfolder
		}
		if folder.sortChosen {
			folder.sortRows(folder.sortOrder)
		}
	}
}

// Resolve by owning browser, never by whichever tab happens to be active.
func (state *State) sftpSession(view *sftpView) (*Session, bool) {
	if view.detached != nil {
		return &view.detached.session, !view.detached.closed
	}
	// 双栏页的本机文件会话不占终端标签，也参与原有操作的归属校验。
	for _, site := range state.remotePair {
		if site.localSession != nil && site.view == view {
			return site.localSession, true
		}
	}
	for i := range state.sessions {
		if state.sessions[i].files == view {
			return &state.sessions[i], true
		}
	}
	return nil, false
}
