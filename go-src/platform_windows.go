//go:build windows

package main

import (
	"fmt"
	"net"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
)

const exeSuffix = ".exe"

func mihomoCandidates() []string {
	return []string{
		`C:\Program Files\Mihomo Party\Clash Party\resources\sidecar\mihomo.exe`,
		`C:\Program Files\Mihomo Party\Clash Party\resources\sidecar\mihomo-alpha.exe`,
		`C:\Program Files\Clash Verge\verge-mihomo.exe`,
		`C:\Program Files\Clash Verge\verge-mihomo-alpha.exe`,
	}
}

func extraBinDirs() []string { return nil }

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func openBrowser(targetURL string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
}

func openPath(dir string) {
	_ = exec.Command("explorer", dir).Start()
}

func enableHighDPI() {
	user32 := syscall.NewLazyDLL("user32.dll")
	if proc := user32.NewProc("SetProcessDpiAwarenessContext"); proc.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
		_, _, _ = proc.Call(^uintptr(3))
		return
	}
	if proc := user32.NewProc("SetProcessDPIAware"); proc.Find() == nil {
		_, _, _ = proc.Call()
	}
}

// runDesktop opens the native WebView2 window pointing at the embedded server.
func runDesktop(urlStr string) {
	defer killChildren()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  "Clash 订阅测速与路由分析台",
			Width:  1240,
			Height: 820,
			IconId: 2,
			Center: true,
		},
	})
	if w == nil {
		// Fallback to browser if WebView2 runtime is missing on an older Windows machine
		openBrowser(urlStr)
		select {}
	}
	defer w.Destroy()
	w.SetSize(1240, 820, webview2.HintNone)
	w.Navigate(urlStr)
	w.Run()
}

// ---- Traceroute via native iphlpapi.dll IcmpSendEcho (no admin required) ----

var (
	iphlpapiDLL     = syscall.NewLazyDLL("iphlpapi.dll")
	procIcmpCreate  = iphlpapiDLL.NewProc("IcmpCreateFile")
	procIcmpClose   = iphlpapiDLL.NewProc("IcmpCloseHandle")
	procIcmpSend    = iphlpapiDLL.NewProc("IcmpSendEcho")
	icmpConcurrency = make(chan struct{}, 256)
)

type ipOptionInformation struct {
	Ttl         uint8
	Tos         uint8
	Flags       uint8
	OptionsSize uint8
	_           uint32
	OptionsData uintptr
}

type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

func probeSingleHop(dstIP net.IP, ttl int, timeoutMs uint32) (string, *int, bool) {
	icmpConcurrency <- struct{}{}
	defer func() { <-icmpConcurrency }()

	h, _, _ := procIcmpCreate.Call()
	if h == 0 || h == ^uintptr(0) {
		return "*", nil, false
	}
	defer procIcmpClose.Call(h)

	ip4 := dstIP.To4()
	if ip4 == nil {
		return "*", nil, false
	}
	dstAddr := uint32(ip4[0]) | uint32(ip4[1])<<8 | uint32(ip4[2])<<16 | uint32(ip4[3])<<24
	payload := []byte("clash-bench-ping-probe-01234567")
	opts := ipOptionInformation{Ttl: uint8(ttl)}
	replyBuf := make([]byte, unsafe.Sizeof(icmpEchoReply{})+uintptr(len(payload))+64)

	ret, _, _ := procIcmpSend.Call(
		h,
		uintptr(dstAddr),
		uintptr(unsafe.Pointer(&payload[0])),
		uintptr(len(payload)),
		uintptr(unsafe.Pointer(&opts)),
		uintptr(unsafe.Pointer(&replyBuf[0])),
		uintptr(len(replyBuf)),
		uintptr(timeoutMs),
	)
	if ret == 0 {
		return "*", nil, false
	}
	rep := (*icmpEchoReply)(unsafe.Pointer(&replyBuf[0]))
	// 0 = IP_SUCCESS, 11013 = IP_TTL_EXPIRED_TRANSIT
	if rep.Status != 0 && rep.Status != 11013 {
		return "*", nil, false
	}
	a := rep.Address
	hopIP := fmt.Sprintf("%d.%d.%d.%d", byte(a), byte(a>>8), byte(a>>16), byte(a>>24))
	ms := int(rep.RoundTripTime)
	if ms == 0 {
		ms = 1
	}
	reached := (rep.Status == 0) || (hopIP == ip4.String())
	return hopIP, &ms, reached
}

func runTracert(ip string) []Hop {
	dstIP := net.ParseIP(ip)
	if dstIP == nil || dstIP.To4() == nil {
		return nil
	}
	raw := make([]hopRes, traceMaxHops)
	var wg sync.WaitGroup
	for ttl := 1; ttl <= traceMaxHops; ttl++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			hip, hms, reached := probeSingleHop(dstIP, t, 850)
			raw[t-1] = hopRes{ip: hip, ms: hms, reached: reached}
		}(ttl)
	}
	wg.Wait()
	return finalizeHops(raw)
}
