package workbench

import "golang.org/x/sys/windows"

// publishPairLocalCopy 将完成的本机副本改为正式名称，保留目标位置已有的项目。
func publishPairLocalCopy(source, target string) error {
	// MoveFile 接受宽字符路径，目标已经存在时直接返回失败。
	from, err := windows.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.MoveFile(from, to)
}
