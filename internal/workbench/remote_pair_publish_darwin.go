package workbench

import "golang.org/x/sys/unix"

// publishPairLocalCopy 将完成的本机副本改为正式名称，保留目标位置已有的项目。
func publishPairLocalCopy(source, target string) error {
	// 在同一文件系统中原子地检查名称并发布文件或目录。
	return unix.RenamexNp(source, target, unix.RENAME_EXCL)
}
