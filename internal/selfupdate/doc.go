// OpenTerm 对此文件作了修改。

// Package selfupdate replaces the running OpenTerm program with a newer release and starts
// it again. It downloads the package a release names, holds it to its checksum
// and, on the systems that sign their programs, to the signer of the running
// copy; then a helper that outlives the program swaps the files in place.
//
// User-owned installations and self-managed Windows portable copies are replaced
// directly. A dpkg-registered Linux DEB instead goes through Polkit and dpkg;
// system installs and externally managed copies use the download page.
// 安装位置按 OpenTerm 的平台可执行文件识别，便携版沿用原有用户数据目录。
package selfupdate
