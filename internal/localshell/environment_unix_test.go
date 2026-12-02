//go:build !windows

package localshell

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// TestUnixTerminalColorDefaults 覆盖 macOS 文件类型着色的默认值及用户显式环境的优先级。
func TestUnixTerminalColorDefaults(t *testing.T) {
	standard := []string{"TERM=xterm-256color", "COLORTERM=truecolor"}
	mac := []string{"TERM=xterm-256color", "COLORTERM=truecolor", "CLICOLOR=1"}
	for _, tc := range []struct {
		// name 区分平台与颜色策略的来源。
		name string
		// goos 为创建本机 PTY 的平台。
		goos string
		// inherited 是父进程已经指定的设置。
		inherited []string
		// overrides 是调用方为会话单独提供的设置。
		overrides []string
		// want 列出应用在这两层配置之间应插入的默认环境。
		want []string
	}{
		{"default Darwin PTY", "darwin", nil, nil, mac},
		{"custom file colors", "darwin", []string{"LSCOLORS=exfxcxdx"}, nil, mac},
		{"inherited color policy", "darwin", []string{"CLICOLOR=0"}, nil, standard},
		{"explicit empty setting", "darwin", nil, []string{"CLICOLOR="}, standard},
		{"no color requested", "darwin", []string{"NO_COLOR=1"}, nil, standard},
		{"no color in session", "darwin", nil, []string{"NO_COLOR=1"}, standard},
		{"inherited dumb terminal", "darwin", []string{"TERM=dumb"}, nil, nil},
		{"session dumb terminal", "darwin", []string{"TERM=xterm"}, []string{"TERM=dumb"}, nil},
		{"session restores color terminal", "darwin", []string{"TERM=dumb"}, []string{"TERM=xterm"}, mac},
		{"other Unix", "linux", nil, nil, standard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// 仅允许添加列明的默认值，避免将强制颜色传给管道。
			if got := unixTerminalDefaults(tc.goos, tc.inherited, tc.overrides); !slices.Equal(got, tc.want) {
				t.Fatalf("terminal defaults = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestShellLocaleFillsOnlyAnEnvironmentThatNamesNoLocale(t *testing.T) {
	for _, test := range []struct {
		name string
		env  []string
		want []string
	}{
		{"nothing set", []string{"HOME=/tmp"}, []string{"HOME=/tmp", "LANG=C.UTF-8"}},
		{"empty settings", []string{"LANG=", "LC_CTYPE=", "HOME=/tmp"}, []string{"HOME=/tmp", "LANG=C.UTF-8"}},
		{"a locale", []string{"LANG=en_US.UTF-8"}, []string{"LANG=en_US.UTF-8"}},
		{"a character type", []string{"LC_CTYPE=zh_CN.UTF-8", "HOME=/tmp"}, []string{"LC_CTYPE=zh_CN.UTF-8", "HOME=/tmp"}},
		{"an explicit C locale", []string{"LC_ALL=C"}, []string{"LC_ALL=C"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := withUTF8Locale(slices.Clone(test.env)); !slices.Equal(got, test.want) {
				t.Fatalf("withUTF8Locale(%q) = %q, want %q", test.env, got, test.want)
			}
		})
	}
}

func TestShellEnvironmentOverridesInheritedValue(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://inherited:8080")
	shell, err := Start(Config{Shell: "/bin/sh", Args: []string{"-c", `printf 'proxy=%s' "$HTTP_PROXY"`}, Env: []string{"HTTP_PROXY="}, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	defer shell.Close()
	var output []byte
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		output = shell.Drain(output)
		if strings.Contains(string(output), "proxy=") {
			if strings.TrimSpace(string(output)) != "proxy=" {
				t.Fatalf("output = %q", output)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no proxy output: %q", output)
}
