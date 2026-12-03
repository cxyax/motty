package highlight

import (
	"strings"
	"testing"
)

// TestFileListingColors 覆盖两类 ls 的列对齐、日期、文件类型与带空格的 UTF-8 名称。
func TestFileListingColors(t *testing.T) {
	longName := strings.Repeat("工程归档 ", 90) + "终稿"
	for _, tc := range []struct {
		// line 为原始输出，mode、date、name 是同一行中预期识别的三个字段。
		line, mode, date, name string
		// color 是文件名按文件类型应呈现的颜色。
		color Color
	}{
		{"drwx------@  63 gaoxin staff 2.0K Dec  2 09:28 Desktop    ", "drwx------@", "Dec  2 09:28", "Desktop", Blue},
		{"drwxr-xr-x   4 root wheel 128B Jul  3  2025 " + longName, "drwxr-xr-x", "Jul  3  2025", longName, Blue},
		{"lrwxr-xr-x 1 root wheel 11B Aug 17  2025 etc -> private/etc", "lrwxr-xr-x", "Aug 17  2025", "etc", Cyan},
		{"-rwsr-xr--. 1 root wheel 16384 2026-12-02 20:12 run backup", "-rwsr-xr--.", "2026-12-02 20:12", "run backup", Green},
		{"-rw-r-Sr--+ 1 user staff 8.5MiB 17 Aug  2025 notes", "-rw-r-Sr--+", "17 Aug  2025", "notes", None},
		{"crw-rw-rw- 1 root tty 5,  0 2026-12-02 20:12:07.123 +0800 tty", "crw-rw-rw-", "2026-12-02 20:12:07.123 +0800", "tty", None},
	} {
		// 核对逐字节颜色，包括仅为链接名着色、跳过箭头和目标的情况。
		marks := make([]Color, len(tc.line))
		if !MarkFileListing([]byte(tc.line), marks) {
			t.Fatalf("未识别长列表行 %q", tc.line)
		}
		dateStart := strings.Index(tc.line, tc.date)
		dateEnd := dateStart + len(tc.date)
		nameStart := dateEnd + strings.Index(tc.line[dateEnd:], tc.name)
		for i, observed := range marks {
			want := None
			switch {
			case i < len(tc.mode):
				want = Yellow
			case i >= dateStart && i < dateEnd:
				want = Blue
			case i >= nameStart && i < nameStart+len(tc.name):
				want = tc.color
			}
			if observed != want {
				t.Fatalf("%q 字节 %d 的颜色为 %v，期望 %v", tc.line, i, observed, want)
			}
		}
	}
}

// TestFileListingRejectsOtherOutput 确认日志、残缺行和失配的元数据不会触发文件列表着色。
func TestFileListingRejectsOtherOutput(t *testing.T) {
	for _, line := range []string{
		"", "total 17", "root@host ~ % ll", "drwxr-xr-x by itself", "error drwxr-xr-x 1 root wheel 128B Dec  2 20:12 bin",
		"drwxr-xr-z 1 root wheel 128B Dec  2 20:12 bin", "drwxr-xr-x one root wheel 128B Dec  2 20:12 bin",
		"drwxr-xr-x 1 root wheel many Dec  2 20:12 bin", "drwxr-xr-x 1 root wheel 128B Dec 32 20:12 bin",
		"drwxr-xr-x 1 root wheel 128B Dec  2 25:12 bin", "drwxr-xr-x 1 root wheel 128B Dec  2 20:12    ",
	} {
		if MarkFileListing([]byte(line), make([]Color, len(line))) {
			t.Fatalf("误将 %q 识别成文件列表", line)
		}
	}
}

// TestFileListingPreservesRuleColors 确认已有规则优先，并且再次补色时能正确报告没有变化。
func TestFileListingPreservesRuleColors(t *testing.T) {
	line := []byte("drwxr-xr-x 2 root wheel 4096 Dec  2 20:12 error logs")
	marks := make([]Color, len(line))
	Compile([]Rule{{Pattern: "error", Color: Red}}).Mark(line, marks)
	if !MarkFileListing(line, marks) || MarkFileListing(line, marks) {
		t.Fatal("首次处理应补齐颜色，重复处理应保留现有颜色")
	}
	start := strings.Index(string(line), "error")
	for i := start; i < start+len("error"); i++ {
		if marks[i] != Red {
			t.Fatal("目录类型颜色覆盖了用户规则")
		}
	}
}
