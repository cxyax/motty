// Package rdp implements desktop.Session over rdpcore. It translates Windows desktop
// frames, input and server repaint requests for the workbench. See docs/remote-desktop.md.
// Workspace file distribution uses the negotiated clipboard channel and the session's own keyboard input.
// Clipboard sharing may be enabled or disabled while the connection remains open.
package rdp
