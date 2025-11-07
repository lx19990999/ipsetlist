// +build windows

package main

import (
	"syscall"
	"unsafe"
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleWindow           = kernel32.NewProc("GetConsoleWindow")
	procShowWindow                 = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
)

const (
	SW_HIDE = 0
)

// HideConsoleWindow 隐藏控制台窗口
func HideConsoleWindow() {
	consoleWindow, _, _ := procGetConsoleWindow.Call()
	if consoleWindow != 0 {
		procShowWindow.Call(consoleWindow, SW_HIDE)
		_ = unsafe.Sizeof(consoleWindow) // 使用unsafe避免编译错误
	}
}