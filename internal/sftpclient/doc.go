// Package sftpclient 为 OpenTerm 的文件浏览器提供远端文件操作和有界传输队列。
// 传输工作线程统一处理 SSH、SCP 和 Android 设备的可用能力、续传和暂存替换；连接选择、用户确认和界面更新由调用方负责。
package sftpclient
