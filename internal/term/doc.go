// Package term is a VT/xterm terminal emulator: it consumes the bytes a shell
// writes and maintains the character grid, cursor and scrollback they describe.
//
// A Terminal is not safe for concurrent use. The owner feeds it from one
// goroutine (in OpenTerm, the window thread, after the network reader has handed
// the bytes over), which keeps the emulator free of locks and its behavior a
// pure function of the byte stream.
package term
