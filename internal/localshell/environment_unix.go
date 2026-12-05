//go:build !windows

package localshell

import (
	"runtime"
	"strings"

	"openterm/internal/buildinfo"
)

// terminalTerm is the terminal type local shells are told they run in.
const terminalTerm = "xterm-256color"

// unixTerminalDefaults 声明本机 PTY 的颜色能力，并在 macOS 未指定颜色策略时开启 ls 的文件类型配色。
func unixTerminalDefaults(goos string, inherited, overrides []string) []string {
	defaults := []string{"TERM=" + terminalTerm, "COLORTERM=truecolor"}
	if goos != "darwin" {
		return defaults
	}
	// 会话配置优先于继承的终端类型；已存在的颜色策略（包括显式空值）由用户掌控。
	var term string
	hasColorPolicy := false
	for _, source := range [...][]string{inherited, overrides} {
		for _, entry := range source {
			name, value, ok := strings.Cut(entry, "=")
			if !ok {
				continue
			}
			switch name {
			case "TERM":
				term = value
			case "CLICOLOR", "NO_COLOR":
				hasColorPolicy = true
			}
		}
	}
	if term == "dumb" {
		return nil
	}
	if hasColorPolicy {
		return defaults
	}
	// CLICOLOR 让 BSD ls 仅在输出到终端时发出颜色，不向管道和文件强制写入转义序列。
	return append(defaults, "CLICOLOR=1")
}

// shellLocale is the locale a local shell starts in when the environment it
// inherits names none. It changes the character type only: messages, collation
// and number and date formatting stay those of the C locale, which is what the
// shell would otherwise get.
const shellLocale = "C.UTF-8"

// withUTF8Locale returns the environment a local shell starts in. A program
// opened from Finder or a desktop launcher is given no locale at all, so the C
// locale reaches the shell, and the tools it runs cannot tell a non-ASCII name
// from control characters: macOS ls prints "?" for every Chinese character of a
// file name. A shell whose environment names a locale is left alone: the user
// chose it, and a non-UTF-8 session can still be switched to UTF-8 explicitly.
func withUTF8Locale(environment []string) []string {
	named := false
	result := make([]string, 0, len(environment)+1)
	for _, entry := range environment {
		name, value, _ := strings.Cut(entry, "=")
		if name == "LC_ALL" || name == "LC_CTYPE" || name == "LANG" {
			if value == "" {
				continue // an empty setting selects the C locale: treat it as absent
			}
			named = true
		}
		result = append(result, entry)
	}
	if named {
		return result
	}
	return append(result, "LANG="+shellLocale)
}

// terminalEnvironment is the environment a local shell starts in. TERM,
// COLORTERM and TERM_PROGRAM describe the terminal the shell runs on, so the
// values inherited from whatever started this program are dropped: a shell
// opened from another terminal would otherwise report that terminal's identity,
// and a duplicate TERM_PROGRAM would keep the inherited one. extra is applied
// last, so the caller can override any of it.
func terminalEnvironment(inherited, extra []string) []string {
	environment := make([]string, 0, len(inherited)+len(extra)+4)
	for _, entry := range inherited {
		if name, _, _ := strings.Cut(entry, "="); terminalVariable(name) {
			continue
		}
		environment = append(environment, entry)
	}
	// 颜色策略尊重会话配置，终端身份始终由本程序提供。
	defaults := unixTerminalDefaults(runtime.GOOS, inherited, extra)
	if len(defaults) == 0 {
		// 用户选择 dumb 时保留终端类型，避免向应用声明颜色能力。
		defaults = []string{"TERM=dumb"}
	}
	environment = append(environment, defaults...)
	environment = append(environment,
		"TERM_PROGRAM="+buildinfo.TerminalProgram,
		"TERM_PROGRAM_VERSION="+buildinfo.Version,
	)
	return append(environment, extra...)
}

// terminalVariable reports whether name describes the terminal itself rather
// than the program's surroundings.
func terminalVariable(name string) bool {
	switch name {
	case "TERM", "COLORTERM", "TERM_PROGRAM", "TERM_PROGRAM_VERSION":
		return true
	}
	return false
}
