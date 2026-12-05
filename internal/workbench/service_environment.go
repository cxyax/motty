package workbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"openterm/internal/datadir"
	"openterm/internal/netclient"
)

// openEnvironmentPicker 允许打开已有客户、默认环境或新的服务地址。
func (state *State) openEnvironmentPicker() {
	if state.options.OpenServiceEnvironment == nil || state.options.ServiceEnvironments == nil {
		return
	}
	// 在打开面板时读取一次索引，选择期间地址和列表序号保持一致。
	m := state.messages
	origins, err := state.options.ServiceEnvironments()
	if err != nil {
		state.showActionWarning(m.ServiceEnvironment, err.Error())
		return
	}
	state.openChoices(m.ServiceEnvironment, func(p *commandPalette) {
		p.add(m.EnvironmentNew, hitPaletteChoices.At(0))
		p.add(m.EnvironmentLocal, hitPaletteChoices.At(1))
		for i, origin := range origins {
			p.add(origin, hitPaletteChoices.At(i+2))
		}
	}, func(id gfx.ID) {
		if index := item(id); index == 0 {
			state.openForm(formDialog{title: m.EnvironmentNew, description: m.EnvironmentHint, submit: m.EnvironmentNew, test: testServiceEnvironment,
				run: func(state *State, form *formDialog) string {
					if strings.TrimSpace(form.value(0)) == "" {
						return m.EnvironmentURL
					}
					if err := state.options.OpenServiceEnvironment(form.value(0)); err != nil {
						return err.Error()
					}
					return ""
				}}, formField{label: m.EnvironmentURL, placeholder: "https://ops.example.com"})
		} else {
			origin := ""
			if index > 1 {
				origin = origins[index-2]
			}
			if origin != state.options.ServiceURL {
				if err := state.options.OpenServiceEnvironment(origin); err != nil {
					state.showActionWarning(m.ServiceEnvironment, err.Error())
				}
			}
		}
	})
}

// testServiceEnvironment 按用户请求检测服务，结果仅展示在发起检测的地址表单中。
func testServiceEnvironment(state *State, form *formDialog) string {
	address := form.value(0)
	origin, err := datadir.NormalizeService(address)
	if err != nil {
		return err.Error()
	}
	if origin == "" {
		return state.messages.EnvironmentURL
	}
	serial, mismatch := state.formSerial, state.messages.EnvironmentProbeMismatch
	// 固定检测内容与目标地址，后台请求完成后只更新仍在查看该地址的窗口。
	go func() {
		err := probeServiceOrigin(origin, mismatch)
		state.aiPost(func(current *State) {
			if current.modal != modalForm || current.formSerial != serial {
				return
			}
			if current.form.value(0) != address {
				current.form.testRunning = false
				current.clearFormTestStatus()
				return
			}
			current.finishFormTest(serial, err)
			if err == nil {
				current.form.testNote = origin + " · " + current.form.testNote
			}
		})
	}()
	return ""
}

// probeServiceOrigin 验证 OpenTerm 的存活、就绪和公开配置接口，不发送登录凭据。
func probeServiceOrigin(origin, mismatch string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	client := netclient.Client(0)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	for _, endpoint := range []string{"/health", "/health/ready", "/config"} {
		// 三步共用一个超时；响应限制大小，出错时报告对应接口。
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, origin+endpoint, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("%s: %w", endpoint, err)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, (256<<10)+1))
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", endpoint, err)
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: HTTP %d", endpoint, resp.StatusCode)
		}
		valid := false
		switch endpoint {
		case "/health":
			valid = strings.TrimSpace(string(data)) == "ok"
		case "/health/ready":
			valid = strings.TrimSpace(string(data)) == "ready"
		case "/config":
			// 仅验证公开能力，登录、云同步等配置继续由各自后端管理。
			var config struct {
				// API 记录服务器公布的端点配置。
				API map[string]json.RawMessage
				// Collections 记录公开的集合定义。
				Collections []json.RawMessage
				// Capabilities 记录该部署允许的认证方式。
				Capabilities struct {
					// PasswordLogin 表示公开配置支持密码登录。
					PasswordLogin bool
				}
			}
			valid = json.Unmarshal(data, &config) == nil && config.API != nil && config.Collections != nil && config.Capabilities.PasswordLogin
		}
		if len(data) > 256<<10 || !valid {
			return fmt.Errorf("%s: %s", endpoint, mismatch)
		}
	}
	return nil
}
