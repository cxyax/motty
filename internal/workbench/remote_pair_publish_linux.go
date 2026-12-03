package workbench

import "golang.org/x/sys/unix"

// publishPairLocalCopy 将完成的本机副本改为正式名称，保留目标位置已有的项目。
func publishPairLocalCopy(source, target string) error {
	// 由内核统一处理目标名称竞争，避免检查后覆盖。
	return unix.Renameat2(unix.AT_FDCWD, source, unix.AT_FDCWD, target, unix.RENAME_NOREPLACE)
}
