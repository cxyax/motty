// Package adb drives the Android Debug Bridge installed on the user's
// computer. It owns no UI and no file semantics: OpenTerm saves a device selector
// as a host, opens a shell over adb, and asks Runner for the commands and
// streams its file backend needs.
package adb
