package notices

import (
	"embed"
	"io/fs"
	"strings"
)

// License 是 OpenTerm 继承自 Motty 的 Apache 2.0 许可证原文。
//
//go:embed LICENSE
var License string

// Attribution 保留上游署名，并说明 OpenTerm 的修改及品牌图稿来源。
//
//go:embed NOTICE
var Attribution string

// thirdPartyIndex 是第三方材料的概要，同时保留 OpenTerm 品牌图稿的许可原文。
//
//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyIndex string

// thirdPartyFiles 收集随应用分发的组件许可原件。独立 Go 模块的许可副本放在 assets/licenses。
//
//go:embed assets/fonts/LICENSE assets/licenses/*
//go:embed internal/completion/data/LICENSE.carapace internal/localshell/conpty/LICENSE.txt internal/localshell/conpty/NOTICE.md
//go:embed internal/mosh/LICENSE internal/mosh/NOTICE.md internal/rdpcore/LICENSE internal/rdpcore/NOTICE.md
//go:embed internal/workbench/icons/NOTICE internal/workbench/icons/browser/NOTICE internal/workbench/schemes/LICENSE
var thirdPartyFiles embed.FS

// ThirdParty 提供无需联网即可查阅的组件声明及其许可原文。
var ThirdParty = collectThirdParty()

// collectThirdParty 按文件路径依次附上各组件的声明，保留原件的署名和排版。
func collectThirdParty() string {
	var document strings.Builder
	document.WriteString(thirdPartyIndex)
	// 仅读取显式嵌入的发行材料，使独立运行的二进制文件也携带同样的原文。
	err := fs.WalkDir(thirdPartyFiles, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := thirdPartyFiles.ReadFile(path)
		if err != nil {
			return err
		}
		document.WriteString("\n\n" + path + "\n\n")
		document.Write(content)
		return nil
	})
	if err != nil {
		panic(err)
	}
	return document.String()
}
