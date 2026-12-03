// Package cliprdr 通过 RDP 剪贴板虚拟通道双向交换文本、图片和文件。
// 文件按对端请求分块读取，主动分发可等待文件列表回执后再通知界面触发粘贴。
package cliprdr
