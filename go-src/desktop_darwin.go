//go:build darwin && cgo

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#include <stdlib.h>
void cbInstallMenu(const char *appName);
void cbPatchWebView(void *window);
*/
import "C"

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	webview "github.com/webview/webview_go"
)

var mainWebView webview.WebView

//export cbGoQuit
func cbGoQuit() {
	if mainWebView != nil {
		mainWebView.Terminate()
	}
}

// bridgeJS makes links behave like a desktop app inside WKWebView:
// "另存为" (download=1) saves the report to ~/Downloads, and links to other
// origins open in the system browser instead of hijacking the app window.
const bridgeJS = `
document.addEventListener('click', function (e) {
  var a = e.target && e.target.closest ? e.target.closest('a[href]') : null;
  if (!a) return;
  var u;
  try { u = new URL(a.getAttribute('href'), location.href); } catch (_) { return; }
  if (u.origin === location.origin) {
    if (u.searchParams.get('download') === '1') {
      e.preventDefault();
      window.cbSaveReport(u.pathname).then(function (p) {
        if (p) alert('已保存到：' + p);
      }).catch(function (err) { alert('保存失败：' + err); });
    }
    return;
  }
  if (u.protocol === 'http:' || u.protocol === 'https:') {
    e.preventDefault();
    window.cbOpenExternal(u.href);
  }
}, true);
`

// saveReport copies /reports/<name> into ~/Downloads and reveals it in Finder.
func saveReport(path string) (string, error) {
	p, err := url.PathUnescape(path)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(p, "/reports/") {
		return "", fmt.Errorf("无效的报告路径")
	}
	name := filepath.Base(p)
	if !strings.HasSuffix(strings.ToLower(name), ".html") {
		return "", fmt.Errorf("无效的报告文件")
	}
	data, err := os.ReadFile(filepath.Join(reportsDir, name))
	if err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dlDir := filepath.Join(home, "Downloads")
	base := strings.TrimSuffix(name, filepath.Ext(name))
	dst := filepath.Join(dlDir, name)
	for i := 2; ; i++ {
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			break
		}
		dst = filepath.Join(dlDir, fmt.Sprintf("%s (%d).html", base, i))
	}
	if err := os.WriteFile(dst, data, 0644); err != nil {
		return "", err
	}
	_ = exec.Command("open", "-R", dst).Start()
	return dst, nil
}

func openExternal(u string) {
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		openBrowser(u)
	}
}

// runDesktop opens a native Cocoa window (WKWebView) pointing at the embedded server.
func runDesktop(urlStr string) {
	defer killChildren()
	w := webview.New(false)
	if w == nil {
		openBrowser(urlStr)
		select {}
	}
	defer w.Destroy()
	mainWebView = w

	title := C.CString("Clash Bench")
	C.cbInstallMenu(title)
	C.free(unsafe.Pointer(title))
	C.cbPatchWebView(w.Window())

	_ = w.Bind("cbSaveReport", saveReport)
	_ = w.Bind("cbOpenExternal", openExternal)
	w.Init(bridgeJS)
	w.SetTitle("Clash 订阅测速与路由分析台")
	w.SetSize(1240, 820, webview.HintNone)
	w.Navigate(urlStr)
	w.Run()
}
