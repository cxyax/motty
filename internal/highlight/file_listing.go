package highlight

import (
	"bytes"
	"regexp"
)

const (
	// listingMode 描述 Unix 类型、九个权限位和可选的 ACL、扩展属性标记。
	listingMode = `[bcdlps-][r-][w-][xsS-][r-][w-][xsS-][r-][w-][xtT-][@.+]?`
	// listingSize 包含字节数、可读容量以及字符或块设备的主次设备号。
	listingSize = `(?:[0-9]+,[ \t]*[0-9]+|[0-9]+(?:[.,][0-9]+)?(?:[KMGTPEkmgtpe](?:i?B)?|B)?)`
	// listingMonth 对应 BSD 与 GNU 默认时间格式的英文月份缩写。
	listingMonth = `(?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)`
	// listingDay 限定月份前后的日期范围，避免将普通字段误当作日期。
	listingDay = `(?:0?[1-9]|[12][0-9]|3[01])`
	// listingClock 匹配长列表显示的小时和分钟。
	listingClock = `(?:[01][0-9]|2[0-3]):[0-5][0-9]`
	// listingCalendar 接受月份在前或日期在前的 ls 默认格式，新文件显示时钟，旧文件显示年份。
	listingCalendar = `(?:` + listingMonth + `[ \t]+` + listingDay + `|` + listingDay + `[ \t]+` + listingMonth + `)[ \t]+(?:` + listingClock + `|[0-9]{4})`
	// listingISO 接受 GNU long-iso 的日期时间以及 full-iso 额外提供的秒、时区。
	listingISO = `[0-9]{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12][0-9]|3[01])[ \t]+` + listingClock + `(?::[0-5][0-9](?:[.,][0-9]+)?[ \t]+[+-][0-9]{4})?`
)

// listingHeader 在定位文件名之前核对全部列，捕获日期以便沿用终端的日期配色。
var listingHeader = regexp.MustCompile(`^` + listingMode + `[ \t]+[0-9]+[ \t]+[^[:space:]]+[ \t]+[^[:space:]]+[ \t]+` + listingSize + `[ \t]+(` + listingCalendar + `|` + listingISO + `)[ \t]+`)

// MarkFileListing 为 BSD 或 GNU 的 ls 长列表补充权限、修改时间与文件名颜色，并返回是否填入了颜色。
// marks 与 line 共用字节坐标，已有的用户规则或预设颜色优先。
func MarkFileListing(line []byte, marks []Color) bool {
	// 绝大多数终端输出不以权限位开头，让普通行跳过正则匹配。
	if len(line) <= 10 || len(marks) < len(line) || (line[1] != 'r' && line[1] != '-') {
		return false
	}
	switch line[0] {
	case '-', 'b', 'c', 'd', 'l', 'p', 's':
	default:
		return false
	}
	match := listingHeader.FindSubmatchIndex(line)
	if match == nil {
		return false
	}
	// 屏幕缓存会把空白列补在行尾，文件名必须有实际内容。
	nameStart := match[1]
	name := bytes.TrimRight(line[nameStart:], " \t")
	if len(name) == 0 {
		return false
	}
	color := None
	switch line[0] {
	case 'd':
		color = Blue
	case 'l':
		color = Cyan
		// 链接行只标记链接自身，目标的实际类型无法从这一行得知。
		if arrow := bytes.Index(name, []byte(" -> ")); arrow >= 0 {
			name = name[:arrow]
		}
	case '-':
		// 大写 S 或 T 表示对应的执行权限缺失。
		if bytes.IndexAny(line[3:10], "xst") >= 0 {
			color = Green
		}
	}
	modeEnd := 10
	if line[modeEnd] != ' ' && line[modeEnd] != '\t' {
		modeEnd++
	}
	marked := fillListingColor(marks[:modeEnd], Yellow)
	if fillListingColor(marks[match[2]:match[3]], Blue) {
		marked = true
	}
	if color != None && fillListingColor(marks[nameStart:nameStart+len(name)], color) {
		marked = true
	}
	return marked
}

// fillListingColor 只为选中列中尚无匹配规则的字节添加颜色。
func fillListingColor(span []Color, color Color) bool {
	marked := false
	// 保留已命中的规则优先级，UTF-8 文件名直接使用原始字节范围。
	for i := range span {
		if span[i] == None {
			span[i] = color
			marked = true
		}
	}
	return marked
}
