package workbench

import (
	"net"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// pairServerAddress 区分可保存的 SFTP 地址和仅用于本次认证的密码。
type pairServerAddress struct {
	// target 保存登录账户、服务器和实际连接端口。
	target
	// directory 是链接指定的远程起始目录，留空时使用服务器默认目录。
	directory string
	// password 仅交给本次文件会话的认证流程。
	password string
}

// parsePairLink 读取 SFTP 链接或简写地址，并验证目录、账户与端口。
func parsePairLink(raw string) (pairServerAddress, bool) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "sftp://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "sftp" || u.ForceQuery || u.RawQuery != "" || strings.Contains(raw, "#") {
		return pairServerAddress{}, false
	}
	// URL 解析器处理转义和 IPv6 区域，端口及主机名沿用连接目录的校验规则。
	host, port, err := splitHostPort(u.Host)
	if err != nil || !validHost(host) || strings.HasSuffix(u.Host, ":") && (!strings.Contains(host, ":") || strings.Contains(u.Host, "]")) ||
		u.Path != "" && (!validSyncDirectory(u.Path) || len(u.Path) > 2048) {
		return pairServerAddress{}, false
	}
	a := pairServerAddress{target: target{host: host, port: defaultPort}}
	if !strings.Contains(host, ":") {
		a.host = strings.ToLower(host)
	}
	if port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return pairServerAddress{}, false
		}
		a.port = uint16(n)
	}
	if u.User != nil {
		a.user = u.User.Username()
		if a.user == "" || strings.ContainsFunc(a.user, unicode.IsControl) {
			return pairServerAddress{}, false
		}
		a.password, _ = u.User.Password()
	}
	if u.Path != "" {
		a.directory = path.Clean(u.Path)
	}
	return a, true
}

// savedURL 只序列化可重用的服务器地址和目录，排除一次性认证信息。
func (a pairServerAddress) savedURL() string {
	u := url.URL{Scheme: "sftp", Host: net.JoinHostPort(a.host, strconv.Itoa(int(a.port))), Path: a.directory}
	if a.user != "" {
		u.User = url.User(a.user)
	}
	return u.String()
}

// restorePairLinks 将磁盘中的链接转换为规范地址，忽略失效地址与重复项。
func restorePairLinks(saved []string) []string {
	var links []string
	seen := make(map[string]bool, len(saved))
	for _, raw := range saved {
		if a, ok := parsePairLink(raw); ok {
			link := a.savedURL()
			if !seen[link] {
				seen[link] = true
				links = append(links, link)
			}
		}
	}
	return links
}

// pairLinkHost 为手动链接复用已有主机的跳板、凭据和认证设置，未收录的地址使用临时主机。
func (state *State) pairLinkHost(a pairServerAddress) Host {
	var matched *Host
	for i := range state.hosts {
		host := &state.hosts[i]
		if host.isSSH() && !host.isLocal() && strings.EqualFold(host.Address, a.host) && host.Port == a.port &&
			(a.user == "" || a.user == state.login(*host)) {
			matched = host
			if host.supportsPairSFTP() {
				break
			}
		}
	}
	if matched != nil {
		host := *matched
		host.linkPassword = a.password
		return host
	}
	// 临时地址不插入主机库；使用与快速连接一致的默认 SSH 认证。
	host := Host{Address: a.host, User: a.user, Port: a.port, Label: a.host, Transfer: transferSFTP, linkPassword: a.password}
	host.finish()
	return host
}

// connectPairLink 验证手动地址，按用户选择保存后再连接到发起操作的栏位。
func (state *State) connectPairLink(side int, raw string, save bool) string {
	a, valid := parsePairLink(raw)
	if !valid {
		return state.messages.PairBadLink
	}
	return state.connectPairAddress(side, a, save)
}

// serverAddress 将顶部快速连接栏的完整链接或分项输入解析为同一种连接目标。
func (p *sftpConnectionForm) serverAddress() (pairServerAddress, bool) {
	if p.byURL {
		return parsePairLink(p.address.Text())
	}
	host, port := strings.TrimSpace(p.host.Text()), strings.TrimSpace(p.port.Text())
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if port == "" {
		port = "22"
	}
	dir := strings.TrimSpace(p.directory.Text())
	if !validHost(host) || dir != "" && !strings.HasPrefix(dir, "/") {
		return pairServerAddress{}, false
	}
	// 使用 URL 编码后走与粘贴链接相同的账户、端口及路径校验。
	u := url.URL{Scheme: "sftp", Host: net.JoinHostPort(host, port), Path: dir}
	if user := strings.TrimSpace(p.user.Text()); user != "" {
		u.User = url.User(user)
	}
	a, ok := parsePairLink(u.String())
	if !ok {
		return pairServerAddress{}, false
	}
	a.password = p.password.Text()
	return a, true
}

// connectPairAddress 统一处理两种输入方式的主机匹配、收藏及连接。
func (state *State) connectPairAddress(side int, a pairServerAddress, save bool) string {
	// 先检查协议及对端，再写入可复用地址。
	host := state.pairLinkHost(a)
	if !host.supportsPairSFTP() {
		return state.messages.PairUnsupported
	}
	if !state.pairHostAllowed(side, host) {
		return state.messages.PairPeerUsed
	}
	link := a.savedURL()
	// 若并发保存触发配置重载，在最新的收藏列表上重试一次。
	for attempt := 0; save && !slices.Contains(state.pairLinks, link) && attempt < 2; attempt++ {
		previous := state.pairLinks
		next := append(slices.Clone(previous), link)
		state.pairLinks = next
		if err := state.saveWithResult(); err != nil {
			// 若冲突已载入其他窗口的修改，保留重新载入的列表。
			if slices.Equal(state.pairLinks, next) {
				state.pairLinks = previous
			}
			return err.Error()
		}
	}
	if save && !slices.Contains(state.pairLinks, link) {
		return state.messages.ActionFeedback.ChangeSaveFailed
	}
	state.selectPairServer(side, host, a.directory)
	return ""
}
