package i18n

// WorkspaceHistoryCopy 提供工作区操作记录的筛选项、动作名称和客户端投递状态。
type WorkspaceHistoryCopy struct {
	// All 是跨工作区筛选器的标签。
	All string
	// Current 是单个工作区筛选器的标签。
	Current string
	// Empty 是当前范围尚未记录操作时的提示。
	Empty string
	// Sent 表示客户端已成功投递输入。
	Sent string
	// Failed 表示客户端投递失败。
	Failed string
	// Hidden 代替未允许保存或包含敏感信息的正文。
	Hidden string
	// TextLength 仅展示普通文本的字符数。
	TextLength string
	// Expand 显示折叠命令的完整正文。
	Expand string
	// Actions 依次对应会话日志的命令、文本、快捷键、工具、点击、文件和关闭命令行动作。
	Actions [8]string
}

// WorkspaceHistoryLabels 根据当前语言生成工作区历史界面使用的文案。
func WorkspaceHistoryLabels(language Language) WorkspaceHistoryCopy {
	// 各语言沿用相同的动作顺序，日志中只保存语言无关的动作编号。
	switch language {
	case Chinese:
		return WorkspaceHistoryCopy{"全部工作区", "当前工作区", "此范围内还没有操作记录", "已投递", "投递失败", "正文已隐藏", "%s 个字符", "展开详情", [8]string{"", "执行命令", "输入文本", "快捷键", "打开应用", "单击", "文件下发", "关闭命令行"}}
	case TraditionalChinese:
		return WorkspaceHistoryCopy{"全部工作區", "目前工作區", "此範圍內尚無操作記錄", "已傳送", "傳送失敗", "內容已隱藏", "%s 個字元", "展開詳情", [8]string{"", "執行命令", "輸入文字", "快速鍵", "開啟應用程式", "按一下", "檔案派送", "關閉命令列"}}
	default:
		return WorkspaceHistoryCopy{"All workspaces", "Current workspace", "No operations in this scope", "Delivered", "Delivery failed", "Contents hidden", "%s characters", "Show details", [8]string{"", "Run command", "Type text", "Shortcut", "Open application", "Click", "Send files", "Close shell"}}
	}
}
