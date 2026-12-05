package workbench

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"openterm/internal/sftpclient"
)

// errPairCopyInside 标记会将新副本递归写回源目录的请求。
var errPairCopyInside = errors.New("cannot copy a folder into itself or its descendants")

// errPairCopySameDirectory 标记源项目已位于选定的目标目录。
var errPairCopySameDirectory = errors.New("item is already in the destination folder")

// copyPairLocalPaths 将一批本机文件复制到发起操作时的目标目录，在窗口线程汇报结果。
func (state *State) copyPairLocalPaths(view *sftpView, paths []string) bool {
	if view == nil || view.localBusy || view.lfolder.path == "" || len(paths) == 0 {
		return false
	}
	// 固定本次操作的目的地，交换栏位或重新选择设备均不改变在途复制。
	dir, device := view.lfolder.path, state.messages.SFTPWindow.Local
	paths = slices.Clone(paths)
	view.localBusy, view.errorText = true, ""
	view.status = fmt.Sprintf(state.messages.PairCopyingFmt, len(paths), dir)
	state.appendSFTPActivity(device, view.status, false)
	go func() {
		results := make([]error, len(paths))
		for i, source := range paths {
			results[i] = copyPairLocalItem(source, dir)
		}
		state.aiPost(func(s *State) {
			view.localBusy = false
			// 只刷新仍在查看目的目录的栏位，保留当前选区和新的导航请求。
			if view.lfolder.navigation.id == 0 && sameSFTPPath(true, view.lfolder.path, dir) {
				if _, ok := s.sftpSession(view); ok {
					s.refreshLocalDirectory(view)
				}
			}
			for _, site := range s.remotePair {
				if site.view != view && site.kind == pairLocal && site.folder().navigation.id == 0 && sameSFTPPath(true, site.folder().path, dir) {
					s.refreshLocalDirectory(site.view)
				}
			}

			copied := 0
			for i, err := range results {
				if err == nil {
					copied++
					continue
				}
				detail := s.localFileError(err)
				switch {
				case errors.Is(err, errPairCopyInside):
					detail = s.messages.PairCopyInside
				case errors.Is(err, errPairCopySameDirectory):
					detail = s.messages.SFTPErrMoveSame
				}
				view.errorText = paths[i] + " · " + detail
				s.appendSFTPActivity(device, view.errorText, true)
			}
			if copied > 0 {
				view.status = fmt.Sprintf(s.messages.SFTPCopiedCountFmt, copied, dir)
				s.appendSFTPActivity(device, view.status, false)
			} else {
				view.status = view.errorText
			}
		})
	}()
	return true
}

// copyPairLocalItem 在目标文件系统内准备完整副本，成功后以原名独占发布。
func copyPairLocalItem(source, destination string) (result error) {
	// 解析目标目录的别名，但保留源项目本身的符号链接语义。
	dir, err := filepath.EvalSymlinks(destination)
	if err != nil {
		return err
	}
	source = filepath.Clean(source)
	if !filepath.IsAbs(source) || filepath.Dir(source) == source {
		return os.ErrInvalid
	}
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if sameSFTPPath(true, filepath.Dir(source), dir) {
		return errPairCopySameDirectory
	}
	if info.IsDir() && (sameSFTPPath(true, source, dir) || isSFTPSubpath(true, source, dir)) {
		return errPairCopyInside
	}
	target := filepath.Join(dir, filepath.Base(source))
	if _, err := os.Lstat(target); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	stage, err := os.MkdirTemp(dir, ".OpenTerm-copy-*")
	if err != nil {
		return err
	}
	defer func() {
		// 只清理本次创建的临时目录；只读文件夹可能需要先恢复写权限。
		if err := os.RemoveAll(stage); err != nil {
			filepath.WalkDir(stage, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr == nil && (entry.IsDir() || entry.Type().IsRegular()) {
					return os.Chmod(path, 0700)
				}
				return walkErr
			})
			result = errors.Join(result, os.RemoveAll(stage))
		}
	}()
	tmp := filepath.Join(stage, "item")
	if err := copyPairLocalTree(source, tmp, info); err != nil {
		return err
	}
	// 即使另一项任务在复制过程中抢先创建了同名文件，也保留对方的内容。
	return publishPairLocalCopy(tmp, target)
}

// copyPairLocalTree 流式复制普通文件、递归复制目录，按原始目标重建符号链接。
func copyPairLocalTree(source, target string, info os.FileInfo) error {
	link, isLink, err := sftpclient.ReadLocalLink(source, info)
	if err != nil {
		return err
	}
	if isLink {
		return os.Symlink(link, target)
	}
	switch {
	case info.IsDir():
		if err := os.Mkdir(target, 0700); err != nil {
			return err
		}
		entries, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			child, err := entry.Info()
			if err != nil {
				return err
			}
			if err := copyPairLocalTree(filepath.Join(source, entry.Name()), filepath.Join(target, entry.Name()), child); err != nil {
				return err
			}
		}
	case info.Mode().IsRegular():
		in, err := os.Open(source)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		if err := errors.Join(err, out.Close()); err != nil {
			return err
		}
	default:
		return &os.PathError{Op: "copy", Path: source, Err: errors.ErrUnsupported}
	}
	// 先完成子项及内容写入，再恢复时间和权限，兼容只读目录。
	if err := os.Chtimes(target, info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	return os.Chmod(target, info.Mode().Perm())
}
