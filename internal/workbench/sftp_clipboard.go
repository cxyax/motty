package workbench

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"openterm/internal/sftpclient"
)

// sftpClipboard is the rows the user copied or cut, from any panel. A server
// path cannot name a file on the system clipboard, so the workbench keeps the
// rows itself; a local cut is kept here too, because the system clipboard has
// no way to say that a copy must move. open is captured at copy time, so a
// paste can still name the server after its window moved; view is only
// compared, and read for a worker that may still be alive, never used to open
// the files. Copying or cutting clears what came before: a paste follows the
// copy or cut the user made last.
type sftpClipboard struct {
	view      *sftpView
	sourceDir string
	server    string
	address   string
	open      func() (sftpclient.Remote, error)
	entries   []sftpclient.Entry
	// local marks rows this computer holds, and cut marks a copy that the next
	// paste must turn into a move. A cut is only offered for local rows: a
	// server's move needs an operation of its own, which its dialog runs.
	local bool
	cut   bool
}

func (clip sftpClipboard) empty() bool { return len(clip.entries) == 0 }

// remoteCopySource is where a batch of server-to-server copies reads from. view
// is nil when the clipboard outlived its window.
type remoteCopySource struct {
	view    *sftpView
	open    func() (sftpclient.Remote, error)
	server  string
	address string
}

func copySourceFromView(view *sftpView) remoteCopySource {
	if view == nil {
		return remoteCopySource{}
	}
	return remoteCopySource{view: view, open: view.openFiles, server: view.transferServer, address: view.transferAddress}
}

func (clip sftpClipboard) copySource() remoteCopySource {
	return remoteCopySource{view: clip.view, open: clip.open, server: clip.server, address: clip.address}
}

// remoteClipboard is the server files the user copied last, shared by every
// window of the process.
func (state *State) sftpRemoteClipboard() sftpClipboard {
	if group := state.options.Group; group != nil {
		return group.remoteClipboard()
	}
	return state.sftpClip
}

func (state *State) setSFTPRemoteClipboard(clip sftpClipboard) {
	if group := state.options.Group; group != nil {
		group.setRemoteClipboard(clip)
		return
	}
	state.sftpClip = clip
	state.invalidateSFTPWindows()
}

// clearSFTPRemoteClipboardFrom drops the clipboard when view copied it, so a paste
// never holds a closed window's files.
func (state *State) clearSFTPRemoteClipboardFrom(view *sftpView) {
	if group := state.options.Group; group != nil {
		group.clearRemoteClipboardFrom(view)
		return
	}
	if state.sftpClip.view == view {
		state.sftpClip = sftpClipboard{}
		state.invalidateSFTPWindows()
	}
}

// copySFTPSelection copies the active side's selected rows. Local rows go on
// the system clipboard as files, as a file manager puts them there; server rows
// stay with the workbench, since the system clipboard cannot name them. It
// reports whether the selection could be copied, and the clipboard's error, if
// any. Search results span folders and are left out until a copy can name them.
func (state *State) copySFTPSelection(view *sftpView) (bool, error) {
	folder := view.active()
	if folder.searching() {
		return false, nil
	}
	var selected []sftpclient.Entry
	for index := range folder.rows {
		if folder.rows[index].selected {
			selected = append(selected, folder.rows[index].entry)
		}
	}
	if len(selected) == 0 {
		return false, nil
	}
	if !view.local {
		state.setSFTPRemoteClipboard(sftpClipboard{
			view: view, sourceDir: folder.path, server: view.transferServer, address: view.transferAddress,
			open: view.openFiles, entries: selected,
		})
		return true, nil
	}
	state.setSFTPRemoteClipboard(sftpClipboard{})
	paths := make([]string, len(selected))
	for index, entry := range selected {
		paths[index] = filepath.Join(folder.path, entry.Name)
	}
	return true, state.options.SetClipboardFiles(paths)
}

// cutSFTPSelection records the active side's selected rows for a move. Only a
// local side cuts: its paste can rename the rows itself, while a server's move
// runs through the worker's move operations and its own dialog.
func (state *State) cutSFTPSelection(view *sftpView) bool {
	if view == nil || !view.local {
		return false
	}
	folder := view.active()
	if folder.searching() {
		return false
	}
	var selected []sftpclient.Entry
	for index := range folder.rows {
		if folder.rows[index].selected {
			selected = append(selected, folder.rows[index].entry)
		}
	}
	if len(selected) == 0 {
		return false
	}
	state.setSFTPRemoteClipboard(sftpClipboard{local: true, cut: true, sourceDir: folder.path, entries: selected})
	return true
}

// sftpCutRow reports whether the list should show this row as picked up by a
// cut, so a row that the next paste will move reads that way before it moves.
func (state *State) sftpCutRow(folder *sftpFolder, entry sftpclient.Entry) bool {
	clip := state.sftpRemoteClipboard()
	if !clip.cut || !clip.local || folder == nil || !sameSFTPPath(true, clip.sourceDir, folder.path) {
		return false
	}
	for _, cut := range clip.entries {
		if cut.Name == entry.Name {
			return true
		}
	}
	return false
}

// sftpClipboardPaths reads the files the system clipboard holds, as a file
// manager puts them there. The read can wait on another application, so only a
// paste asks for it. The second result reports whether there is anything to
// paste.
func (state *State) sftpClipboardPaths() ([]string, bool) {
	if state.options.ClipboardFiles == nil {
		return nil, false
	}
	paths, err := state.options.ClipboardFiles()
	if err != nil || len(paths) == 0 {
		return nil, false
	}
	return paths, true
}

// pasteRemoteClipboardToLocal queues the clipboard's server files into a local
// folder, reading from the server they were copied from.
func (state *State) pasteRemoteClipboardToLocal(view *sftpView, clip sftpClipboard, localDir string) bool {
	if clip.view == nil || clip.view.worker == nil || localDir == "" {
		return false
	}
	requests := make([]sftpDownloadRequest, 0, len(clip.entries))
	for _, entry := range clip.entries {
		requests = append(requests, sftpDownloadRequest{
			view: clip.view, remoteDir: clip.sourceDir, entry: entry,
			localPath: filepath.Join(localDir, safeLocalName(entry.Name)),
		})
	}
	state.queueSFTPDownloads(view, requests)
	return true
}

// sftpPasteReady reports whether a paste onto the side view shows has anything
// to paste. The local side pastes the server files copied last or the rows it
// cut. A server side pastes server files, or the files the system clipboard
// holds, which is only known once the paste runs; but not a cut of this
// computer's rows: a cut promises a move, and pasting it on a server would be an
// upload that leaves the originals behind. An upload is a copy, and the copy
// chord offers it.
func (state *State) sftpPasteReady(view *sftpView) bool {
	clip := state.sftpRemoteClipboard()
	if view.local {
		// 双栏本机目录也接受系统剪贴板中的文件，只在用户粘贴时读取。
		return !clip.empty() || state.options.ClipboardFiles != nil
	}
	return view.worker != nil && !(clip.local && clip.cut)
}

// pasteSFTPClipboard pastes onto the side the docked panel shows: server files
// another panel copied become a server-to-server copy into this server's
// folder, and files the system clipboard holds are uploaded. On the local side
// the copied server files are downloaded. It reports whether there was anything
// to paste.
func (state *State) pasteSFTPClipboard(view *sftpView) bool {
	folder := view.active()
	// A search result spans folders, and the paste would land in the folder the
	// search started from, out of sight.
	if folder.searching() || folder.path == "" {
		return false
	}
	clip := state.sftpRemoteClipboard()
	// A cut moves rows this computer holds: the paste renames them without a
	// server, and the clipboard is spent once the move starts.
	if view.local && clip.local && clip.cut {
		if view.localBusy || !state.moveLocalEntries(view, clip.sourceDir, clip.entries, folder.path) {
			return false
		}
		state.setSFTPRemoteClipboard(sftpClipboard{})
		if w := view.detached; w != nil {
			w.localRefresh = true
		}
		return true
	}
	// 本机面板可以没有网络连接；下载由剪贴板中源服务器的工作线程执行。
	if view.local {
		if clip.empty() && !view.localBusy {
			paths, ok := state.sftpClipboardPaths()
			return ok && state.copyPairLocalPaths(view, paths)
		}
		copied := !view.localBusy && !view.busy && state.pasteRemoteClipboardToLocal(view, clip, folder.path)
		if w := view.detached; copied && w != nil {
			w.localRefresh = true
		}
		return copied
	}
	if view.worker == nil || view.busy {
		return false
	}
	if clip.local && clip.cut {
		// A cut moves; see sftpPasteReady.
		return false
	}
	if !clip.empty() && clip.open != nil {
		if queued, _ := state.queueRemoteCopies(view, clip.copySource(), clip.sourceDir, folder.path, clip.entries); queued > 0 {
			if w := view.detached; w != nil {
				w.notices.show(state.messages.SFTPWindow.Title, fmt.Sprintf(state.messages.SFTPCopiedCountFmt, queued, folder.path), components.ToastSuccess)
			}
			return true
		}
	}
	paths, ok := state.sftpClipboardPaths()
	if !ok {
		return false
	}
	if w := view.detached; w != nil {
		w.queueLocalPaths(paths, folder.path)
		return true
	}
	var batch []uint64
	for _, local := range paths {
		info, err := os.Stat(local)
		if err != nil {
			continue
		}
		if id := state.queueSFTPUploadTo(view, local, info.IsDir(), folder.path); id != 0 {
			batch = append(batch, id)
		}
	}
	view.recordUploadBatch(batch)
	return true
}

// sftpClipboardShortcut 在获得焦点的文件列表中执行剪贴板操作，让地址和搜索输入框保留文本快捷键。
func (state *State) sftpClipboardShortcut(event gfx.KeyEvent, action shortcutAction) (gfx.EventResult, bool) {
	if !action.clipboard() || state.modal != modalNone || event.Target.IsZero() {
		return gfx.EventResult{}, false
	}
	var view *sftpView
	switch state.activeSection {
	case sectionRemotePair:
		// 根据屏幕栏位解析焦点，换位后快捷键作用于新位置上的文件列表。
		if state.pairMenu.open || state.pairEditorView() != nil {
			return gfx.EventResult{}, false
		}
		for side, site := range state.remotePair {
			_, onRow := event.Target.In(site.rowScope)
			if (onRow || event.Target == pairListBackgrounds.At(side)) && state.pairReady(site) {
				view = site.view
				view.local = site.kind == pairLocal
				if view.detached != nil {
					view.detached.activeLocal = view.local
				}
				break
			}
		}
	case sectionTerminal:
		session, ok := state.sessionByIDPointer(state.activeSessionID)
		if !state.filesPanelShown() || !ok || session.files == nil {
			return gfx.EventResult{}, false
		}
		folder := session.files.active()
		if folder.onListRow(event.Target) || event.Target.Scope() == hitSFTPEntryList || event.Target == hitSFTPListBackground {
			view = session.files
		}
	}
	if view == nil {
		return gfx.EventResult{}, false
	}
	folder := view.active()
	if view.dialog != sftpDialogNone || view.bookmarksOpen || view.editPath != "" || folder.headerMenuOpen {
		return gfx.EventResult{}, false
	}
	if event.Repeat {
		return gfx.EventResult{Handled: true}, true
	}
	handled := gfx.EventResult{Handled: true, Repaint: true}
	if action == shortcutCut {
		state.cutSFTPSelection(view)
		return handled, true
	}
	if action == shortcutCopy {
		if _, err := state.copySFTPSelection(view); err != nil {
			state.showActionError(state.messages.SFTPWindow.Title, err.Error())
		}
		return handled, true
	}
	state.pasteSFTPClipboard(view)
	return handled, true
}

// pasteClipboard pastes onto the side the transfer window last worked in: server
// files another window copied become a server-to-server copy, files the system
// clipboard holds are uploaded, and on the local side the copied server files
// are downloaded.
func (w *sftpWindow) pasteClipboard() {
	// 窗口、标签、终端和双栏端点沿用相同的本机与服务器粘贴规则。
	w.owner.pasteSFTPClipboard(w.view)
}

// queueLocalPaths queues the local files and folders at paths for upload into
// targetDir, as dropping those paths on that side does.
func (w *sftpWindow) queueLocalPaths(paths []string, targetDir string) {
	var batch []uint64
	for _, location := range paths {
		info, err := os.Lstat(location)
		if err != nil {
			w.notices.show(w.owner.messages.SFTPWindow.Title, err.Error(), components.ToastError)
			continue
		}
		ids := w.queueEntries(true, []sftpclient.Entry{{Name: filepath.Base(location), Mode: info.Mode()}}, filepath.Dir(location), targetDir)
		batch = append(batch, ids...)
	}
	// 系统剪贴板或拖放中的文件可来自不同目录，但共享本次操作的冲突决定。
	w.view.recordUploadBatch(batch)
}
