//go:build !darwin && !linux && !windows

package workbench

import "os"

// publishPairLocalCopy 为其他平台使用独占硬链接发布文件，具体支持的项目类型由文件系统决定。
func publishPairLocalCopy(source, target string) error {
	// 成功后调用方清理临时名称，目标已存在时 Link 自身返回错误。
	return os.Link(source, target)
}
