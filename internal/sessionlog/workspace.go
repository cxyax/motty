package sessionlog

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// WorkspaceAction 区分工作区中明确提交的操作，便于界面按当前语言显示。
type WorkspaceAction uint8

const (
	WorkspaceCommand    WorkspaceAction = iota + 1 // 广播一条命令并提交。
	WorkspaceText                                  // 仅向目标输入文本。
	WorkspaceShortcut                              // 投递组合键。
	WorkspaceTool                                  // 启动预设工具。
	WorkspaceClick                                 // 同步指针单击。
	WorkspaceFiles                                 // 向主机投递文件。
	WorkspaceCloseShell                            // 关闭命令行。
)

// WorkspaceOperation 是一台目标主机的一次投递快照，详情由调用方按隐私设置裁剪。
type WorkspaceOperation struct {
	// Scope 标识跨窗口保持一致的模板或临时工作区。
	Scope string
	// Workspace 保留操作发生时的工作区显示名。
	Workspace string
	// Host 保留接收此次投递的设备显示名。
	Host string
	// At 是用户发起本次操作的时间。
	At time.Time
	// Action 用于区分用户提交的各类操作。
	Action WorkspaceAction
	// Detail 是经隐私过滤的操作说明，已提交的命令可以跨行。
	Detail string
	// Delivered 只表示客户端投递成功，不代表远端执行成功。
	Delivered bool
}

// schemaWorkspace 为每台目标设备保留独立投递结果，使用行号稳定排列同一批记录。
const schemaWorkspace = `CREATE TABLE workspace_operations (
	id INTEGER PRIMARY KEY, scope TEXT NOT NULL, workspace TEXT NOT NULL,
	host TEXT NOT NULL, at INTEGER NOT NULL, action INTEGER NOT NULL,
	detail TEXT NOT NULL, delivered INTEGER NOT NULL
);
CREATE INDEX workspace_operations_scope_idx ON workspace_operations(scope, at DESC, id DESC);`

// appendWorkspace 将一次投递写入本机日志，同时按照会话日志的时间和数量上限淘汰旧记录。
func (s *Store) appendWorkspace(op WorkspaceOperation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.usable(); err != nil {
		return err
	}
	// 限制入库字段，拒绝协议字节、换行及未知动作。
	if err := validateKey("scope", op.Scope); err != nil {
		return err
	}
	if op.At.IsZero() || op.Action < WorkspaceCommand || op.Action > WorkspaceCloseShell {
		return ErrInvalidRecord
	}
	for _, field := range []*string{&op.Workspace, &op.Host} {
		value, err := boundedDisplay("workspace operation", *field)
		if err != nil {
			return err
		}
		*field = value
	}
	if op.Action == WorkspaceCommand {
		// 与桌面命令输入的 16K 字符上限一致，只允许脚本缩进及换行。
		if !utf8.ValidString(op.Detail) || utf8.RuneCountInString(op.Detail) > 16<<10 || strings.ContainsFunc(op.Detail, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\t'
		}) {
			return ErrInvalidRecord
		}
	} else {
		detail, err := boundedDisplay("detail", op.Detail)
		if err != nil {
			return err
		}
		op.Detail = detail
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec(`INSERT INTO workspace_operations(scope,workspace,host,at,action,detail,delivered) VALUES(?,?,?,?,?,?,?)`,
		op.Scope, op.Workspace, op.Host, op.At.UnixMilli(), op.Action, op.Detail, op.Delivered); err != nil {
		return err
	}
	// 数量上限按投递时间计算，较迟到达的结果也按原操作时间排序。
	if _, err = tx.Exec(`DELETE FROM workspace_operations WHERE at < ? OR id IN (
		SELECT id FROM workspace_operations ORDER BY at DESC, id DESC LIMIT -1 OFFSET ?)`,
		s.now().Add(-unfavoritedRetention).UnixMilli(), maxUnfavoritedRecords); err != nil {
		return err
	}
	return tx.Commit()
}

// redactWorkspaceCommands 响应命令历史清除，保留操作时间和投递状态，抹去所有命令正文。
func (s *Store) redactWorkspaceCommands() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.usable(); err != nil {
		return err
	}
	// 使用私有库的 secure_delete 设置清理命令副本。
	_, err := s.db.Exec(`UPDATE workspace_operations SET detail='' WHERE action=? AND detail<>''`, WorkspaceCommand)
	return err
}

// WorkspaceOperations 返回指定工作区的记录，传入空范围可查阅已关闭的临时工作区。
func (s *Store) WorkspaceOperations(scope string) ([]WorkspaceOperation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.usable(); err != nil {
		return nil, err
	}
	// 使用与界面一致的倒序，同毫秒的操作按落库顺序排列。
	rows, err := s.db.Query(`SELECT scope,workspace,host,at,action,detail,delivered FROM workspace_operations
		WHERE (? = '' OR scope = ?) ORDER BY at DESC, id DESC LIMIT ?`, scope, scope, maxUnfavoritedRecords)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []WorkspaceOperation
	for rows.Next() {
		var op WorkspaceOperation
		var millis int64
		if err := rows.Scan(&op.Scope, &op.Workspace, &op.Host, &millis, &op.Action, &op.Detail, &op.Delivered); err != nil {
			return nil, err
		}
		op.At = time.UnixMilli(millis)
		records = append(records, op)
	}
	return records, rows.Err()
}
