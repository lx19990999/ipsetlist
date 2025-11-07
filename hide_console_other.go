// +build !windows

package main

// HideConsoleWindow 在非Windows平台上为空函数
func HideConsoleWindow() {
	// Windows平台特有的功能，其他平台不需要实现
}