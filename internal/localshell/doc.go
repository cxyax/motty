// Package localshell 在本机的 Unix PTY 或 Windows ConPTY 上启动用户的 Shell。
// 它向工作台提供与远端 Shell 一致的异步输入、输出通知和窗口大小调整接口。
// 本机后端负责准备字符集、终端身份和颜色环境；macOS 默认启用终端内的目录着色，并尊重显式颜色设置。
package localshell
