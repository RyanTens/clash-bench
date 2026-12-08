//go:build !windows && !(darwin && cgo)

package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// runDesktop opens the UI in the default browser and keeps serving until the
// process is interrupted (Ctrl+C) or terminated.
func runDesktop(urlStr string) {
	fmt.Printf("Clash Bench 已启动：%s\n数据目录：%s\n按 Ctrl+C 退出。\n", urlStr, appDir)
	openBrowser(urlStr)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	killChildren()
}
