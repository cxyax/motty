package workbench

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	layoutcore "openterm/internal/workspace"
)

const (
	maxWorkspaceTemplateNameRunes = 80
	maxWorkspaceTemplateHosts     = layoutcore.MaxPanes
)

var (
	ErrWorkspaceTemplateName       = errors.New("workbench: workspace template needs a name")
	ErrWorkspaceTemplateHosts      = errors.New("workbench: workspace template needs 1 to 12 hosts")
	ErrWorkspaceTemplateHostID     = errors.New("workbench: workspace template host id is invalid")
	ErrWorkspaceTemplateDupID      = errors.New("workbench: workspace template host ids must be unique")
	ErrWorkspaceTemplateLayout     = errors.New("workbench: workspace template layout is invalid")
	ErrWorkspaceTemplateID         = errors.New("workbench: workspace template id is invalid")
	ErrWorkspaceSaveEmptyPane      = errors.New("workbench: workspace has an empty pane")
	ErrWorkspaceSaveMissingSession = errors.New("workbench: workspace pane has no session")
	ErrWorkspaceSaveMissingHost    = errors.New("workbench: workspace pane has no stable host reference")
	ErrWorkspaceSaveDuplicateHost  = errors.New("workbench: workspace panes repeat a host")
)

// WorkspaceCommand configures one SSH terminal within a workspace.
type WorkspaceCommand struct {
	Command string `json:"command"`
}

func (command WorkspaceCommand) normalized() WorkspaceCommand {
	command.Command = restoredSingleLineCommand(command.Command)
	return command
}

// workspaceMode 区分采用终端输入或远程桌面输入的工作区，旧模板默认为 SSH。
type workspaceMode string

const (
	workspaceSSH workspaceMode = ""
	workspaceRDP workspaceMode = "rdp"
)

// accepts 按工作区协议筛选可持久化的主机引用。
func (mode workspaceMode) accepts(host Host) bool {
	// 本地终端和命名 shell 继续走原有 SSH 工作区规则。
	if mode == workspaceRDP {
		return host.Protocol == protocolRDP && host.CatalogID != "" && validCatalogID(host.CatalogID)
	}
	return mode == workspaceSSH && workspaceHostEligible(host)
}

// catalog 返回此模式可启动的设备，保留调用方目录的原始顺序。
func (mode workspaceMode) catalog(hosts []Host) []Host {
	// 在副本上过滤，避免修改主机目录。
	return slices.DeleteFunc(slices.Clone(hosts), func(host Host) bool { return !mode.accepts(host) })
}

// workspaceModeOf 根据绑定会话识别现有工作区，也适用于重启恢复后的窗格。
func (state *State) workspaceModeOf(id layoutcore.WorkspaceID) workspaceMode {
	// 空窗格不决定协议，混合或纯终端工作区保持终端操作。
	mode := workspaceSSH
	for _, pane := range state.deck.Panes(id, nil) {
		if pane.SessionID == 0 {
			continue
		}
		s, ok := state.sessionByIDPointer(uint32(pane.SessionID))
		if !ok || s.host.Protocol != protocolRDP {
			return workspaceSSH
		}
		mode = workspaceRDP
	}
	return mode
}

// WorkspaceTemplate is the small, shareable definition of a saved workspace.
// It references catalog hosts, this computer's default local terminal, or one
// named local shell, and never contains credentials, sessions, or terminal
// state.
type WorkspaceTemplate struct {
	// Mode 决定恢复时使用的设备协议及广播界面。
	Mode     workspaceMode               `json:"mode,omitempty"`
	Commands map[string]WorkspaceCommand `json:"commands,omitempty"`
	ID       string                      `json:"id"`
	Name     string                      `json:"name"`
	HostIDs  []string                    `json:"host_ids"`
	// Layout is left out when it is zero. A record from before layouts existed
	// holds only Columns, and the save that projects such a record re-encodes
	// it; a zero kind has no name to write and would otherwise fail every save
	// for as long as that record is stored.
	Layout layoutcore.LayoutSpec `json:"layout,omitzero"`
	// Columns is read from files written before layouts existed, which stored
	// only a grid width. normalizeWorkspaceTemplate folds it into Layout.
	Columns uint8 `json:"columns,omitempty"`
}

// NewWorkspaceTemplate validates a new template and assigns its stable id.
func NewWorkspaceTemplate(name string, hostIDs []string, layout layoutcore.LayoutSpec) (WorkspaceTemplate, error) {
	template := WorkspaceTemplate{
		Name: name, HostIDs: slices.Clone(hostIDs), Layout: layout,
	}
	if err := template.validate(); err != nil {
		return WorkspaceTemplate{}, err
	}
	id, err := newWorkspaceTemplateID()
	if err != nil {
		return WorkspaceTemplate{}, err
	}
	template.ID = id
	return template, nil
}

// validate normalizes and checks every field except the id.
func (template *WorkspaceTemplate) validate() error {
	if template.Mode != workspaceSSH && template.Mode != workspaceRDP {
		return ErrWorkspaceTemplateHosts
	}
	if template.Mode == workspaceRDP {
		template.Commands = nil
	}
	template.Name = strings.TrimSpace(template.Name)
	if !validWorkspaceTemplateName(template.Name) {
		return ErrWorkspaceTemplateName
	}
	if len(template.HostIDs) == 0 || len(template.HostIDs) > maxWorkspaceTemplateHosts {
		return ErrWorkspaceTemplateHosts
	}
	if template.Layout.Validate(len(template.HostIDs)) != nil {
		return ErrWorkspaceTemplateLayout
	}
	seen := make(map[string]struct{}, len(template.HostIDs))
	for index, hostID := range template.HostIDs {
		hostID = strings.TrimSpace(hostID)
		if hostID != workspaceLocalTerminalRef {
			if _, shell := workspaceLocalShellRef(hostID); !shell && (!validCatalogID(hostID) || hostID == "") {
				return ErrWorkspaceTemplateHostID
			}
		}
		if _, exists := seen[hostID]; exists {
			return ErrWorkspaceTemplateDupID
		}
		seen[hostID] = struct{}{}
		template.HostIDs[index] = hostID
	}
	template.Commands = maps.Clone(template.Commands)
	for id, command := range template.Commands {
		command = command.normalized()
		if _, ok := seen[id]; !ok || id == workspaceLocalTerminalRef || command.Command == "" {
			delete(template.Commands, id)
		} else {
			template.Commands[id] = command
		}
	}
	if len(template.Commands) == 0 {
		template.Commands = nil
	}
	return nil
}

// Validate checks a template loaded from persistence, including its id.
func (template WorkspaceTemplate) Validate() error {
	_, err := normalizeWorkspaceTemplate(template)
	return err
}

// normalizeWorkspaceTemplate validates a stored template and returns the
// normalized value persistence should keep instead of discarding it.
func normalizeWorkspaceTemplate(template WorkspaceTemplate) (WorkspaceTemplate, error) {
	if !validWorkspaceTemplateID(template.ID) {
		return WorkspaceTemplate{}, ErrWorkspaceTemplateID
	}
	template.HostIDs = slices.Clone(template.HostIDs)
	if template.Layout.Kind == 0 && template.Columns != 0 {
		template.Layout = layoutcore.GridSpec(template.Columns)
	}
	template.Columns = 0
	if err := template.validate(); err != nil {
		return WorkspaceTemplate{}, err
	}
	return template, nil
}

func validWorkspaceTemplateID(id string) bool {
	if len(id) != len("ws_")+32 || !strings.HasPrefix(id, "ws_") {
		return false
	}
	_, err := hex.DecodeString(id[len("ws_"):])
	return err == nil
}

func newWorkspaceTemplateID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("workbench: generate workspace template id: %w", err)
	}
	return "ws_" + hex.EncodeToString(raw[:]), nil
}

func validWorkspaceTemplateName(value string) bool {
	return value != "" && utf8.RuneCountInString(value) <= maxWorkspaceTemplateNameRunes &&
		!strings.ContainsFunc(value, func(r rune) bool { return unicode.IsControl(r) })
}
