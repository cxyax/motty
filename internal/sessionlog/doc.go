// Package sessionlog keeps a local, bounded journal of connection lifecycles:
// when a session started, which host and account it was opened for, how it
// ended, and which lifecycle events happened in between.
//
// Privacy is the point of the package. The database is a separate SQLite file
// (0600 inside a 0700 directory) that is never part of a backup or a sync. Only
// typed, bounded display snapshots and known enum values are stored: there is no
// column for terminal bytes, credentials, authentication answers or arbitrary
// error text, and the write methods reject strings that hold control characters.
// Callers must pass the host/account they are willing to show on screen, never a
// raw server response.
//
// The store is local-only. It is safe for concurrent use: every method takes a
// mutex and the database uses a single connection. A broken or read-only file
// makes Open and the write methods return an error; callers must not treat that
// as fatal for the connection itself.
// SFTP records follow the file connection independently of a terminal sharing its SSH transport.
// 工作区投递结果也存在这份本地日志中，按工作区身份隔离，显式提交的命令可以保存已脱敏的多行正文。
package sessionlog
