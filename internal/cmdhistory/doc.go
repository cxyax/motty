// Package cmdhistory remembers the commands a user types into terminals, and
// above all refuses to remember anything that might be a secret.
//
// A terminal client sees keystrokes and screen cells, never the shell's own
// state. The Recorder therefore records a line only when the screen proves the
// line was echoed back as it was typed: a password typed at a prompt that does
// not echo leaves nothing on the screen to prove, so it is never recorded. The
// screen check is backed by filters on the prompt's wording and on the command's
// text. When in doubt a command is dropped; a missed command costs nothing, a
// recorded secret does.
// 工作区广播使用同一验证器读取已提交的命令，历史显示和投递结果由工作台负责。
package cmdhistory
