package datadir

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"openterm/internal/buildinfo"
)

// ServiceVariable 让从同一环境启动的辅助进程找到相同的数据目录。
const ServiceVariable = "MOTTY_SERVICE_URL"

// serviceDirectory 集中存放客户环境，与历史默认配置并列。
const serviceDirectory = "service-environments"

// activeService 保存启动阶段选定的规范地址，启动完成后只读。
var activeService string

// NormalizeService 将 HTTP(S) 服务根地址转换为稳定的环境标识，空值表示默认环境。
func NormalizeService(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	// 只把网络位置写入环境索引，拒绝账号、查询参数、路径和无效端口。
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || u.ForceQuery || u.RawQuery != "" || strings.Contains(raw, "#") ||
		(u.EscapedPath() != "" && u.EscapedPath() != "/") || strings.HasSuffix(u.Host, ":") {
		return "", errors.New("expected an HTTP(S) service origin, e.g. https://ops.example.com")
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", errors.New("service port must be between 1 and 65535")
		}
		port = strconv.Itoa(number)
	}
	// 等价的默认端口和 IPv6 写法必须命中同一个客户环境。
	if ip := net.ParseIP(host); ip != nil {
		host = ip.String()
	} else if strings.ContainsAny(host, ":[]%") {
		return "", errors.New("invalid service hostname")
	}
	if port != "" && !(port == "80" && u.Scheme == "http") && !(port == "443" && u.Scheme == "https") {
		host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return u.Scheme + "://" + host, nil
}

// serviceKey 计算客户环境的目录名，避免把地址作为文件路径拼接。
func serviceKey(origin string) string {
	// 使用完整摘要，使同一服务跨平台都能使用相同的目录名称。
	sum := sha256.Sum256([]byte(origin))
	return hex.EncodeToString(sum[:])
}

// serviceRoot 从显式、便携或系统配置根目录定位客户环境集合。
func serviceRoot() (string, error) {
	base := baseLocation().Dir
	if base == "" {
		// 默认环境继续读取原目录，只有命名环境才进入其子目录。
		dir, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(dir, buildinfo.DataName)
	}
	return filepath.Abs(filepath.Join(base, serviceDirectory))
}

// ServiceOrigins 返回本机已登记的客户地址，为环境选择器提供候选项。
func ServiceOrigins() ([]string, error) {
	root, err := serviceRoot()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var origins []string
	for _, entry := range entries {
		// 只接受文件内容和目录标识对应的记录，忽略未完成初始化的目录。
		if !entry.IsDir() || len(entry.Name()) != sha256.Size*2 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, entry.Name(), "origin"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		value, err := NormalizeService(string(data))
		if err == nil && value != "" && serviceKey(value) == entry.Name() {
			origins = append(origins, value)
		}
	}
	slices.Sort(origins)
	return origins, nil
}

// SelectService 在领取进程实例前选择数据目录，成功后辅助进程继承相同地址。
func SelectService(raw string) error {
	origin, err := NormalizeService(raw)
	if err != nil {
		return err
	}
	var location Location
	if origin != "" {
		root, err := serviceRoot()
		if err != nil {
			return err
		}
		location = Location{Dir: filepath.Join(root, serviceKey(origin)), Portable: baseLocation().Portable}
		if err := os.MkdirAll(location.Dir, 0700); err != nil {
			return err
		}
		// 每个地址有独立的索引文件，多客户并行启动时不会争写一份总表。
		record := filepath.Join(location.Dir, "origin")
		data, err := os.ReadFile(record)
		switch {
		case errors.Is(err, os.ErrNotExist):
			if err := writeServiceOrigin(record, origin); err != nil {
				return err
			}
		case err != nil:
			return err
		case strings.TrimSpace(string(data)) != origin:
			return fmt.Errorf("service identity does not match %s", record)
		}
	}
	if err := os.Setenv(ServiceVariable, origin); err != nil {
		return err
	}
	activeService, serviceLocation = origin, location
	return nil
}

// writeServiceOrigin 原子发布服务地址，避免其他窗口读到写入一半的地址。
func writeServiceOrigin(record, origin string) error {
	file, err := os.CreateTemp(filepath.Dir(record), ".origin-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	// 关闭并检查临时文件后才让环境选择器看到完整记录。
	_, writeErr := file.WriteString(origin + "\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), record)
}

// ServiceURL 返回当前进程的服务环境标识，用于窗口标题和切换入口。
func ServiceURL() string {
	// 默认环境使用空标识，沿用既有配置和凭据。
	return activeService
}

// serviceLocation 是当前客户环境固定的数据目录和便携属性。
var serviceLocation Location

// ServiceKeyForDir 返回环境专属的系统密钥库命名空间。
func ServiceKeyForDir(dir string) string {
	// 普通和历史自定义目录沿用既有密钥项，客户环境按地址摘要独立取钥。
	if filepath.Base(filepath.Dir(dir)) == serviceDirectory {
		key := filepath.Base(dir)
		if digest, err := hex.DecodeString(key); err == nil && len(digest) == sha256.Size {
			return key
		}
	}
	return ""
}
