// Package sshconn dials an SSH server, optionally through SSH jump hosts, and
// walks every endpoint through host-key verification and authentication.
// The connection runs on its own goroutine; the UI reads Status snapshots and
// answers prompts through methods, so the window thread never blocks on the
// network.
package sshconn
