//go:build darwin || windows || linux

package main

import (
	"os"
	"os/exec"
	"strings"

	"openterm/internal/datadir"
)

// selectLaunchEnvironment 在单实例转发之前确定客户环境，辅助命令继承父环境。
func selectLaunchEnvironment() error {
	origin := os.Getenv(datadir.ServiceVariable)
	// 只消费自己的前置参数，其余启动参数原样交给现有分发流程。
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--service-url=") {
		origin = strings.TrimPrefix(os.Args[1], "--service-url=")
		os.Args = append(os.Args[:1], os.Args[2:]...)
	}
	return datadir.SelectService(origin)
}

// openServiceEnvironment 通过独立进程打开或唤起环境，现有传输继续由原进程处理。
func openServiceEnvironment(value string) error {
	origin, err := datadir.NormalizeService(value)
	if err != nil {
		return err
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	// 新进程自行领取目标目录的实例锁，已经打开的环境收到普通唤起请求。
	child := exec.Command(executable, "--service-url="+origin)
	if err := child.Start(); err != nil {
		return err
	}
	return child.Process.Release()
}
