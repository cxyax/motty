// OpenTerm 对此文件作了修改。

package i18n

import "strings"

type HostGroupMessages struct {
	ExpandAll, CollapseAll                        string
	Actions, Rename, NewChild, Name, Save, Create string
	InvalidName, Conflict, Missing                string
	Move, Delete, Parent, TopLevel, Cycle         string
	Pin, Unpin, MoveUp, MoveDown                  string
	KeepParentFmt, KeepUngrouped                  string
}

// Language selects one catalog entry.
type Language uint8

const (
	English Language = iota
	Chinese
	TraditionalChinese
)

// String returns the BCP-ish tag for persistence or debugging.
func (language Language) String() string {
	switch language {
	case Chinese:
		return "zh-CN"
	case TraditionalChinese:
		return "zh-TW"
	default:
		return "en"
	}
}

// ChineseVariant picks the catalog a Chinese language tag reads: "zh-TW",
// "zh-Hant-HK" and a locale like "zh_TW.UTF-8" are Traditional, and a tag that
// names neither a script nor a Traditional region is Simplified. A script wins
// over a region, so "zh-Hans-TW" stays Simplified.
func ChineseVariant(tag string) Language {
	tag, _, _ = strings.Cut(strings.ToLower(tag), ".")
	for _, part := range strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' }) {
		switch part {
		case "hans":
			return Chinese
		case "hant":
			return TraditionalChinese
		}
	}
	for _, part := range strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' }) {
		switch part {
		case "tw", "hk", "mo":
			return TraditionalChinese
		}
	}
	return Chinese
}

// Messages is the complete set of user-visible workbench strings. Adding a
// language means adding one field initialization, not touching call sites.
type Messages struct {
	// WorkspaceSSHMode 标识使用 SSH 与本机终端的工作区模式。
	WorkspaceSSHMode string
	// WorkspaceRDPMode 标识使用远程桌面连接的工作区模式。
	WorkspaceRDPMode string
	// PairConnectionFields 供用户切换至分项填写的 SFTP 表单。
	PairConnectionFields string
	// PairBadParameters 说明分项填写的地址、端口或目录无效。
	PairBadParameters string
	// PairQuickMainDialog 提示先处理主窗口中的对话框。
	PairQuickMainDialog string
	// PairQuickUnavailable 提示文件视图暂时无法切换设备。
	PairQuickUnavailable string
	// PairDisconnectBusy 说明暂时占用文件连接的任务或文档。
	PairDisconnectBusy string
	// OverviewClicks 启用在所选实时桌面间同步单击。
	OverviewClicks string
	// OverviewPreviewHint 说明预览选择与进入远端的手势。
	OverviewPreviewHint string
	// OverviewClickHint 提示下一次单击会投递至选中的桌面。
	OverviewClickHint string
	// OverviewCommands 标识广播命令编辑区。
	OverviewCommands string
	// OverviewApps 标识软件启动与关闭操作区。
	OverviewApps string
	// OverviewFiles 标识工作区文件下发操作。
	OverviewFiles string
	// OverviewHistory 打开按目标机器查看的工作区历史。
	OverviewHistory string
	// OverviewNewline 在本地广播草稿光标处换行。
	OverviewNewline string
	// OverviewReturn 向选中远端发送独立回车键。
	OverviewReturn string
	// OverviewShellClose 关闭本次连接通过广播启动的命令行。
	OverviewShellClose string
	// OverviewAppName 提示输入远端应用名称或可执行文件路径。
	OverviewAppName string
	// OverviewPrepare 打开每台目标机器上的运行窗口。
	OverviewPrepare string
	// OverviewFileFolder 标识批量派送的远端目标目录。
	OverviewFileFolder string
	// OverviewFileCurrent 说明使用每台远端当前打开的目录。
	OverviewFileCurrent string
	// OverviewFileOpen 打开文件派送的目标目录。
	OverviewFileOpen string
	// OverviewFileConfirmOpen 确认运行窗口准备就绪。
	OverviewFileConfirmOpen string
	// OverviewFileChoose 选择本次下发的本地文件。
	OverviewFileChoose string
	// OverviewFileConfirmPaste 确认远端目录就绪并发送文件粘贴请求。
	OverviewFileConfirmPaste string
	// OverviewFileHint 提示文件请求需要由就绪的资源管理器接收。
	OverviewFileHint string
	// OverviewFileSent 显示已接收文件粘贴请求的机器数。
	OverviewFileSent string
	// OverviewFileFolderInvalid 解释批量打开目标目录所支持的路径。
	OverviewFileFolderInvalid string
	// OverviewFileBusy 提示上次文件操作仍在进行。
	OverviewFileBusy string
	// DesktopOverview 显示远程桌面总览。
	DesktopOverview string
	// OverviewTargets 显示已选广播目标数量。
	OverviewTargets string
	// OverviewCommand 标识将输入到所选桌面的文本。
	OverviewCommand string
	// OverviewType 将输入原样交给所选桌面。
	OverviewType string
	// OverviewSubmit 输入文本并发送回车。
	OverviewSubmit string
	// OverviewRun 提示用户在所选桌面出现运行框后继续。
	OverviewRun string
	// OverviewSent 显示输入已送达的会话数量。
	OverviewSent string
	// VNCSSHPortFmt VNC 误连 SSH 时显示目标和端口建议。
	VNCSSHPortFmt string
	// CommandGuide 打开本地命令手册。
	CommandGuide string
	// GuideInsert 将示例填入终端。
	GuideInsert string
	// GuideCopy 复制命令示例。
	GuideCopy string
	// EnvironmentProbeMismatch 表示服务检测返回的内容不符合预期。
	EnvironmentProbeMismatch string
	// RemotePair 标识侧栏及传输中心中的双栏 SFTP 文件传输页。
	RemotePair string
	// PairQuickConnect 打开文件传输的快速连接弹窗。
	PairQuickConnect string
	// PairTargetSide 标记本次连接的目标栏位。
	PairTargetSide string
	// PairRefreshBoth 刷新两侧目录或主机列表。
	PairRefreshBoth string
	// PairTargetLeft 标记左侧连接目标。
	PairTargetLeft string
	// PairTargetRight 标记右侧连接目标。
	PairTargetRight string
	// PairLeft 选择左侧的本机目录或文件服务器。
	PairLeft string
	// PairRight 选择右侧的本机目录或文件服务器。
	PairRight string
	// PairSearch 提示按名称或地址筛选可传输文件的设备。
	PairSearch string
	// PairNoMatch 在设备搜索没有结果时显示。
	PairNoMatch string
	// PairActivity 是双栏传输页底部的操作日志标题。
	PairActivity string
	// PairActivityEmpty 在当前窗口还没有文件操作时显示。
	PairActivityEmpty string
	// PairDirectoryFmt 记录实际打开的目录路径。
	PairDirectoryFmt string
	// PairToRight 从左侧向右侧排队复制。
	PairToRight string
	// PairToLeft 从右侧向左侧排队复制。
	PairToLeft string
	// PairOpenFolder 进入选中的本机或服务器目录。
	PairOpenFolder string
	// PairRejected 说明文件没有加入复制队列。
	PairRejected string
	// PairHostTransfer 标记主机页双选传输操作。
	PairHostTransfer string
	// PairSaveLink 说明地址收藏选项。
	PairSaveLink string
	// PairSavedLinks 标记已收藏的服务器。
	PairSavedLinks string
	// PairUnsupported 说明已有主机配置不能使用 SFTP。
	PairUnsupported string
	// PairPeerUsed 说明两端设备重复。
	PairPeerUsed string
	// PairBadLink 提示可接受的地址格式。
	PairBadLink string
	// PairSwap 标记交换两个传输端点及其浏览状态的操作。
	PairSwap string
	// PairCopyingFmt 在开始本机复制时说明项目数量与目标目录。
	PairCopyingFmt string
	// PairCopyInside 解释无法将本机目录复制到自身或其后代目录的原因。
	PairCopyInside string
	// ServiceEnvironment 选择独立数据环境。
	ServiceEnvironment string
	// EnvironmentLocal 进入默认数据范围。
	EnvironmentLocal string
	// EnvironmentNew 添加地址并打开客户环境。
	EnvironmentNew string
	// EnvironmentURL 客户环境地址输入标签。
	EnvironmentURL string
	// EnvironmentHint 说明切换环境后的窗口与数据行为。
	EnvironmentHint string

	AppLock        AppLockMessages
	RemoteLogs     RemoteLogMessages
	Mux            MuxMessages
	HostsPanel     HostsPanelMessages
	ActionFeedback ActionFeedbackMessages
	Monitor        MonitorMessages
	Dashboard      DashboardMessages
	FileWindow     FileWindowMessages
	SFTPWindow     SFTPWindowMessages
	Transfers      TransferCenterMessages
	// LocalProxy holds the compact SSH reverse-proxy panel.
	LocalProxy LocalProxyMessages
	// CodeEditor holds the code editor of the file window: find, replace and the
	// status line.
	CodeEditor CodeEditorMessages
	// AIPanel and AISettings hold the assistant's texts; see ai_panel.go and
	// ai_settings.go.
	AIPanel    AIPanelMessages
	AISettings AISettingsMessages
	// Tools holds the terminal tools' texts; see terminal_tools.go.
	Tools    ToolsMessages
	Toolbars ToolbarMessages
	// TerminalInput holds the terminal command and character-handling notices.
	TerminalInput TerminalInputMessages
	// PasteReview holds the multi-line paste confirmation's texts; see
	// paste_review.go.
	PasteReview PasteReviewMessages
	// Autofill holds the autofill rules' texts; see autofill.go.
	Autofill       AutofillMessages
	RuleManagement RuleManagementMessages
	// Credentials holds the saved passwords' texts; see credentials.go.
	Credentials CredentialMessages
	// ProxyProfiles holds the saved outbound proxy profiles' texts; see
	// proxy_profiles.go.
	ProxyProfiles ProxyProfileMessages
	// HostTags holds the host tag manager's texts; see host_tags.go.
	HostTags HostTagMessages
	// History holds the command history's texts; see history.go.
	History HistoryMessages
	// SessionLogs holds the local session-log page's texts; see session_logs.go.
	SessionLogs SessionLogsMessages
	// Completion holds the command completion's texts; see completion.go.
	Completion CompletionMessages
	// SSHSync holds the texts of the sync with the OpenSSH config; see ssh_sync.go.
	SSHSync SSHSyncMessages
	// Desktop holds the remote-desktop tabs' texts; see desktop.go.
	Desktop DesktopMessages
	WSL     WSLMessages
	// About holds the About page's texts; see about.go.
	About AboutMessages

	// Window and sections.

	// Navigation.
	NavHosts                  string
	NavWorkspaces             string
	NavKeychain               string
	NavProxies                string
	NavSnippets               string
	NavPortForwarding         string
	NavKnownHosts             string
	NavSettings               string
	NavDebug                  string
	NavSearch                 string
	SearchPlaceholder         string
	SearchClear               string
	CommandPaletteTitle       string
	CommandPalettePlaceholder string
	CommandPaletteEmpty       string
	CommandSwitchSessionFmt   string
	NewWindow                 string

	// Saved multi-host workspace templates.
	WorkspaceLibraryTitle                 string
	WorkspaceLibraryDescription           string
	WorkspaceLibraryEmpty                 string
	WorkspaceLibraryEmptySub              string
	WorkspaceEnter                        string
	WorkspaceOpenHint                     string
	WorkspaceTemplateActions              string
	WorkspaceTemplateEdit                 string
	WorkspaceTemplateDelete               string
	WorkspaceSingleHost                   string
	WorkspaceSingleColumn                 string
	WorkspaceColumnsFmt                   string
	WorkspaceLayoutMainRight              string
	WorkspaceLayoutMainBottom             string
	WorkspaceLayoutTabs                   string
	WorkspaceTemplateHostCountFmt         string
	WorkspaceTemplateMissingFmt           string
	WorkspaceTemplateMissingListFmt       string
	WorkspaceTemplateNoHosts              string
	WorkspaceTemplateApplyFailed          string
	WorkspaceNew                          string
	WorkspaceDraftTemporary               string
	WorkspaceDraftFixed                   string
	WorkspaceDraftTitleTemporary          string
	WorkspaceDraftTitleFixed              string
	WorkspaceDraftTitleEdit               string
	WorkspaceDraftDescription             string
	WorkspaceCommandField                 string
	WorkspaceCommandOrderHint             string
	WorkspaceCommandSave                  string
	WorkspaceCommandPending               string
	WorkspaceCommandRun                   string
	WorkspaceCommandCancel                string
	WorkspaceCommandInvalid               string
	WorkspaceDraftEditDescription         string
	WorkspaceDraftName                    string
	WorkspaceDraftNamePlaceholder         string
	WorkspaceDraftLocalGroup              string
	WorkspaceDraftHosts                   string
	WorkspaceDraftHostSearch              string
	WorkspaceDraftSelectedFmt             string
	WorkspaceDraftLimit                   string
	WorkspaceDraftColumns                 string
	WorkspaceDraftHostsRequired           string
	WorkspaceDraftEmptyPane               string
	WorkspaceDraftMissingSession          string
	WorkspaceDraftMissingHost             string
	WorkspaceDraftDuplicateHost           string
	WorkspaceLocalTerminalHint            string
	WorkspaceDraftNameRequired            string
	WorkspaceDraftLaunch                  string
	WorkspaceDraftSave                    string
	WorkspaceDraftSaveChanges             string
	WorkspaceDraftNoHosts                 string
	WorkspaceDraftSavedFmt                string
	WorkspaceDraftTemporaryName           string
	WorkspaceSaveMenu                     string
	WorkspaceSaveTitle                    string
	WorkspaceSaveDescriptionFmt           string
	WorkspaceSaveFailed                   string
	WorkspaceTemplateEditedFmt            string
	WorkspaceTemplateEditMissing          string
	WorkspaceTemplateDeleteTitle          string
	WorkspaceTemplateDeleteDescriptionFmt string
	WorkspaceTemplateDeleteConfirm        string
	WorkspaceTemplateDeleteFailed         string
	WorkspaceTemplateDeletedFmt           string
	WorkspaceTemplateDeleteMissing        string
	WorkspaceLayoutHint                   string
	WorkspaceTemplateLayoutHint           string
	WorkspaceLayoutStale                  string
	WorkspaceCardReorderHint              string
	WorkspaceBroadcastWaitingFmt          string
	WorkspacePaneTools                    string
	WorkspaceHeaderBroadcast              string
	WorkspaceHeaderBroadcastingFmt        string
	WorkspaceDraftPreview                 string
	WorkspaceDraftPreviewEmpty            string
	WorkspaceDraftTemporaryHint           string
	WorkspaceDraftFixedHint               string
	WorkspaceDraftRemoveFmt               string
	WorkspaceHeaderBack                   string
	WorkspaceHeaderConnectionFmt          string
	WorkspaceHeaderPendingFmt             string
	WorkspaceHeaderNeedsTwo               string
	WorkspaceHeaderEmptyFmt               string
	WorkspaceHeaderLayout                 string

	// Debug workspace: an editor surface for trying the framework's code editor.
	DebugTitle       string
	DebugDescription string

	// What the user is told when the saved state could not be loaded as it was.
	// The Fmt strings take the file names or versions named in persist.go.
	StateTooNewTitle                     string
	StateTooNewBodyFmt                   string
	StateUnreadableTitle                 string
	StateUnreadableBodyFmt               string
	StateNoticeOK                        string
	DevelopmentWorkspaceRestoreTitle     string
	DevelopmentWorkspaceRestoreFailedFmt string
	DevelopmentImportTitle               string
	DevelopmentImportBodyFmt             string
	DevelopmentImportAction              string
	DevelopmentImportEmpty               string
	DevelopmentImportKeep                string
	DevelopmentImportPasswords           string
	DevelopmentImportResume              string
	DevelopmentImportFailedFmt           string
	DevelopmentImportNotEmpty            string

	// The status-area icon and the panel beside it. TrayTooltipEmpty and
	// TrayTooltipFmt take the version; the format then takes the number of open
	// sessions.
	TrayTitle         string
	TrayEmpty         string
	TrayQuit          string
	TrayLocalTerminal string
	TrayShowWindow    string
	TrayCheckUpdates  string
	TrayTooltipFmt    string
	TrayTooltipEmpty  string
	// TrayHintTitle and TrayHintBody are the notification shown the first time
	// closing a window leaves the application running in the status area, which
	// is otherwise indistinguishable from quitting.
	TrayHintTitle string
	TrayHintBody  string

	// Optional app navigation and its window-bar button.
	HideAppNavigation, HideAppNavigationDescription, ShowAppNavigation string

	// Settings workspace.
	SettingsTitle                      string
	SettingsDescription                string
	SettingsLanguage                   string
	SettingsLanguageEnglish            string
	SettingsLanguageChinese            string
	SettingsLanguageTraditionalChinese string
	// InterfaceThemes 收纳窗口配色面板及其预设和颜色槽的可读名称。
	InterfaceThemes                        InterfaceThemeLabels
	SettingsAppearance                     string
	SettingsAppearanceSystem               string
	SettingsAppearanceDark                 string
	SettingsAppearanceLight                string
	SettingsAppearanceFollowTerminal       string
	SettingsTerminalScrollbarSize          string
	SettingsTerminalScrollbarThin          string
	SettingsTerminalScrollbarMedium        string
	SettingsTerminalScrollbarWide          string
	SettingsTransparency                   string
	SettingsTransparencyDescription        string
	SettingsD3D11Memory                    string
	SettingsD3D11MemoryDescription         string
	SettingsCorners                        string
	SettingsCornersRounded                 string
	SettingsCornersSquare                  string
	SettingsIconColor                      string
	SettingsIconColorDescription           string
	SettingsIconMint                       string
	SettingsIconBlue                       string
	SettingsIconRed                        string
	SettingsIconViolet                     string
	SettingsIconOrange                     string
	SettingsIconGraphite                   string
	SettingsTextSize                       string
	SettingsFontSmoothing                  string
	SettingsFontSmoothingDescription       string
	SettingsInterfaceFont                  string
	SettingsInterfaceFontDefault           string
	SettingsInterfaceFontUnsupportedFmt    string
	SettingsOutputAlerts                   string
	SettingsFileRenameOnClick              string
	SettingsFileRenameOnClickDescription   string
	SettingsOutputAlertsDescription        string
	SettingsTabOrientation                 string
	SettingsHorizontalTabWidth             string
	SettingsHorizontalTabWidthDescription  string
	SettingsTabDoubleClick                 string
	SettingsTabDoubleClickNone             string
	SettingsTabsHorizontal                 string
	SettingsTabsVertical                   string
	SettingsTabNumbers                     string
	SettingsTabNumberKeys                  string
	SettingsTabNumberKeysDescription       string
	SettingsTabsAutoHide                   string
	SettingsTabsAutoHideDescription        string
	SettingsTabsGrouping                   string
	SettingsTabsGroupingDescription        string
	SettingsSidebar                        string
	SettingsInterface                      string
	SettingsInterfaceConfirmTitle          string
	SettingsInterfaceConfirmBody           string
	SettingsInterfaceConfirm               string
	SettingsRestoreDefaults                string
	SettingsRestoreDefaultsTitle           string
	SettingsRestoreDefaultsBody            string
	SettingsInterfaceFull                  string
	SettingsInterfaceTerminalOnly          string
	SettingsInterfaceTerminalOnlyOn        string
	SettingsInterfaceTerminalOnlyOff       string
	SettingsSidebarHint                    string
	SettingsSidebarShownFmt                string
	SettingsSidebarShowAll                 string
	VerticalTabGroupCountFmt               string
	VerticalTabsPin                        string
	VerticalTabsAutoHide                   string
	VerticalTabsScrollbar                  string
	VerticalTabsResize                     string
	TabStripScrollbar                      string
	TabStripScrollLeft                     string
	TabStripScrollRight                    string
	SettingsNetworkProxy                   string
	SettingsNetworkProxyDescription        string
	SettingsNetworkProxySystem             string
	SettingsNetworkProxyDirect             string
	SettingsSSHBrowser                     string
	SettingsSSHBrowserDescription          string
	SettingsToolbarPosition                string
	SettingsToolbarPositionDescription     string
	SettingsToolbarPositionLeft            string
	SettingsToolbarPositionRight           string
	SettingsToastPosition                  string
	SettingsToastTopCenter                 string
	SettingsToastTopLeft                   string
	SettingsToastTopRight                  string
	SettingsToastBottomCenter              string
	SettingsToastBottomLeft                string
	SettingsToastBottomRight               string
	SettingsToolbarSize                    string
	SettingsToolbarSizeSmall               string
	SettingsToolbarSizeMedium              string
	SettingsToolbarSizeLarge               string
	SettingsTerminalOption                 string
	SettingsTerminalOptionDescription      string
	SettingsTerminalOptionText             string
	SettingsTerminalOptionMeta             string
	SettingsLocalShell                     string
	SettingsLocalShellDescription          string
	SettingsLocalShellEmpty                string
	SettingsLocalStartupCommands           string
	SettingsLocalStartupDescription        string
	SettingsLocalStartupCommand            string
	SettingsLocalStartupArgs               string
	SettingsLocalStartupArgsInvalid        string
	SettingsLocalStartupEdit               string
	SettingsLocalStartupSave               string
	SettingsLocalStartupInvalid            string
	LocalShellDefault                      string
	ShellEyeHide                           string
	ShellEyeShow                           string
	LocalShellChoose                       string
	LocalShellElevated                     string
	LocalTerminalElevated                  string
	Administrator                          string
	StatusElevatedFailedFmt                string
	SettingsTerminalFontSize               string
	SettingsTerminalFontFamily             string
	SettingsTerminalLigatures              string
	SettingsTerminalLigaturesDescription   string
	SettingsTerminalFontSystem             string
	SettingsTerminalFontClassic            string
	SettingsTerminalScrollback             string
	SettingsTerminalScrollbackDescription  string
	SettingsWorkspaceMaxPanes              string
	SettingsWorkspaceMaxPanesDescription   string
	SettingsConnectionTimeout              string
	SettingsDefaultSSHPort                 string
	SettingsDefaultSSHPortDescription      string
	SettingsDefaultSSHUsername             string
	SettingsDefaultSSHUsernameDescription  string
	SettingsConnectionTimeoutDescription   string
	SettingsConnectionKeepAlive            string
	SettingsConnectionKeepAliveOff         string
	SettingsConnectionReconnect            string
	SettingsConnectionReconnectDescription string
	SettingsConnectionReconnectOff         string
	SettingsConnectionReconnectThree       string
	SettingsConnectionReconnectForever     string
	SettingsCloseOnEnd                     string
	SettingsCloseOnEndKeep                 string
	SettingsCloseOnEndClean                string
	SettingsCloseOnEndAlways               string
	SettingsShare                          string
	SettingsShareDescription               string
	ConnShareRefusedFmt                    string
	PasswordSave                           string
	KeyPassphraseSave                      string
	PasswordSavedRefused                   string
	ShowSecret                             string
	HideSecret                             string
	SettingsGroupSecurity                  string
	SettingsVault                          string
	SettingsVaultDescriptionFmt            string
	SettingsVaultDescriptionLockedFmt      string
	SettingsVaultEmpty                     string
	SettingsVaultForgetAll                 string
	SettingsVaultConvert                   string
	VaultConvertDescription                string
	VaultNeedsConversion                   string
	VaultUnlockTitle                       string
	VaultUnlockLabel                       string
	VaultUnlockButton                      string
	VaultWrongPassword                     string
	VaultForgetTitle                       string
	VaultForgetDescription                 string
	VaultForgetConfirm                     string
	VaultSavedFmt                          string
	VaultSaveFailedFmt                     string
	VaultKeyLost                           string
	VaultTooLarge                          string
	VaultUnavailable                       string
	VaultCorruptFmt                        string
	VaultCleared                           string
	SettingsRestore                        string
	SettingsStartupRow                     string
	SettingsStartupEnable                  string
	SettingsStartupEnableDescription       string
	SettingsStartupDisabled                string
	SettingsStartupDescription             string
	SettingsStartupReuse                   string
	SettingsStartupReuseDescription        string
	SettingsStartupNone                    string
	SettingsStartupJoiner                  string
	SettingsStartupHostsCount              string
	SettingsSSHAgent                       string
	SettingsSSHAgentDescription            string
	SettingsSSHAgentUsingFmt               string
	SettingsSSHAgentMissing                string
	SettingsSSHAgentSystem                 string
	SettingsSSHAgentCustom                 string
	SettingsSSHAgentCustomTitle            string
	SettingsSSHAgentCustomDescription      string
	SettingsSSHAgentPathLabel              string
	SettingsSSHAgentPathPlaceholder        string
	SettingsSSHAgentPathRequired           string
	SettingsRestoreDescription             string
	SettingsRestoreOff                     string
	SettingsRestoreActive                  string
	SettingsRestoreAll                     string
	SettingsLocalStart                     string
	SettingsLocalStartDescription          string
	SettingsLocalStartRemember             string
	SettingsLocalStartHome                 string
	SessionRestoreNeedsYou                 string
	TipSFTPClose                           string
	TipFiles                               string
	TipFilesLocal                          string
	TipFilesDevice                         string
	SFTPInsertPath                         string
	MenuCut                                string
	MenuCopy                               string
	MenuFile                               string
	MenuEdit                               string
	MenuView                               string
	CopyHostAddress                        string
	CopyAddressAndPort                     string
	CopyConnectionName                     string
	CopyConnectionInfoWithPassword         string
	CopyInfoFieldName                      string
	CopyInfoFieldProtocol                  string
	CopyCredentialInfoConfirmTitle         string
	CopyCredentialConfirmDescriptionFmt    string
	CopyCredentialConfirmAction            string
	CopyCredentialCopiedAutoClearFmt       string
	CopyCredentialCleared                  string
	CopyCredentialMissing                  string
	MenuPaste                              string
	MenuPasteSelection                     string
	MenuSelectAll                          string
	MenuClearScreen                        string
	MenuClearScrollback                    string
	MenuResourceMonitor                    string
	LocalTerminal                          string
	LocalTerminalTitle                     string

	TipStatsStart                        string
	TipStatsStop                         string
	TipStatsRetry                        string
	TipRecordStart                       string
	TipRecordStop                        string
	SettingsTerminalClipboard            string
	SettingsTerminalClipboardDescription string
	SettingsTerminalClipboardBlock       string
	SettingsTerminalClipboardAsk         string
	SettingsTerminalClipboardAllow       string
	SettingsShortcuts                    string
	ShortcutsReset                       string
	ShortcutsTerminalPriority            string
	ShortcutsTerminalPriorityDescription string
	ShortcutsClearAll                    string
	ShortcutsDelete                      string
	ShortcutsCaptureTitle                string
	ShortcutsCaptureDescription          string
	ShortcutsConflictFmt                 string
	ShortcutsInvalid                     string
	ShortcutsAcceptInvalid               string
	ShortcutsTabNumberInvalid            string
	ShortcutsGlobalGroup                 string
	ShortcutGlobalToggle                 string
	ShortcutGlobalToggleDescription      string
	ShortcutsGlobalCaptureDescription    string
	ShortcutsGlobalInvalid               string
	ShortcutsGlobalUnsupported           string
	ShortcutsGlobalRegisterFailedFmt     string
	ShortcutCommandPalette               string
	ShortcutFind                         string
	ShortcutFilesPath                    string
	ShortcutCopy                         string
	ShortcutCut                          string
	ShortcutPaste                        string
	ShortcutNewTab                       string
	ShortcutDuplicateTerminal            string
	ShortcutTerminalFolder               string
	ShortcutLocalTerminal                string
	ShortcutCloseTab                     string
	ShortcutNextTab                      string
	ShortcutPreviousTab                  string
	ShortcutTabNumber                    string
	ShortcutClearScreen                  string
	ShortcutSelectAll                    string
	RecordingStart                       string
	RecordingStop                        string
	RecordingExport                      string
	RecordingStarted                     string
	RecordingStopped                     string
	RecordingExportedFmt                 string
	RecordingExportFailedFmt             string
	MenuOutputLogFile                    string
	MenuOutputLogStop                    string
	OutputLogFileTitle                   string
	OutputLogSecretNotice                string
	OutputLogStartedFmt                  string
	OutputLogStoppedFmt                  string
	OutputLogFailedFmt                   string
	RecordingOpen                        string
	RecordingInvalid                     string
	RecordingPlay                        string
	RecordingPause                       string
	RecordingPosition                    string
	RecordingSpeed                       string
	RecordingTruncated                   string

	// Toolbar and host table.
	NewHost          string
	NewGroup         string
	EditHost         string
	CopyHost         string
	CopyHostTo       string
	CopyHostAndEdit  string
	PasteHost        string
	DeleteHost       string
	MoveHostGroup    string
	HostGroupActions HostGroupMessages
	HostCatalog      HostCatalogMessages
	ExportHosts      string
	ImportCatalog    string
	ImportMenu       string
	Connect          string
	ColumnName       string
	HostsEmpty       string
	HostsEmptySub    string

	// OpenSSH config import.
	SSHConfigImport             string
	SSHConfigPickerTitle        string
	SSHConfigImportCanceled     string
	SSHConfigImportFailedFmt    string
	SSHConfigResultTitle        string
	SSHConfigSummaryFmt         string
	SSHConfigWarningsFmt        string
	SSHConfigNoWarnings         string
	SSHConfigDone               string
	SSHConfigWarningSourceFmt   string
	SSHConfigWarningHostFmt     string
	SSHConfigWarningIdentityFmt string
	SSHConfigWarningProxyFmt    string
	SSHConfigWarningMoreFmt     string

	// The import notes each host that came with a ProxyCommand: that command
	// would run on this computer, so it waits for the user to confirm it.
	SSHConfigProxyCommandFmt        string
	SSHConfigWarningProxyCommandFmt string

	// New Host dialog.
	DialogTitle             string
	EditHostTitle           string
	CopyHostTitle           string
	FieldLabel              string
	FieldLabelPlaceholder   string
	FieldAddress            string
	FieldAddressPlaceholder string
	FieldUser               string
	FieldUserPlaceholder    string
	FieldUserDefaultFmt     string
	FieldPassword           string
	FieldPasswordHint       string
	FieldPasswordKeepHint   string
	FieldPasswordCopyHint   string
	FieldAuthentication     string
	AuthAutomatic           string
	AuthPassword            string
	AuthPrivateKey          string
	AuthAgent               string
	AuthKerberos            string
	FieldIdentity           string
	AuthAllKeys             string
	AuthKeyUnavailable      string
	AuthImportKey           string
	FieldVNCPassword        string
	HostPasswordShared      string
	HostPasswordNotCarried  string
	FieldGroup              string
	FieldGroupPlaceholder   string

	// HostAgentHintFmt is the SSH agent help icon's tooltip on the host form:
	// which agent the SSH Agent choice will use, and where it is changed.
	HostAgentHintFmt     string
	HostAgentSystemUnset string
	HostAgentCustom      string

	// Encoding is the remote charset of a connection's shell; see the searchable
	// picker in the New/Edit Host dialog.
	FieldEncoding                        string
	FieldEncodingPlaceholder             string
	HostEncodingsEmpty                   string
	EncodingUTF8Default                  string
	FieldPort                            string
	FieldTags                            string
	FieldTagsPlaceholder                 string
	FieldHostNotes                       string
	FieldHostNotesPlaceholder            string
	HostTagsEmpty                        string
	HostGroupsEmpty                      string
	HostGroupCreatePrefix                string
	ErrHostGroupInvalid                  string
	HostTagsCreatePrefix                 string
	FieldIcon                            string
	FieldIconPlaceholder                 string
	IconsEmpty                           string
	FieldColor                           string
	FieldColorCustom                     string
	ColorPickerChoose                    string
	ColorPickerSV                        string
	ColorPickerHue                       string
	ColorPickerClear                     string
	ColorPickerApply                     string
	ColorPickerInvalid                   string
	ColorNone                            string
	ColorRandom                          string
	ColorGreen                           string
	ColorYellow                          string
	ColorOrange                          string
	ColorRed                             string
	ColorBlue                            string
	ColorPurple                          string
	ColorPink                            string
	ColorTeal                            string
	ErrHostColorInvalid                  string
	IconAuto                             string
	IconServer                           string
	IconTerminal                         string
	IconSerial                           string
	IconGlobe                            string
	IconKey                              string
	IconDesktop                          string
	ErrAddressRequired                   string
	ErrDeviceRequired                    string
	ErrGroupRequired                     string
	ErrAddressTaken                      string
	HostGroupDeleteRepeatFmt             string
	ErrPortInvalid                       string
	ErrHostTagsInvalid                   string
	ErrHostNotesInvalid                  string
	Cancel                               string
	AddHost                              string
	SaveHost                             string
	HostTest                             string
	HostTestRunning                      string
	HostTestNoAddress                    string
	HostTestBrokenRoute                  string
	HostTestConnectedFmt                 string
	HostTestHostKey                      string
	HostTestNoPassword                   string
	HostTestNeedsInput                   string
	HostTestKeyLocked                    string
	HostTestFailedFmt                    string
	HostTestTimeout                      string
	DeleteHostTitle                      string
	DeleteHostDescriptionFmt             string
	DeleteHostConfirm                    string
	HostDeleteBlockedProxyFmt            string
	HostDeleteBlockedForwardFmt          string
	HostDeleteBlockedSessionFmt          string
	HostDeletedFmt                       string
	HostUpdated                          string
	HostCopied                           string
	HostPastedFmt                        string
	HostCopiedToFmt                      string
	HostCopyLabelFmt                     string
	HostSelectionFmt                     string
	MoveGroupNone                        string
	MoveGroupNew                         string
	MoveGroupTitle                       string
	MoveGroupField                       string
	MoveGroupSubmit                      string
	HostMovedFmt                         string
	HostFilterAll                        string
	HostFilterMore                       string
	HostGroupDefault                     string
	HostCatalogPickerTitle               string
	HostCatalogImportFailedFmt           string
	HostCatalogImportedFmt               string
	HostCatalogExportedFmt               string
	HostCatalogExportFailedFmt           string
	HostCatalogExportTitle               string
	HostCatalogExportDescription         string
	HostCatalogExportPassword            string
	HostCatalogExportPasswordPlaceholder string
	HostCatalogExportEncrypted           string
	HostCatalogExportPlain               string
	HostCatalogErrPasswordEmpty          string
	HostCatalogImportPasswordTitle       string
	HostCatalogImportPasswordDescription string
	HostCatalogImportUnlock              string

	// Shown when the search box matches no saved host.
	NoMatches    string
	NoMatchesSub string

	// ErrBadTargetFmt reports typed text that is not a connection target; it
	// takes the text.
	ErrBadTargetFmt string

	// Per-host connection state shown in the host table.
	HostStateIdle       string
	HostStateConnecting string
	HostStateConnected  string
	HostStateFailed     string

	// Accessible names of the window-bar buttons and tabs. LabelTerminalFmt
	// names a terminal and takes its address.
	// LabelAboutProduct 是工具栏品牌入口的提示与无障碍名称。
	LabelAboutProduct    string
	LabelThemeToLight    string
	LabelThemeToDark     string
	LabelNewTab          string
	NewTabConnectTo      string
	MenuCloseOtherTabs   string
	MenuCloseTabsToRight string
	MenuCloseTabsBelow   string
	MenuDuplicateTab     string

	MenuDuplicateTerminal string
	// MenuMoveTabToNewWindow is the tab menu's choice that gives the tab a
	// window of its own; TabTearOffHint is what a drag says while the pointer is
	// out of every window and letting go would do the same.
	MenuMoveTabToNewWindow string
	TabTearOffHint         string
	MenuRenameTab          string
	MenuRenameTerminal     string
	MenuLockTab            string
	MenuUnlockTab          string

	MenuOpenSSHBrowser          string
	MenuCloseSSHBrowser         string
	SSHBrowserNotFound          string
	SSHBrowserStartFailed       string
	SSHBrowserAuto              string
	SSHBrowserChrome            string
	SSHBrowserEdge              string
	SSHBrowserChromium          string
	SSHBrowserChosenNotFoundFmt string

	// TabLockedHint is the tab's accessible description while it is protected.
	TabLockedHint                 string
	CloseLockedTabTitle           string
	CloseLockedTabDescriptionFmt  string
	CloseLockedTabsDescriptionFmt string
	CloseTabsTitleFmt             string
	CloseTabsDescription          string
	CloseTabsConfirm              string
	CloseRunningTitle             string
	CloseRunningDescription       string
	CloseRunningAsk               string // the "don't ask again" box
	MenuReconnect                 string
	MenuDisconnect                string
	ReconnectTitleFmt             string
	ReconnectDescription          string
	ReconnectConfirm              string
	DisconnectTitleFmt            string
	DisconnectDescription         string
	RDPDisconnectDescription      string
	RDPWindowSessionFmt           string
	DisconnectConfirm             string
	RenameTerminalTitle           string
	RenameTerminalPlaceholder     string
	RenameTabField                string
	RenameTabPlaceholder          string
	RenameTabSubmit               string
	ErrTabNameRequired            string
	NewTabAllHosts                string
	NewTabPickerPlaceholder       string
	NewTabPickerEmpty             string

	NewTabSortDefault          string
	NewTabWorkspacePlaceholder string
	NewTabSortRecent           string
	NewTabNeverConnected       string
	NewTabJustNow              string
	NewTabSecondsAgo           string
	NewTabMinutesAgo           string
	NewTabHoursAgo             string
	NewTabDaysAgo              string
	NewTabWeeksAgo             string
	NewTabMonthsAgo            string
	NewTabYearsAgo             string

	LabelCloseTab    string
	LabelTerminalFmt string
	// Names of the window's own minimize, maximize, restore and close buttons,
	// which Viva draws on Windows and Linux.
	LabelWindowMinimize string
	LabelWindowMaximize string
	LabelWindowRestore  string
	LabelWindowClose    string
	PanePrevious        string
	PaneNext            string
	PaneSplitHorizontal string
	PaneSplitVertical   string
	PaneSplitOtherHost  string
	PaneMaximize        string
	PaneRestore         string
	PaneMaximizeToggle  string
	PaneClose           string
	PaneResize          string

	// Saved-state problems, reported once at startup or after a failed save.
	StatusSaveFailedFmt          string
	StatusNewWindowFailedFmt     string
	StatusOpenURLFailedFmt       string
	StatusClipboardBlocked       string
	StatusClipboardCopied        string
	StatusClipboardFailedFmt     string
	StatusClipboardReadFailedFmt string

	// Connection and session failures. Fmt fields take one %s.
	ConnShellFailedFmt    string
	SessionEnded          string
	SessionEndedStatusFmt string
	SessionRestoredTitle  string
	SessionRestoredBody   string
	SessionReconnect      string
	SessionReconnectHint  string
	// SessionNoShellInput is shown when someone types into a tab whose shell is
	// gone: the keys go nowhere, so saying so is what keeps the keyboard from
	// looking broken.
	SessionNoShellInput     string
	ConnClosed              string
	ConnCanceled            string
	ConnRejected            string
	ConnFailedFmt           string
	ConnAuthFailed          string
	ConnAgentNoKey          string
	ConnTooManyAuthAttempts string
	ConnSkippedKeyFmt       string
	ConnChangedTitle        string
	ConnChangedBodyFmt      string
	ConnChangedTrustedFmt   string
	ConnChangedPresented    string
	ConnChangedHintFmt      string
	// ConnProbeRefused explains a close that the client's own optional probes
	// caused: the server permits only an interactive session, so the host was
	// kept to one and the retry can connect.
	ConnProbeRefused string

	// Host key and password prompts.
	HostKeyTitle                   string
	HostKeyDescriptionFmt          string
	HostKeyType                    string
	HostKeyFingerprint             string
	HostKeyChangedTitle            string
	HostKeyChangedDescriptionFmt   string
	HostKeySavedFingerprint        string
	HostKeyUpdateAndContinue       string
	HostKeyTrust                   string
	HostKeyOnce                    string
	HostKeyReject                  string
	HostKeyForget                  string
	HostKeyForgetHint              string
	PasswordTitle                  string
	VerificationTitle              string // a keyboard-interactive round with no password question
	PasswordDescription            string
	PasswordLabel                  string
	PasswordHint                   string
	PasswordHintUnsaved            string
	PasswordRetry                  string
	PasswordRetryFactor            string
	StatusConnectedFmt             string
	StatusConnectFailed            string
	ClipboardRequestTitle          string
	ClipboardRequestDescriptionFmt string
	ClipboardAllowOnce             string
	ClipboardAlwaysAllow           string

	// Status bar.
	StatusReadyIdle       string
	StatusSelected        string // prefix: host name follows
	StatusOpened          string // prefix: session title follows
	StatusReused          string // prefix: session title follows
	StatusHostAdded       string
	HostSaveFailedFmt     string
	HostSaveMissing       string
	HostEditSaveFailedFmt string
	StatusEditCanceled    string

	// OpenSSH known_hosts management.
	KnownHostsTitle                 string
	KnownHostsDescription           string
	KnownHostsSearchPlaceholder     string
	KnownHostsRefresh               string
	KnownHostsDelete                string
	KnownHostsRetrust               string
	KnownHostsColumnLine            string
	KnownHostsColumnHosts           string
	KnownHostsColumnFlags           string
	KnownHostsColumnType            string
	KnownHostsColumnFingerprint     string
	KnownHostsColumnComment         string
	KnownHostsEmpty                 string
	KnownHostsEmptySub              string
	KnownHostsNoMatches             string
	KnownHostsNoMatchesSub          string
	KnownHostsError                 string
	KnownHostsCountFmt              string
	KnownHostsFilteredCountFmt      string
	KnownHostsSelectedFmt           string
	KnownHostsPageFmt               string
	KnownHostsPerPage               string
	KnownHostsPrevious              string
	KnownHostsNext                  string
	KnownHostsLoadFailedFmt         string
	KnownHostsDeleteTitle           string
	KnownHostsDeleteDescriptionFmt  string
	KnownHostsDeleteConfirm         string
	KnownHostsDeleteFailedFmt       string
	KnownHostsDeletedFmt            string
	KnownHostsRetrustTitle          string
	KnownHostsRetrustDescriptionFmt string
	KnownHostsRetrustConfirm        string
	KnownHostsRetrustedFmt          string
	KnownHostsVerifyWarning         string

	// SSH identity management and private-key passphrase prompts.
	KeyTitle                    string
	KeyDescription              string
	KeyImport                   string
	KeyRemove                   string
	KeyMore                     string
	KeyColumnName               string
	KeyColumnType               string
	KeyColumnProtection         string
	KeyColumnCertificate        string
	KeyCertificate              string
	KeyCertificateTitle         string
	KeyCertificatePresent       string
	KeyCertificateAttachedFmt   string
	KeyCertificateInvalid       string
	KeyCertificateIgnoredFmt    string
	KeyColumnFingerprint        string
	KeyEmpty                    string
	KeyEmptySub                 string
	KeyCountFmt                 string
	KeyListScroll               string
	KeyUnavailable              string
	KeyUnencrypted              string
	KeyPassphraseProtected      string
	KeyEncryptedUnknown         string
	KeyImportTitle              string
	KeyImportCanceled           string
	KeyImportFailedFmt          string
	KeyInvalidFmt               string
	KeyImportedFmt              string
	KeyNothingImported          string
	KeySelected                 string
	KeyRemoved                  string
	KeyInUseFmt                 string
	KeyPassphraseTitle          string
	KeyPassphraseDescriptionFmt string
	KeyPassphraseLabel          string
	KeyPassphraseHint           string
	KeyPassphraseRetry          string
	KeyPassphraseSkip           string
	KeyUnlock                   string
	KeySavePassphrase           string
	KeySavePassphraseTitle      string
	KeySavePassphraseFmt        string
	KeySavePassphraseSubmit     string
	KeyPassphraseWrong          string
	KeyPassphraseSavedFmt       string
	KeyPassphraseRemovedFmt     string
	KeyPassphraseHostHint       string
	KeySecurityKey              string
	SecurityKeyPromptTitle      string
	SecurityKeyPromptLabel      string
	SecurityKeyPromptSubmit     string
	SecurityKeyPromptRequired   string
	SecurityKeyCancelled        string
	SecurityKeyWaiting          string
	SecurityKeyAgentRequired    string
	SecurityKeyAgentFailedFmt   string
	VaultForgetKeysFmt          string
	KeyAdd                      string
	KeyPaste                    string
	KeyGenerate                 string
	KeyCopyPublic               string
	KeyExport                   string
	KeyDeploy                   string
	KeyDeployTitle              string
	KeyDeployDescription        string
	KeyDeployDescriptionFmt     string
	KeyDeployDescriptionHint    string
	KeyDeploySwitch             string
	KeyDeploySwitchDescription  string
	KeyDeploySubmit             string
	KeyDeployClose              string
	KeyDeployStop               string
	KeyDeployWaiting            string
	KeyDeployCanceled           string
	KeyDeployInstalled          string
	KeyDeploySwitched           string
	KeyDeployHostUnsupported    string
	KeyDeployRouteUnsupported   string
	KeyDeployNotConfirmed       string
	KeyDeployCertUnsupported    string
	KeyDeployNotVerified        string
	KeyDeployChanged            string
	KeyDeployKeptCanceled       string
	KeyDeploySaveFailed         string
	KeyDeployVerifyHostKey      string
	KeyDeployVerifyTimeout      string
	KeyDeployVerifyFailed       string
	KeyDeployRemoteUnsupported  string
	KeyDeployNotRegular         string
	KeyDeployUnwritable         string
	KeyDeployHostKey            string
	KeyDeployNoPassword         string
	KeyDeployAuthFailed         string
	KeyDeployTimeout            string
	KeyDeployKeyUnavailable     string
	KeyDeployNoHosts            string
	KeyDeployFailed             string
	KeyExportTitle              string
	KeyExportedFmt              string
	KeyExportReadFailed         string
	KeyPasteTitle               string
	KeyPasteDescription         string
	KeyNameLabel                string
	KeyNamePlaceholder          string
	KeyTextLabel                string
	KeyTextPlaceholder          string
	KeyPasteSubmit              string
	KeyGenerateTitle            string
	KeyGenerateDescription      string
	KeyGenerateNamePlaceholder  string
	KeyGeneratePassphraseLabel  string
	KeyGenerateSubmit           string
	KeyNameRequired             string
	KeyInvalidTextFmt           string
	KeyDuplicateFmt             string
	KeyAddedFmt                 string
	KeyGeneratedFmt             string
	KeyGeneratedNotCopiedFmt    string
	KeyPublicCopiedFmt          string
	KeyPublicUnavailable        string
	KeyStoredIn                 string
	KeyDeleteTitle              string
	KeyDeleteDescriptionFmt     string
	KeyDeleteConfirm            string
	KeyDeletedFmt               string
	KeyEdit                     string
	KeyCopyPrivate              string
	KeyEditHostsFollowFmt       string
	KeyEditSubmit               string
	KeyEditReadFailed           string
	KeyPrivateCopiedFmt         string
	KeyEditedFmt                string
	KeyEditReplacedFmt          string
	KeyEditUnverified           string
	KeyShow                     string
	KeyHide                     string

	// Local SSH port forwarding.
	ForwardTitle                  string
	ForwardDescription            string
	ForwardAdd                    string
	ForwardRemove                 string
	ForwardStart                  string
	ForwardStop                   string
	ForwardColumnName             string
	ForwardColumnHost             string
	ForwardColumnListener         string
	ForwardColumnDestination      string
	ForwardColumnStatus           string
	ForwardEmpty                  string
	ForwardEmptySub               string
	ForwardCountFmt               string
	ForwardListScroll             string
	ForwardStopped                string
	ForwardStoppedError           string
	ForwardWaiting                string
	ForwardStarting               string
	ForwardRunningFmt             string
	ForwardRunningError           string
	ForwardTrafficFmt             string
	ForwardHostUnavailable        string
	ForwardConnectionClosed       string
	ForwardSelected               string
	ForwardAdded                  string
	ForwardRemoved                string
	ForwardStoppedStatus          string
	ForwardConnectingFmt          string
	ForwardStartingFmt            string
	ForwardStartedFmt             string
	ForwardStartFailedFmt         string
	ForwardDialogTitle            string
	ForwardDialogDescription      string
	ForwardFieldName              string
	ForwardFieldHost              string
	ForwardFieldType              string
	ForwardFieldBindAddress       string
	ForwardBindPlaceholder        string
	ForwardBindWarning            string
	ForwardModeLocal              string
	ForwardModeRemote             string
	ForwardModeSOCKS5             string
	ForwardModeHTTPConnect        string
	ForwardSOCKS5Hint             string
	ForwardHTTPConnectHint        string
	ForwardFieldLocalPort         string
	ForwardFieldRemotePort        string
	ForwardFieldDestination       string
	ForwardFieldDestinationPort   string
	ForwardFieldAutoStart         string
	ForwardAutoStartHelp          string
	ForwardFieldResume            string
	ForwardResumeHelp             string
	ForwardFieldViaShell          string
	ForwardViaShellHelp           string
	ForwardFieldRelay             string
	ForwardRelayPlaceholder       string
	ForwardRefusedHint            string
	ForwardRemoteRefusedHint      string
	ForwardRelayRefused           string
	ErrForwardRelayFmt            string
	ForwardDestinationPlaceholder string
	ForwardLocalDestinationHint   string
	ForwardRemoteListenerFmt      string
	ForwardCreate                 string
	ForwardEdit                   string
	ForwardEditDialogTitle        string
	ForwardSave                   string
	ForwardUpdated                string
	ErrForwardNameRequired        string
	ErrForwardHostRequired        string
	ErrForwardBindInvalid         string
	ErrForwardPortInvalid         string
	ErrForwardDestinationRequired string
	ErrForwardNameTaken           string
	ErrForwardLocalTaken          string
	ErrForwardRemoteTaken         string
	ErrForwardEditMissing         string
	ErrForwardHostMissing         string

	// SSH jump-host routing.
	ProxyTitle                       string
	ProxyDescription                 string
	ProxyAdd                         string
	ProxyEdit                        string
	ProxyStart                       string
	ProxyStop                        string
	ProxyRemove                      string
	ProxyColumnTarget                string
	ProxyColumnJump                  string
	ProxyColumnRoute                 string
	ProxyColumnStatus                string
	ProxyRunning                     string
	ProxyStopped                     string
	ProxyEmpty                       string
	ProxyEmptySub                    string
	ProxyCountFmt                    string
	ProxyListScroll                  string
	ProxySelected                    string
	ProxyAdded                       string
	ProxyStartedStatus               string
	ProxyStoppedStatus               string
	ProxyRemoved                     string
	ProxyDialogTitle                 string
	ProxyEditDialogTitle             string
	ProxyFieldTarget                 string
	ProxyFieldJump                   string
	ProxyCreate                      string
	ProxyRouteSave                   string
	ProxyUpdated                     string
	ErrProxyHostsRequired            string
	ErrProxyTargetRequired           string
	ErrProxyJumpRequired             string
	ErrProxySameHost                 string
	ErrProxyCycle                    string
	ErrProxyTargetTaken              string
	ErrProxyEditMissing              string
	ProxyFieldViaShell               string
	ProxyViaShellHelp                string
	ProxyFieldRelay                  string
	ProxyRelayPlaceholder            string
	ProxyRelayPreludeFmt             string
	ProxyRelayNoPrelude              string
	ProxyViaShellTag                 string
	ErrProxyRelay                    string
	ProxyBatchAssociate              string
	ProxyBatchAssociateTitle         string
	ProxyBatchSelectPlaceholder      string
	ProxyBatchCheckAll               string
	ProxyBatchUncheckAll             string
	ProxyBatchOverwrite              string
	ProxyBatchAssociatedCountFmt     string
	ProxyBatchUnbind                 string
	ProxyBatchUnboundCountFmt        string
	ProxyHubDevicesCountFmt          string
	ProxyHubToggleAll                string
	ProxyHubUnbindAll                string
	HostMenuSetJump                  string
	ProxyHubSelectJumpPrompt         string
	ProxyDeleteConfirmTitle          string
	ProxyDeleteConfirmPromptFmt      string
	ProxyBatchDeleteConfirmTitle     string
	ProxyBatchDeleteConfirmPromptFmt string
	ProxyBatchSelectedCountFmt       string
	ProxyBatchDelete                 string
	ProxyBatchStartAll               string
	ProxyBatchStopAll                string
	ProxyBatchClearSelection         string
	ProxyActionEdit                  string
	ProxyActionDelete                string
	ProxyColumnAction                string
	ConnDetailConnectingViaFmt       string
	// Host pickers shared by the jump-route and port-forwarding dialogs: the
	// placeholder of the search field and the row shown when nothing matches.
	HostPickerSearch    string
	HostPickerNoMatches string

	// SFTP remote-file page.
	SFTPFiles               string
	SFTPUp                  string
	SFTPRefresh             string
	SFTPDownload            string
	SFTPUpload              string
	SFTPUploadDirectory     string
	SFTPNewFile             string
	SFTPNewDirectory        string
	SFTPSudoEnable          string
	SFTPSudoTitle           string
	SFTPSudoDisable         string
	SFTPModeToggle          string
	SFTPSudoHint            string
	SFTPSudoPassword        string
	SudoPasswordPlaceholder string
	SudoSessionOnlyNote     string
	SudoConfirmEnable       string
	SFTPSudoBusy            string
	SudoCommandsEnable      string
	SudoCommandsTitle       string
	SudoCommandsDisable     string
	SudoCommandsHint        string
	DashboardSudoEnable     string
	DashboardSudoTitle      string
	DashboardSudoDisable    string
	DashboardSudoHint       string
	SFTPOpen                string
	SFTPRename              string
	SFTPMove                string
	SFTPDelete              string
	SFTPPermissions         string
	SFTPCancelTransfer      string
	SFTPLoading             string
	SFTPUnavailable         string
	SFTPCanceling           string
	SFTPCanceled            string
	SFTPSaveTitle           string
	SFTPSaveCanceled        string
	SFTPEmpty               string
	SFTPErrorFmt            string
	// SFTPErrorCopied confirms that clicking the panel's error line copied it;
	// SFTPErrorCopyHint is what the line's tooltip says a click does.
	SFTPErrorCopied   string
	SFTPErrorCopyHint string
	// SFTPDedicatedConnecting is the panel's status while the connection it
	// opens for itself because the session's transport refused another channel
	// is being made. SFTPDedicatedFailedFmt is why that connection did not come
	// up, and SFTPDedicatedCanceled says the user stopped it.
	SFTPDedicatedConnecting     string
	SFTPDedicatedFailedFmt      string
	SFTPDedicatedCanceled       string
	SFTPItemsFmt                string
	SCPItemsFmt                 string
	SFTPDownloadedFmt           string
	SFTPUploadTitle             string
	SFTPUploadCanceled          string
	SFTPUploadedFmt             string
	SFTPCopiedFmt               string
	SFTPCopiedCountFmt          string
	SFTPUploadDirectoryTitle    string
	SFTPDownloadDirectoryTitle  string
	SFTPTransferQueue           string
	SFTPQueuedFmt               string
	SFTPProgressFmt             string
	SFTPTransferDoneFmt         string
	SFTPTransferFailedFmt       string
	SFTPRetryTransfer           string
	SFTPOverwriteTitle          string
	SFTPOverwriteDescriptionFmt string
	SFTPOverwriteConfirm        string
	SFTPNewFileTitle            string
	SFTPFileName                string
	SFTPCreateFile              string
	SFTPErrFileRequired         string
	SFTPCreatingFileFmt         string
	SFTPFileCreatedFmt          string
	SFTPNewDirectoryTitle       string
	SFTPDirectoryName           string
	SFTPCreateDirectory         string
	SFTPErrDirectoryRequired    string
	SFTPErrDirectoryExists      string
	SFTPErrPermissionDenied     string
	SFTPErrReadOnlyLocation     string
	SFTPCreatingDirectoryFmt    string
	SFTPDirectoryCreatedFmt     string
	SFTPNewName                 string
	SFTPErrRenameInvalid        string
	SFTPErrNameEncodingFmt      string
	SFTPRenamingFmt             string
	SFTPRenamedFmt              string
	SFTPMoveTitle               string
	SFTPMoveDescription         string
	SFTPMoveDestination         string
	SFTPMoveSubmit              string
	SFTPErrMoveRequired         string
	SFTPErrMoveInvalid          string
	SFTPErrMoveSame             string
	SFTPErrMoveInside           string
	SFTPMovingFmt               string
	SFTPMovedFmt                string
	SFTPMovingCountFmt          string
	SFTPMovedCountFmt           string
	SFTPDeleteFileTitle         string
	SFTPDeleteDirectoryTitle    string
	SFTPDeleteSelectionTitle    string
	SFTPDeleteSelectionFmt      string
	SFTPDeleteSelectionPartial  string
	SFTPDeleteDescriptionFmt    string
	// SFTPDeleteFolderContentsFmt says a folder goes with everything inside it:
	// the panel deletes a folder's contents too, not only an empty folder.
	SFTPDeleteFolderContentsFmt string
	// SFTPDeletePartialHint follows a folder removal that failed or was
	// canceled: what was deleted before it stopped stays deleted.
	SFTPDeletePartialHint       string
	SFTPDeleteConfirm           string
	SFTPDeleteMethodLabel       string
	SFTPDeleteMethodHint        string
	SFTPDeleteMethodNormal      string
	SFTPDeleteMethodForce       string
	SFTPDeleteForceTitle        string
	SFTPDeleteForceDescription  string
	SFTPDeleteForceConfirm      string
	SFTPDeleteForcePartialFmt   string
	SFTPDeletingFmt             string
	SFTPDeletingCountFmt        string
	SFTPDeletingProgressFmt     string
	SFTPDeletedFmt              string
	SFTPDeletedCountFmt         string
	SFTPPermissionsTitle        string
	SFTPPermissionsDescription  string
	SFTPPermissionsRecursive    string
	SFTPPermissionsMode         string
	SFTPPermissionsSubmit       string
	SFTPPermissionsOwner        string
	SFTPPermissionsGroup        string
	SFTPPermissionsOthers       string
	SFTPPermissionsRead         string
	SFTPPermissionsWrite        string
	SFTPPermissionsExecute      string
	SFTPErrModeInvalid          string
	SFTPChangingPermissionsFmt  string
	SFTPPermissionsChangedFmt   string
	SFTPOwnership               string
	SFTPOwnershipTitle          string
	SFTPOwnershipDescription    string
	SFTPOwnershipNoMatches      string
	SFTPErrOwnershipRequired    string
	SFTPErrOwnershipInvalid     string
	SFTPChangingOwnershipFmt    string
	SFTPOwnershipChangedFmt     string
	SFTPEditOpeningFmt          string
	SFTPEditBack                string
	SFTPEditSave                string
	SFTPEditReload              string
	SFTPEditLabel               string
	SFTPEditSafety              string
	SFTPEditReady               string
	SFTPEditDirty               string
	SFTPEditSaving              string
	SFTPEditSaved               string
	SFTPEditReloading           string
	SFTPEditConflict            string
	SFTPEditDiscardTitle        string
	SFTPEditDiscardDescription  string
	SFTPEditDiscardConfirm      string
	SFTPEditReloadTitle         string
	SFTPEditReloadDescription   string
	SFTPEditConflictTitle       string
	SFTPEditConflictDescription string
	SFTPEditReloadConfirm       string

	SFTPChangingPermissionsCountFmt string
	SFTPPermissionsChangedCountFmt  string

	// SFTPDownloadConflictTitle and its descriptions ask what a download whose
	// local name is taken should do. The count variant names a whole selection.
	SFTPDownloadConflictTitle          string
	SFTPDownloadConflictDescriptionFmt string
	SFTPDownloadConflictCountFmt       string
	SFTPDownloadReplace                string
	SFTPDownloadKeepBoth               string

	// Opt-in remote resource monitoring in the terminal info bar.
	StatsMeasuring      string
	StatsUnsupported    string
	StatsUnavailable    string
	StatsCommandRefused string

	// Terminal find bar.
	TerminalFindLabel        string
	TerminalFindPlaceholder  string
	TerminalFindPrevious     string
	TerminalFindNext         string
	TerminalFindClose        string
	TerminalFindNoMatches    string
	TerminalFindCountFmt     string
	FindSettings             TerminalFindSettingsMessages
	TerminalFindTruncatedFmt string

	// The connection page shown until a shell speaks: one row per stage, each
	// with a line saying what is happening in it now.
	ConnStepConnect            string
	ConnStepHostKey            string
	ConnStepLogin              string
	ConnStepShell              string
	ConnDetailDialing          string
	ConnDetailDialingViaFmt    string
	ConnDetailJumpDialingFmt   string
	ConnDetailJumpKeyFmt       string
	ConnDetailJumpLoginFmt     string
	ConnDetailJumpReadyFmt     string
	ConnDetailServerFmt        string
	ConnDetailKnownHost        string
	ConnDetailKeyAskFmt        string
	ConnDetailAgent            string
	ConnDetailKeyPassphraseFmt string
	ConnDetailPasswordAsk      string
	ConnDetailMethodFmt        string
	ConnDetailShellOpening     string
	ConnDetailShellWaiting     string
	ConnNeedsYou               string
	ConnElapsedFmt             string
	ConnShowLog                string
	ConnShowProgress           string
	ConnClose                  string
	ConnRetry                  string
	ConnLegacyTLS              string
	ConnCancelReconnect        string
	ConnExportLog              string
	ConnReconnectWaitingFmt    string
	ConnReconnectTryingFmt     string
	ConnReconnectStoppedFmt    string
	ConnReconnectCanceled      string
	ConnExportedFmt            string
	ConnExportFailedFmt        string
	ConnChangedShort           string
}

// InterfaceThemeLabels 为窗口主题选择、颜色覆盖和恢复默认操作提供本地化标签。
type InterfaceThemeLabels struct {
	// Title 标记外观设置中编辑窗口配色的分组。
	Title string
	// Restore 指明回到当前明暗模式的 Motty 默认主题。
	Restore string
	// FollowHint 提示用户如何从跟随终端配色切换到手动编辑。
	FollowHint string
	// ProfileHintFmt 显示本次界面配色修改所作用的明暗模式。
	ProfileHintFmt string
	// Colors 依次命名主色、导航栏与背景颜色。
	Colors [3]string
	// ColorHints 依次说明主题色、导航栏颜色和背景色实际作用的界面区域。
	ColorHints [3]string
	// Presets 按 OpenTerm 预设目录顺序命名各主题。
	Presets [20]string
}

// English catalog.
// Chinese catalog.
// For returns the catalog for one language.
func For(language Language) Messages {
	switch language {
	case Chinese:
		messages := ChineseMessages
		messages.AIPanel, messages.AISettings, messages.Tools = chineseAIPanel, chineseAISettings, chineseTools
		messages.Toolbars = chineseToolbars
		messages.Autofill = chineseAutofill
		messages.RuleManagement = chineseRuleManagement
		messages.Credentials = chineseCredentials
		messages.ProxyProfiles = chineseProxyProfiles
		messages.HostTags = chineseHostTags
		messages.History = chineseHistory
		messages.Completion = chineseCompletion
		messages.SSHSync = chineseSSHSync
		messages.Desktop, messages.WSL = chineseDesktop, chineseWSL
		messages.About = chineseAbout
		return messages
	case TraditionalChinese:
		messages := TraditionalMessages
		messages.AIPanel, messages.AISettings, messages.Tools = traditionalAIPanel, traditionalAISettings, traditionalTools
		messages.Toolbars = traditionalToolbars
		messages.Autofill = traditionalAutofill
		messages.RuleManagement = traditionalRuleManagement
		messages.Credentials = traditionalCredentials
		messages.ProxyProfiles = traditionalProxyProfiles
		messages.HostTags = traditionalHostTags
		messages.History = traditionalHistory
		messages.Completion = traditionalCompletion
		messages.SSHSync = traditionalSSHSync
		messages.Desktop, messages.WSL = traditionalDesktop, traditionalWSL
		messages.About = traditionalAbout
		return messages
	default:
		messages := EnglishMessages
		messages.AIPanel, messages.AISettings, messages.Tools = englishAIPanel, englishAISettings, englishTools
		messages.Toolbars = englishToolbars
		messages.Autofill = englishAutofill
		messages.RuleManagement = englishRuleManagement
		messages.Credentials = englishCredentials
		messages.ProxyProfiles = englishProxyProfiles
		messages.HostTags = englishHostTags
		messages.History = englishHistory
		messages.Completion = englishCompletion
		messages.SSHSync = englishSSHSync
		messages.Desktop, messages.WSL = englishDesktop, englishWSL
		messages.About = englishAbout
		return messages
	}
}
