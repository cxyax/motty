package workbench

import (
	"crypto/rand"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"openterm/internal/desktop"
)

// errOverviewInput 表示输入在投递前校验失败，避免向部分主机仅发送半条命令。
var errOverviewInput = errors.New("invalid RDP broadcast input")

// validOverviewText 校验 RDP 后端可以完整键入的单行或多行文本。
func validOverviewText(value string) bool {
	// 与 RDP 的逐字符投递上限一致，允许脚本中的回车、换行和制表符。
	if strings.TrimSpace(value) == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 16<<10 {
		return false
	}
	for _, r := range value {
		if r == '\r' || r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return false
		}
	}
	return true
}

// overviewShellTag 在窗口线程为当前连接首次托管的命令行生成独立标识。
func (view *desktopView) overviewShellTag() string {
	// 重连会创建新的桌面实例，避免新连接继承上次命令行的关闭权限。
	if view.overviewShellID == "" {
		view.overviewShellID = "Motty-" + rand.Text()
	}
	return view.overviewShellID
}

// overviewIsShell 识别可由工作区管理生命周期的两个 Windows 命令行程序。
func overviewIsShell(value string) bool {
	// 带自定义参数的命令保持原样，仅托管用户显式选择的标准启动项。
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "cmd", "cmd.exe", "powershell", "powershell.exe":
		return true
	}
	return false
}

// overviewTaggedShell 把连接标识放入进程启动参数及窗口标题。
func overviewTaggedShell(value, tag string) string {
	// 通过启动参数识别进程，让窗口标题随用户操作变化后仍可精确关闭。
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(value)), "cmd") {
		return "cmd.exe /k title " + tag
	}
	return `powershell.exe -NoExit -Command "$Host.UI.RawUI.WindowTitle='` + tag + `'"`
}

// overviewChord 配对投递修饰键和字符键，字符发送出错后仍尝试释放修饰键。
func overviewChord(remote desktop.Session, modifier desktop.Key, letter rune) error {
	// 两次发送的错误都应保留，避免误报为远程已收到整个组合键。
	if err := remote.SendKey(desktop.KeyEvent{Key: modifier, Down: true}); err != nil {
		return err
	}
	err := tapOverviewKey(remote, desktop.KeyEvent{Rune: letter})
	return errors.Join(err, remote.SendKey(desktop.KeyEvent{Key: modifier}))
}

// closeOverviewShells 请求 Windows 关闭本次桌面连接托管的所有命令行。
func closeOverviewShells(remote desktop.Session, tag string) error {
	// 没有本连接的启动标识时，不能向设备投递进程操作。
	if tag == "" {
		return errOverviewInput
	}
	if err := overviewChord(remote, desktop.KeyMeta, 'r'); err != nil {
		return err
	}
	// Windows Run 异步取得焦点；等待期间若连接结束，放弃后续输入。
	select {
	case <-remote.Done():
		return errors.New("RDP connection closed")
	case <-time.After(750 * time.Millisecond):
	}
	// 只匹配同一登录会话、指定程序名与本连接标识，并排除本次查询进程自身。
	command := `powershell -nop -c "$s=(gps -Id $PID).SessionId;gcim Win32_Process -Filter ('SessionId='+$s)|? {$_.Name -in 'cmd.exe','powershell.exe' -and $_.ProcessId -ne $PID -and $_.CommandLine -like '*` + tag + `*'}|% {Stop-Process -Id $_.ProcessId}"`
	if err := remote.SendText(command); err != nil {
		return err
	}
	return tapOverviewKey(remote, desktop.KeyEvent{Key: desktop.KeyEnter})
}
