// OpenTerm 对此文件作了修改。

package i18n

// AboutMessages 提供关于页的构建信息、离线版权文档和上游链接文案。
type AboutMessages struct {
	Title string // the settings category, and the page's title

	Tagline string

	// The facts of the build. BuildUnavailable stands in for the commit when
	// this copy was built without one.
	InfoTitle        string
	Version          string
	Platform         string
	Build            string
	BuildUnavailable string
	Runtime          string

	// Copying those facts for a bug report.
	CopyRow      string
	CopyAction   string
	CopiedAction string // the button's label once the facts are on the clipboard
	Copied       string

	// Notices 是离线版权文件分组的标题。
	Notices string
	// Attribution 标识随程序分发的上游署名文档。
	Attribution string
	// ThirdParty 标识依赖与素材的第三方声明。
	ThirdParty string
	// Read 是展开版权原文的按钮文字。
	Read string
	// Collapse 是收起当前文档的按钮文字。
	Collapse string
	// ProjectTitle 标识列出上游项目和框架的分组。
	ProjectTitle string
	// Repo 是上游 Motty 源码仓库的链接名称。
	Repo string
	// Viva 是桌面框架官网的链接名称。
	Viva string
}
