package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"gopkg.in/yaml.v3"
)

var (
	appDir     string
	reportsDir string
	runtimeDir string
	binDir     string

	infoKeywords = []string{"剩余流量", "套餐到期", "最新修改日期", "节点全红", "电报群", "防失联页", "官网", "TG群", "群组", "重置", "订阅"}
	naliLineRe   = regexp.MustCompile(`^(\d{1,3}(?:\.\d{1,3}){3})\s+\[(.+)\]$`)
	priv172Re    = regexp.MustCompile(`^172\.(1[6-9]|2\d|3[01])\.`)
	safeSlugRe   = regexp.MustCompile(`[^0-9A-Za-z\p{Han}_-]+`)

	countryCN = map[string]string{
		"JP": "日本", "SG": "新加坡", "US": "美国", "TW": "台湾", "HK": "香港",
		"KR": "韩国", "GB": "英国", "DE": "德国", "FR": "法国", "NL": "荷兰",
		"CA": "加拿大", "AU": "澳大利亚", "CN": "中国", "MY": "马来西亚",
		"TH": "泰国", "VN": "越南", "IN": "印度", "PH": "菲律宾", "ID": "印度尼西亚",
		"TR": "土耳其", "RU": "俄罗斯", "AR": "阿根廷", "BR": "巴西", "CH": "瑞士",
	}

	groupRules = []struct {
		Name string
		Code string
	}{
		{"香港", "HK"}, {"台湾", "TW"}, {"日本", "JP"}, {"新加坡", "SG"}, {"美国", "US"},
		{"韩国", "KR"}, {"英国", "GB"}, {"德国", "DE"}, {"法国", "FR"}, {"荷兰", "NL"},
		{"加拿大", "CA"}, {"澳大利亚", "AU"}, {"澳洲", "AU"}, {"印度", "IN"},
		{"马来西亚", "MY"}, {"泰国", "TH"}, {"越南", "VN"}, {"土耳其", "TR"},
		{"俄罗斯", "RU"}, {"阿根廷", "AR"}, {"瑞士", "CH"},
	}
	expectedCountry = map[string]string{}

	cacheMu    sync.RWMutex
	naliCache  = map[string]string{}
	ipapiCache = map[string]IPApiInfo{}
	ptrCache   = map[string]string{}

	taskMu   sync.RWMutex
	tasks    = map[string]*TaskState{}
	runSem   = make(chan struct{}, 1)
)

func init() {
	for _, g := range groupRules {
		expectedCountry[g.Name] = g.Code
	}
}

type IPApiInfo struct {
	Status      string `json:"status"`
	Query       string `json:"query"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
	RegionName  string `json:"regionName"`
	City        string `json:"city"`
	ISP         string `json:"isp"`
	Org         string `json:"org"`
	AS          string `json:"as"`
	Hosting     bool   `json:"hosting"`
}

type HopGeo struct {
	Label   string `json:"label"`
	Country string `json:"country"`
	City    string `json:"city"`
	ASN     string `json:"asn"`
	IsCN    bool   `json:"is_cn"`
	IsPriv  bool   `json:"is_priv"`
}

type Hop struct {
	Hop int    `json:"hop"`
	IP  string `json:"ip"`
	MS  *int   `json:"ms"`
	Geo HopGeo `json:"geo"`
}

type RouteSummary struct {
	CNExit          string   `json:"cn_exit"`
	FirstOverseas   string   `json:"first_overseas"`
	FirstOverseasMS *int     `json:"first_overseas_ms"`
	Waypoints       []string `json:"waypoints"`
	Detour          bool     `json:"detour"`
	DetourReason    string   `json:"detour_reason"`
	IPType          string   `json:"ip_type"`
	HopCount        int      `json:"hop_count"`
}

type NodeResult struct {
	Name            string       `json:"name"`
	Group           string       `json:"group"`
	Proto           string       `json:"proto"`
	EntryHost       string       `json:"entry_host"`
	EntryPort       string       `json:"entry_port"`
	EntryIP         string       `json:"entry_ip"`
	EntryLoc        string       `json:"entry_loc"`
	EntryCC         string       `json:"entry_country_code"`
	EntryCity       string       `json:"entry_city"`
	OK              bool         `json:"ok"`
	LatencyFirstMS  *int         `json:"latency_first_ms"`
	LatencyMS       *int         `json:"latency_ms"`
	ExitIP          string       `json:"exit_ip"`
	CFColo          string       `json:"cf_colo"`
	CFLoc           string       `json:"cf_loc"`
	ExitCC          string       `json:"exit_country_code"`
	ExitCountryCN   string       `json:"exit_country_cn"`
	ExitCity        string       `json:"exit_city"`
	ExitISP         string       `json:"exit_isp"`
	ExitAS          string       `json:"exit_as"`
	IsResidential   *bool        `json:"is_residential"`
	PTR             string       `json:"ptr"`
	RouteMode       string       `json:"route_mode"`
	RegionMismatch  bool         `json:"region_mismatch"`
	AI              AIUnlock     `json:"ai"`
	Hops            []Hop        `json:"hops"`
	Route           RouteSummary `json:"route"`
}

type AIUnlock struct {
	ChatGPT string `json:"chatgpt"`
	Claude  string `json:"claude"`
	Gemini  string `json:"gemini"`
}

type TaskSummary struct {
	Total       int     `json:"total"`
	Alive       int     `json:"alive"`
	FastestName string  `json:"fastest_name"`
	FastestMS   *int    `json:"fastest_ms"`
	DurationS   float64 `json:"duration_s"`
}

type TaskState struct {
	ID          string       `json:"id"`
	Status      string       `json:"status"`
	Stage       string       `json:"stage"`
	Pct         int          `json:"pct"`
	Logs        []string     `json:"logs"`
	ReportName  string       `json:"report_name,omitempty"`
	ReportURL   string       `json:"report_url,omitempty"`
	DownloadURL string       `json:"download_url,omitempty"`
	Summary     *TaskSummary `json:"summary,omitempty"`
	Error       string       `json:"error,omitempty"`
}

type StartReq struct {
	SubURL      string `json:"sub_url"`
	ProxyMode   string `json:"proxy_mode"`
	YAMLText    string `json:"yaml_text"`
	Filename    string `json:"filename"`
	Title       string `json:"title"`
	EnableTrace bool   `json:"enable_trace"`
	EnableAI    bool   `json:"enable_ai"`
}

func findMihomoBin() string {
	if v := strings.TrimSpace(os.Getenv("MIHOMO_BIN")); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	candidates := []string{
		filepath.Join(binDir, "mihomo.exe"),
		`C:\Program Files\Mihomo Party\Clash Party\resources\sidecar\mihomo.exe`,
		`C:\Program Files\Mihomo Party\Clash Party\resources\sidecar\mihomo-alpha.exe`,
		`C:\Program Files\Clash Verge\verge-mihomo.exe`,
		`C:\Program Files\Clash Verge\verge-mihomo-alpha.exe`,
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func findNexttraceBin() string {
	if v := strings.TrimSpace(os.Getenv("NEXTTRACE_BIN")); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	p := filepath.Join(binDir, "nexttrace.exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

func isInfoNode(name string) bool {
	for _, k := range infoKeywords {
		if strings.Contains(name, k) {
			return true
		}
	}
	return false
}

func classifyGroup(name string) string {
	for _, g := range groupRules {
		if strings.Contains(name, g.Name) {
			if g.Name == "澳洲" {
				return "澳大利亚"
			}
			return g.Name
		}
	}
	return "其他"
}

func strVal(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func protoLabel(p map[string]any) string {
	t := strings.ToLower(strVal(p, "type"))
	switch t {
	case "hysteria2":
		return "Hysteria2"
	case "vless":
		if _, ok := p["reality-opts"]; ok {
			return "VLESS-Reality"
		}
		netw := strings.ToLower(strVal(p, "network"))
		if netw == "ws" {
			return "VLESS-WS"
		}
		if netw == "grpc" {
			return "VLESS-gRPC"
		}
		return "VLESS"
	case "ss":
		return "Shadowsocks"
	case "vmess":
		return "VMess"
	case "trojan":
		return "Trojan"
	default:
		return strings.ToUpper(t)
	}
}

func isPrivateIP(ip string) bool {
	return strings.HasPrefix(ip, "10.") ||
		strings.HasPrefix(ip, "192.168.") ||
		strings.HasPrefix(ip, "127.") ||
		strings.HasPrefix(ip, "100.64.") ||
		priv172Re.MatchString(ip)
}

func resolveHost(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	if net.ParseIP(host) != nil {
		return host
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
	if err != nil || len(ips) == 0 {
		return ""
	}
	return ips[0].String()
}

func lookupPTR(ip string) string {
	if ip == "" || isPrivateIP(ip) {
		return ""
	}
	cacheMu.RLock()
	if v, ok := ptrCache[ip]; ok {
		cacheMu.RUnlock()
		return v
	}
	cacheMu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	res := ""
	if err == nil && len(names) > 0 {
		res = strings.TrimSuffix(names[0], ".")
	}
	cacheMu.Lock()
	ptrCache[ip] = res
	cacheMu.Unlock()
	return res
}

func makeProxyClient(proxyPort int, timeout time.Duration) *http.Client {
	pu, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", proxyPort))
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyURL(pu),
			DisableKeepAlives:   true,
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: false},
			TLSHandshakeTimeout: timeout,
		},
	}
}

func httpGetViaProxy(proxyPort int, targetURL string, timeout time.Duration) (int, int, string) {
	client := makeProxyClient(proxyPort, timeout)
	t0 := time.Now()
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return 0, 0, ""
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	ms := int(time.Since(t0).Milliseconds())
	if err != nil {
		return 0, ms, ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	return resp.StatusCode, ms, strings.TrimSpace(string(body))
}

func parseCFTrace(text string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		if idx := strings.IndexByte(line, '='); idx > 0 {
			m[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
		}
	}
	return m
}

type nodeItem struct {
	Name      string
	Proto     string
	Server    string
	Port      string
	LocalPort int
}

var blockedAICountries = map[string]bool{
	"CN": true, "HK": true, "MO": true, "RU": true, "BY": true,
	"IR": true, "KP": true, "SY": true, "CU": true,
}

func probeAIUnlock(proxyPort int, cfLoc string) AIUnlock {
	var res AIUnlock
	loc := strings.ToUpper(strings.TrimSpace(cfLoc))
	if blockedAICountries[loc] {
		return AIUnlock{ChatGPT: "不支持", Claude: "不支持", Gemini: "不支持"}
	}

	var wg sync.WaitGroup
	wg.Add(3)

	// 1. ChatGPT (OpenAI mobile server_status public endpoint)
	go func() {
		defer wg.Done()
		code, _, body := httpGetViaProxy(proxyPort, "https://ios.chat.openai.com/public-api/mobile/server_status/v1", 6500*time.Millisecond)
		low := strings.ToLower(body)
		switch {
		case code == 200 && (strings.Contains(low, "status") || strings.Contains(low, "normal")):
			res.ChatGPT = "解锁"
		case strings.Contains(low, "unsupported_country") || strings.Contains(low, "vpn"):
			res.ChatGPT = "不支持"
		case code == 403 || code == 429:
			res.ChatGPT = "受限"
		case code == 200:
			res.ChatGPT = "解锁"
		default:
			res.ChatGPT = "失败"
		}
	}()

	// 2. Claude (Anthropic: use claude.ai/cdn-cgi/trace to avoid Go TLS false 403 + verify country)
	go func() {
		defer wg.Done()
		code, _, body := httpGetViaProxy(proxyPort, "https://claude.ai/cdn-cgi/trace", 6500*time.Millisecond)
		if code == 200 && body != "" {
			tr := parseCFTrace(body)
			cLoc := strings.ToUpper(strings.TrimSpace(tr["loc"]))
			if cLoc == "" {
				cLoc = loc
			}
			if blockedAICountries[cLoc] {
				res.Claude = "不支持"
			} else {
				res.Claude = "解锁"
			}
			return
		}
		if code == 403 || code == 429 {
			res.Claude = "受限"
			return
		}
		res.Claude = "失败"
	}()

	// 3. Google Gemini
	go func() {
		defer wg.Done()
		pu, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", proxyPort))
		client := &http.Client{
			Timeout: 6500 * time.Millisecond,
			Transport: &http.Transport{
				Proxy:             http.ProxyURL(pu),
				DisableKeepAlives: true,
			},
		}
		req, _ := http.NewRequest("GET", "https://gemini.google.com/app", nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9")
		resp, err := client.Do(req)
		if err != nil {
			res.Gemini = "失败"
			return
		}
		defer resp.Body.Close()
		bodyB, _ := io.ReadAll(io.LimitReader(resp.Body, 65536))
		body := string(bodyB)
		finalURL := ""
		if resp.Request != nil && resp.Request.URL != nil {
			finalURL = strings.ToLower(resp.Request.URL.String())
		}
		switch {
		case strings.Contains(body, "45631641,null,true"):
			res.Gemini = "解锁"
		case strings.Contains(body, "45631641,null,false") || strings.Contains(finalURL, "/faq") || strings.Contains(finalURL, "unsupported"):
			res.Gemini = "不支持"
		case resp.StatusCode == 200:
			res.Gemini = "解锁"
		case resp.StatusCode == 403 || resp.StatusCode == 429:
			res.Gemini = "受限"
		default:
			res.Gemini = "失败"
		}
	}()

	wg.Wait()
	return res
}

func testSingleNode(item nodeItem, enableAI bool) NodeResult {
	entryIP := resolveHost(item.Server)

	// Run gstatic 204 and Cloudflare trace concurrently to cut per-node latency in half
	var (
		code204, ms204 int
		cfCode, cfMS   int
		cfBody         string
		wg             sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		code204, ms204, _ = httpGetViaProxy(item.LocalPort, "http://www.gstatic.com/generate_204", 4*time.Second)
	}()
	go func() {
		defer wg.Done()
		cfCode, cfMS, cfBody = httpGetViaProxy(item.LocalPort, "https://1.1.1.1/cdn-cgi/trace", 4500*time.Millisecond)
	}()
	wg.Wait()

	ok := code204 == 204
	exitIP, cfColo, cfLoc := "", "", ""
	if cfCode == 200 && cfBody != "" {
		tr := parseCFTrace(cfBody)
		exitIP, cfColo, cfLoc = tr["ip"], tr["colo"], tr["loc"]
		if !ok {
			ok = true
			ms204 = cfMS
		}
	}

	var ai AIUnlock
	if ok && enableAI {
		ai = probeAIUnlock(item.LocalPort, cfLoc)
	}

	var latPtr *int
	if ok {
		v := ms204
		latPtr = &v
	}

	return NodeResult{
		Name:           item.Name,
		Group:          classifyGroup(item.Name),
		Proto:          item.Proto,
		EntryHost:      item.Server,
		EntryPort:      item.Port,
		EntryIP:        entryIP,
		OK:             ok,
		LatencyFirstMS: latPtr,
		LatencyMS:      latPtr,
		ExitIP:         exitIP,
		CFColo:         cfColo,
		CFLoc:          cfLoc,
		AI:             ai,
	}
}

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
	const maxHops = 18
	type hopRes struct {
		ip      string
		ms      *int
		reached bool
	}
	raw := make([]hopRes, maxHops)
	var wg sync.WaitGroup
	for ttl := 1; ttl <= maxHops; ttl++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			hip, hms, reached := probeSingleHop(dstIP, t, 850)
			raw[t-1] = hopRes{ip: hip, ms: hms, reached: reached}
		}(ttl)
	}
	wg.Wait()

	// Trim at first hop that reached destination, or trim trailing '*'
	lastIdx := maxHops - 1
	for i := 0; i < maxHops; i++ {
		if raw[i].reached {
			lastIdx = i
			break
		}
	}
	for lastIdx >= 0 && raw[lastIdx].ip == "*" {
		lastIdx--
	}
	if lastIdx < 0 {
		return nil
	}
	hops := make([]Hop, 0, lastIdx+1)
	for i := 0; i <= lastIdx; i++ {
		hops = append(hops, Hop{Hop: i + 1, IP: raw[i].ip, MS: raw[i].ms})
	}
	return hops
}

func ensureIPApi(ips []string) {
	seen := map[string]bool{}
	var missing []string
	cacheMu.RLock()
	for _, ip := range ips {
		if ip == "" || ip == "*" || isPrivateIP(ip) || seen[ip] {
			continue
		}
		seen[ip] = true
		if _, ok := ipapiCache[ip]; !ok {
			missing = append(missing, ip)
		}
	}
	cacheMu.RUnlock()
	if len(missing) == 0 {
		return
	}

	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: &http.Transport{Proxy: nil},
	}
	fields := "status,query,country,countryCode,regionName,city,isp,org,as,hosting"
	for i := 0; i < len(missing); i += 90 {
		end := i + 90
		if end > len(missing) {
			end = len(missing)
		}
		chunk := missing[i:end]
		reqBody := make([]map[string]string, 0, len(chunk))
		for _, ip := range chunk {
			reqBody = append(reqBody, map[string]string{"query": ip, "lang": "zh-CN"})
		}
		b, _ := json.Marshal(reqBody)
		resp, err := client.Post("http://ip-api.com/batch?fields="+fields, "application/json", bytes.NewReader(b))
		if err == nil {
			var rows []IPApiInfo
			_ = json.NewDecoder(resp.Body).Decode(&rows)
			resp.Body.Close()
			cacheMu.Lock()
			for _, r := range rows {
				if r.Status == "success" {
					ipapiCache[r.Query] = r
				}
			}
			cacheMu.Unlock()
		}
		if end < len(missing) {
			time.Sleep(1500 * time.Millisecond)
		}
	}
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func isChinaBackboneIP(ip string) bool {
	return strings.HasPrefix(ip, "219.158.") ||
		strings.HasPrefix(ip, "202.97.") ||
		strings.HasPrefix(ip, "59.43.") ||
		strings.HasPrefix(ip, "221.183.") ||
		strings.HasPrefix(ip, "221.176.") ||
		strings.HasPrefix(ip, "223.120.")
}

func ensureNexttraceNali(ips []string) {
	ntBin := findNexttraceBin()
	if ntBin == "" {
		return
	}
	seen := map[string]bool{}
	var missing []string
	cacheMu.RLock()
	for _, ip := range ips {
		if ip == "" || ip == "*" || isPrivateIP(ip) || seen[ip] || !isChinaBackboneIP(ip) {
			continue
		}
		seen[ip] = true
		if _, ok := naliCache[ip]; !ok {
			missing = append(missing, ip)
		}
	}
	cacheMu.RUnlock()
	if len(missing) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ntBin, "--nali", "-C")
	hideWindow(cmd)
	cmd.Stdin = strings.NewReader(strings.Join(missing, "\n") + "\n")
	out, err := cmd.Output()
	if err == nil || len(out) > 0 {
		cacheMu.Lock()
		for _, line := range strings.Split(string(out), "\n") {
			if m := naliLineRe.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				if !strings.Contains(m[2], "API Server Error") {
					naliCache[m[1]] = m[2]
				}
			}
		}
		cacheMu.Unlock()
	}
}

func parseHopGeo(ip string) HopGeo {
	if ip == "*" {
		return HopGeo{Label: "*"}
	}
	if isPrivateIP(ip) {
		lbl := "运营商内网 (CGNAT)"
		if strings.HasPrefix(ip, "192.168.") {
			lbl = "局域网路由器"
		}
		return HopGeo{Label: lbl, Country: "CN", City: "内网", IsCN: true, IsPriv: true}
	}
	cacheMu.RLock()
	nali := naliCache[ip]
	api, hasAPI := ipapiCache[ip]
	cacheMu.RUnlock()

	if nali != "" {
		rawParts := strings.Split(nali, ",")
		parts := make([]string, 0, len(rawParts))
		for _, p := range rawParts {
			parts = append(parts, strings.TrimSpace(p))
		}
		asn := ""
		rest := parts
		if len(parts) > 0 && strings.HasPrefix(parts[0], "AS") {
			asn = parts[0]
			rest = parts[1:]
		} else if hasAPI {
			asn = strings.Split(api.AS, " ")[0]
		}
		country := ""
		if len(rest) >= 1 {
			country = rest[0]
		} else if hasAPI {
			country = api.Country
		}
		city := ""
		if country == "中国" {
			if len(rest) >= 3 && rest[2] != "" && !strings.HasSuffix(rest[2], ".cn") && !strings.Contains(rest[2], "联通") {
				city = rest[2]
			} else if len(rest) >= 2 {
				city = rest[1]
			}
		} else if len(rest) >= 3 && !strings.Contains(rest[2], ".") && !strings.HasPrefix(rest[2], "AS") {
			city = rest[2]
		} else if len(rest) >= 2 && !strings.Contains(rest[1], ".") {
			city = rest[1]
		}
		return HopGeo{Label: nali, Country: country, City: city, ASN: asn, IsCN: country == "中国"}
	}
	if hasAPI {
		asn := strings.Split(api.AS, " ")[0]
		var bits []string
		for _, x := range []string{asn, api.Country, api.City, api.ISP} {
			if x != "" {
				bits = append(bits, x)
			}
		}
		return HopGeo{
			Label:   strings.Join(bits, ", "),
			Country: api.Country,
			City:    api.City,
			ASN:     asn,
			IsCN:    api.CountryCode == "CN",
		}
	}
	return HopGeo{Label: "未知"}
}

func analyzeRoute(node *NodeResult, hops []Hop, traceEnabled bool) RouteSummary {
	cnExit := "国内骨干隐藏"
	if !traceEnabled {
		cnExit = "未追踪"
	}
	firstOS := ""
	var firstOSMS *int
	var osCountries []string
	var waypoints []string

	for _, h := range hops {
		g := h.Geo
		if h.IP == "*" || g.IsPriv {
			continue
		}
		if g.IsCN {
			if strings.Contains(g.Label, "北京") {
				cnExit = "北京出海"
			} else if strings.Contains(g.Label, "上海") {
				cnExit = "上海出海"
			} else if strings.Contains(g.Label, "广州") && (strings.Contains(g.Label, "AS4837") || strings.Contains(g.Label, "C-I") || h.Hop >= 5) {
				cnExit = "广州出海"
			} else if strings.Contains(g.Label, "深圳") {
				cnExit = "深圳/广港出海"
			}
		} else {
			if firstOS == "" {
				if strings.Contains(g.Label, "I-X CAN → LAX") {
					cnExit = "广州出海 (CAN→LAX)"
				} else if strings.Contains(g.Label, "I-X SHA →") {
					cnExit = "上海出海"
				} else if strings.Contains(g.Label, "I-X BJS →") {
					cnExit = "北京出海"
				}
				cTxt := g.Country
				if cTxt == "" {
					cTxt = "海外"
				}
				if g.City != "" && g.City != cTxt {
					firstOS = cTxt + "·" + g.City
				} else {
					firstOS = cTxt
				}
				firstOSMS = h.MS
			}
			if g.Country != "" && (len(osCountries) == 0 || osCountries[len(osCountries)-1] != g.Country) {
				osCountries = append(osCountries, g.Country)
			}
		}

		wp := ""
		if g.IsCN {
			for _, cname := range []string{"北京", "上海", "广州", "深圳", "东莞", "佛山", "杭州", "南京", "成都", "武汉"} {
				if strings.Contains(g.Label, cname) {
					wp = cname + "(国内)"
					break
				}
			}
			if wp == "" && g.City != "" {
				wp = g.City + "(国内)"
			}
		} else {
			if g.Country != "" && g.City != "" && g.City != g.Country {
				wp = g.Country + "·" + g.City
			} else {
				wp = g.Country
			}
		}
		if wp != "" && (len(waypoints) == 0 || waypoints[len(waypoints)-1] != wp) {
			waypoints = append(waypoints, wp)
		}
	}

	if traceEnabled && node.EntryCC == "CN" {
		c := node.EntryCity
		if c == "" {
			c = "中国"
		}
		cnExit = fmt.Sprintf("国内中转 (%s)", c)
	}

	detour := false
	detourReason := ""
	hasUS := false
	for _, c := range osCountries {
		if c == "美国" {
			hasUS = true
			break
		}
	}
	if traceEnabled {
		cc := node.ExitCC
		if (cc == "HK" || cc == "TW" || cc == "JP" || cc == "SG" || cc == "KR") && hasUS {
			detour = true
			name := countryCN[cc]
			if name == "" {
				name = cc
			}
			detourReason = "去" + name + "绕道美国"
		} else if cnExit == "北京出海" && (cc == "HK" || cc == "TW" || cc == "SG") {
			detour = true
			detourReason = "华南北上北京出海"
		} else if cnExit == "北京出海" && cc == "US" {
			detour = true
			detourReason = "北上北京出海"
		}
	}

	ptrL := strings.ToLower(node.PTR)
	ispL := strings.ToLower(node.ExitISP)
	dcHits := []string{"digitalocean", "amazon", "aws", "oracle", "cloudflare", "akamai", "vultr", "linode", "google", "microsoft", "tencent", "alibaba", "cloud", "hosting", "server", "datacamp", "zenlayer", "m247", "hetzner", "ovh"}
	isDC := false
	for _, k := range dcHits {
		if strings.Contains(ispL, k) {
			isDC = true
			break
		}
	}
	ipType := "机房 IP"
	if strings.Contains(ptrL, "dynamic-ip.hinet.net") ||
		strings.Contains(ispL, "hkbn") ||
		strings.Contains(ispL, "hong kong broadband") ||
		strings.Contains(ispL, "chunghwa") ||
		strings.Contains(ispL, "netvigator") ||
		strings.Contains(ispL, "hgc") {
		ipType = "住宅/家宽"
	} else if node.IsResidential != nil && *node.IsResidential && !isDC {
		ipType = "非机房/ISP"
	}

	if firstOS == "" {
		if node.EntryCC == "CN" {
			firstOS = "国内入口"
		} else if !traceEnabled {
			firstOS = "未追踪"
		} else {
			firstOS = "未知"
		}
	}
	if waypoints == nil {
		waypoints = []string{}
	}

	return RouteSummary{
		CNExit:          cnExit,
		FirstOverseas:   firstOS,
		FirstOverseasMS: firstOSMS,
		Waypoints:       waypoints,
		Detour:          detour,
		DetourReason:    detourReason,
		IPType:          ipType,
		HopCount:        len(hops),
	}
}

func fetchSubscription(subURL, proxyMode string) (string, string, error) {
	u, err := url.Parse(strings.TrimSpace(subURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", fmt.Errorf("请输入有效的 http:// 或 https:// 订阅链接")
	}

	var attempts []bool
	switch proxyMode {
	case "proxy":
		attempts = []bool{true}
	case "direct":
		attempts = []bool{false}
	default:
		attempts = []bool{false, true}
	}

	var lastErr string
	for _, viaProxy := range attempts {
		tr := &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		if viaProxy {
			pu, _ := url.Parse("http://127.0.0.1:7890")
			tr.Proxy = http.ProxyURL(pu)
		} else {
			tr.Proxy = nil
		}
		client := &http.Client{Timeout: 20 * time.Second, Transport: tr}
		req, _ := http.NewRequest("GET", strings.TrimSpace(subURL), nil)
		req.Header.Set("User-Agent", "clash-verge/v2.0.0")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err.Error()
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Sprintf("HTTP %d", resp.StatusCode)
			continue
		}
		text := strings.TrimSpace(string(body))
		if !strings.Contains(text, "proxies:") {
			lastErr = "订阅返回内容不包含 Clash 的 proxies 字段（可能返回了 Base64 订阅，可尝试在链接末尾加 &flag=clash）"
			continue
		}

		suggested := ""
		cd := resp.Header.Get("Content-Disposition")
		if cd != "" {
			if m := regexp.MustCompile(`(?i)filename\*=UTF-8''([^;\r\n]+)`).FindStringSubmatch(cd); m != nil {
				if dec, err := url.QueryUnescape(strings.Trim(m[1], `"`)); err == nil {
					suggested = dec
				}
			} else if m := regexp.MustCompile(`(?i)filename="?([^";\r\n]+)"?`).FindStringSubmatch(cd); m != nil {
				if dec, err := url.QueryUnescape(m[1]); err == nil {
					suggested = dec
				}
			}
		}
		suggested = regexp.MustCompile(`(?i)\.(yaml|yml)$`).ReplaceAllString(strings.TrimSpace(suggested), "")
		if suggested == "" {
			suggested = u.Host
		}
		return text, suggested, nil
	}
	if lastErr == "" {
		lastErr = "未知错误"
	}
	return "", "", fmt.Errorf("拉取订阅失败：%s", lastErr)
}

func updateTask(id string, fn func(*TaskState)) {
	taskMu.Lock()
	defer taskMu.Unlock()
	if t, ok := tasks[id]; ok {
		fn(t)
	}
}

func addLog(t *TaskState, msg string) {
	t.Logs = append(t.Logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), msg))
}

func runBenchmarkTask(taskID, title, filename, yamlText string, enableTrace, enableAI bool, subURL, proxyMode string) {
	runSem <- struct{}{}
	defer func() { <-runSem }()

	t0 := time.Now()
	startedAt := t0.Format("2006-01-02 15:04:05")
	var tmpCfg string
	var cmd *exec.Cmd

	defer func() {
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
		if tmpCfg != "" {
			_ = os.Remove(tmpCfg)
		}
	}()

	fail := func(err error) {
		updateTask(taskID, func(t *TaskState) {
			t.Status = "error"
			t.Stage = "执行失败"
			t.Error = err.Error()
			addLog(t, "错误："+err.Error())
		})
	}

	mihomoBin := findMihomoBin()
	if mihomoBin == "" {
		fail(fmt.Errorf("未找到 mihomo.exe，请将 mihomo.exe 放入 bin/ 目录或安装 Mihomo Party / Clash Verge"))
		return
	}

	if subURL != "" {
		u, _ := url.Parse(strings.TrimSpace(subURL))
		hostOnly := "订阅服务器"
		if u != nil && u.Host != "" {
			hostOnly = u.Host
		}
		updateTask(taskID, func(t *TaskState) {
			t.Status = "running"
			t.Stage = "拉取订阅配置"
			t.Pct = 3
			addLog(t, fmt.Sprintf("正在从 %s 拉取 Clash 订阅（已隐藏链接参数）...", hostOnly))
		})
		fetched, suggested, err := fetchSubscription(subURL, proxyMode)
		if err != nil {
			fail(err)
			return
		}
		yamlText = fetched
		if title == "" || title == "节点测速报告" {
			title = suggested
		}
		filename = hostOnly + " (在线订阅)"
		updateTask(taskID, func(t *TaskState) {
			addLog(t, fmt.Sprintf("订阅拉取成功（%.1f KB），报告名：%s", float64(len(yamlText))/1024.0, title))
		})
	}

	updateTask(taskID, func(t *TaskState) {
		t.Status = "running"
		t.Stage = "解析 YAML 配置"
		t.Pct = 6
		addLog(t, "正在解析 "+filename+" ...")
	})

	var cfg map[string]any
	if err := yaml.Unmarshal([]byte(yamlText), &cfg); err != nil {
		fail(fmt.Errorf("YAML 解析失败：%w", err))
		return
	}
	rawProxies, ok := cfg["proxies"].([]any)
	if !ok || len(rawProxies) == 0 {
		fail(fmt.Errorf("YAML 中未找到有效的 proxies 节点列表"))
		return
	}

	var infoNodes []string
	var realProxies []map[string]any
	for _, rp := range rawProxies {
		pm, ok := rp.(map[string]any)
		if !ok {
			continue
		}
		nm := strVal(pm, "name")
		if isInfoNode(nm) {
			infoNodes = append(infoNodes, nm)
		} else {
			realProxies = append(realProxies, pm)
		}
	}
	if len(realProxies) == 0 {
		fail(fmt.Errorf("过滤信息项后没有可测节点"))
		return
	}

	updateTask(taskID, func(t *TaskState) {
		t.Stage = "启动隔离 mihomo 内核"
		t.Pct = 10
		addLog(t, fmt.Sprintf("共读取 %d 项，待测 %d 个节点（跳过 %d 个信息占位项）。", len(rawProxies), len(realProxies), len(infoNodes)))
	})

	basePort := 31001
	ctrlPort := 30990
	listeners := make([]map[string]any, 0, len(realProxies))
	items := make([]nodeItem, 0, len(realProxies))
	for i, p := range realProxies {
		lp := basePort + i
		nm := strVal(p, "name")
		listeners = append(listeners, map[string]any{
			"name": fmt.Sprintf("in-%d", i), "type": "mixed", "port": lp, "listen": "127.0.0.1", "proxy": nm,
		})
		items = append(items, nodeItem{
			Name: nm, Proto: protoLabel(p), Server: strVal(p, "server"), Port: strVal(p, "port"), LocalPort: lp,
		})
	}

	testCfg := map[string]any{
		"mixed-port":          ctrlPort - 1,
		"allow-lan":           false,
		"mode":                "rule",
		"log-level":           "error",
		"external-controller": fmt.Sprintf("127.0.0.1:%d", ctrlPort),
		"dns": map[string]any{
			"enable":             true,
			"ipv6":               false,
			"default-nameserver": []string{"223.5.5.5", "119.29.29.29"},
			"nameserver":         []string{"223.5.5.5", "119.29.29.29"},
		},
		"listeners": listeners,
		"proxies":   realProxies,
		"rules":     []string{"MATCH,DIRECT"},
	}

	homeDir := filepath.Join(runtimeDir, "mihomo_home")
	_ = os.MkdirAll(homeDir, 0755)
	tmpCfg = filepath.Join(runtimeDir, "tmp_"+taskID+".yaml")
	cfgBytes, err := yaml.Marshal(testCfg)
	if err != nil {
		fail(err)
		return
	}
	if err := os.WriteFile(tmpCfg, cfgBytes, 0600); err != nil {
		fail(err)
		return
	}

	var stderrBuf bytes.Buffer
	cmd = exec.Command(mihomoBin, "-d", homeDir, "-f", tmpCfg)
	hideWindow(cmd)
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		fail(fmt.Errorf("启动 mihomo 失败：%w", err))
		return
	}

	ready := false
	chkClient := &http.Client{Timeout: time.Second, Transport: &http.Transport{Proxy: nil}}
	for i := 0; i < 45; i++ {
		if resp, err := chkClient.Get(fmt.Sprintf("http://127.0.0.1:%d/version", ctrlPort)); err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				ready = true
				break
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !ready {
		fail(fmt.Errorf("隔离 mihomo 启动超时：%s", strings.TrimSpace(stderrBuf.String())))
		return
	}

	updateTask(taskID, func(t *TaskState) {
		t.Stage = "64并发极速测速 + 并行路由追踪"
		t.Pct = 15
		addLog(t, "隔离 mihomo 已就绪，启动 64 并发极速测速（同时后台并行追踪全部入口路由）...")
	})

	// Pre-resolve unique entry hosts and launch native parallel ICMP traceroutes IN PARALLEL with node probing!
	traceMap := map[string][]Hop{}
	var traceMu sync.Mutex
	var traceWG sync.WaitGroup
	if enableTrace {
		hostSet := map[string]bool{}
		for _, it := range items {
			if it.Server != "" {
				hostSet[it.Server] = true
			}
		}
		traceWG.Add(1)
		go func() {
			defer traceWG.Done()
			ipSet := map[string]bool{}
			var ipMu sync.Mutex
			var dnsWG sync.WaitGroup
			dnsSem := make(chan struct{}, 32)
			for h := range hostSet {
				dnsWG.Add(1)
				go func(host string) {
					defer dnsWG.Done()
					dnsSem <- struct{}{}
					ip := resolveHost(host)
					<-dnsSem
					if ip != "" {
						ipMu.Lock()
						ipSet[ip] = true
						ipMu.Unlock()
					}
				}(h)
			}
			dnsWG.Wait()

			var twg sync.WaitGroup
			for ip := range ipSet {
				twg.Add(1)
				go func(targetIP string) {
					defer twg.Done()
					hops := runTracert(targetIP)
					traceMu.Lock()
					traceMap[targetIP] = hops
					traceMu.Unlock()
				}(ip)
			}
			twg.Wait()
		}()
	}

	results := make([]NodeResult, len(items))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 64)
	var doneMu sync.Mutex
	doneCnt := 0
	totalN := len(items)

	for i, it := range items {
		wg.Add(1)
		go func(idx int, item nodeItem) {
			defer wg.Done()
			sem <- struct{}{}
			res := testSingleNode(item, enableAI)
			<-sem
			results[idx] = res
			doneMu.Lock()
			doneCnt++
			dc := doneCnt
			doneMu.Unlock()
			pct := 15 + dc*55/totalN
			updateTask(taskID, func(t *TaskState) {
				t.Pct = pct
				t.Stage = fmt.Sprintf("极速测速中 (%d/%d)", dc, totalN)
			})
		}(i, it)
	}
	wg.Wait()

	aliveCnt := 0
	for _, r := range results {
		if r.OK {
			aliveCnt++
		}
	}
	updateTask(taskID, func(t *TaskState) {
		addLog(t, fmt.Sprintf("测速完成：%d/%d 个节点可用（已用 %.1fs）。", aliveCnt, totalN, time.Since(t0).Seconds()))
	})

	// Stop mihomo early
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		cmd = nil
	}
	if tmpCfg != "" {
		_ = os.Remove(tmpCfg)
		tmpCfg = ""
	}

	if enableTrace {
		updateTask(taskID, func(t *TaskState) {
			t.Stage = "汇合原生并发路由追踪"
			t.Pct = 75
		})
		traceWG.Wait()
		updateTask(taskID, func(t *TaskState) {
			addLog(t, fmt.Sprintf("全部 %d 个唯一入口路由追踪完成（累计 %.1fs）。", len(traceMap), time.Since(t0).Seconds()))
		})
	}

	entrySet := map[string]bool{}
	exitSet := map[string]bool{}
	for _, r := range results {
		if r.EntryIP != "" {
			entrySet[r.EntryIP] = true
		}
		if r.ExitIP != "" {
			exitSet[r.ExitIP] = true
		}
	}
	var uniqueExit []string
	for ip := range exitSet {
		uniqueExit = append(uniqueExit, ip)
	}

	allIPSet := map[string]bool{}
	for ip := range entrySet {
		allIPSet[ip] = true
	}
	for ip := range exitSet {
		allIPSet[ip] = true
	}
	for _, hops := range traceMap {
		for _, h := range hops {
			if h.IP != "*" && !isPrivateIP(h.IP) {
				allIPSet[h.IP] = true
			}
		}
	}
	var allIPs []string
	for ip := range allIPSet {
		allIPs = append(allIPs, ip)
	}

	updateTask(taskID, func(t *TaskState) {
		t.Stage = "并行地理标注 + PTR 反查"
		t.Pct = 85
		addLog(t, fmt.Sprintf("正在并行标注 %d 个公网 IP 与 %d 个落地 PTR...", len(allIPs), len(uniqueExit)))
	})

	// Run ip-api, China backbone NextTrace, and PTR lookups ALL IN PARALLEL
	var geoWG sync.WaitGroup
	geoWG.Add(3)
	go func() {
		defer geoWG.Done()
		ensureIPApi(allIPs)
	}()
	go func() {
		defer geoWG.Done()
		if enableTrace {
			ensureNexttraceNali(allIPs)
		}
	}()
	go func() {
		defer geoWG.Done()
		var pwg sync.WaitGroup
		psem := make(chan struct{}, 32)
		for _, ip := range uniqueExit {
			pwg.Add(1)
			go func(targetIP string) {
				defer pwg.Done()
				psem <- struct{}{}
				_ = lookupPTR(targetIP)
				<-psem
			}(ip)
		}
		pwg.Wait()
	}()
	geoWG.Wait()

	for i := range results {
		r := &results[i]
		cacheMu.RLock()
		em, hasEM := ipapiCache[r.ExitIP]
		im, hasIM := ipapiCache[r.EntryIP]
		ptrVal := ptrCache[r.ExitIP]
		cacheMu.RUnlock()

		cc := em.CountryCode
		if cc == "" {
			cc = r.CFLoc
		}
		r.ExitCC = cc
		if em.Country != "" {
			r.ExitCountryCN = em.Country
		} else if cn, ok := countryCN[cc]; ok {
			r.ExitCountryCN = cn
		} else {
			r.ExitCountryCN = cc
		}
		r.ExitCity = em.City
		if em.ISP != "" {
			r.ExitISP = em.ISP
		} else {
			r.ExitISP = em.Org
		}
		r.ExitAS = em.AS
		if hasEM {
			res := !em.Hosting
			r.IsResidential = &res
		}
		r.PTR = ptrVal

		r.EntryCC = im.CountryCode
		r.EntryCity = im.City
		if hasIM {
			eCN := im.Country
			if eCN == "" {
				eCN = countryCN[im.CountryCode]
			}
			r.EntryLoc = strings.TrimSpace(fmt.Sprintf("%s %s (%s)", eCN, im.City, im.ISP))
		}

		if r.OK && r.ExitIP != "" && r.EntryIP != "" {
			if r.ExitIP == r.EntryIP {
				r.RouteMode = "直连"
			} else if strings.Contains(strings.ToLower(im.ISP), "cloudflare") || strings.Contains(strings.ToLower(r.EntryHost), "cf") {
				r.RouteMode = "套 CF CDN"
			} else if r.EntryCC == "CN" {
				r.RouteMode = "国内中转"
			} else {
				r.RouteMode = "入口/落地分离"
			}
		}

		if exp, ok := expectedCountry[r.Group]; ok && r.OK && cc != "" && cc != exp {
			r.RegionMismatch = true
		}

		var enriched []Hop
		if enableTrace {
			for _, h := range traceMap[r.EntryIP] {
				h.Geo = parseHopGeo(h.IP)
				enriched = append(enriched, h)
			}
		}
		if enriched == nil {
			enriched = []Hop{}
		}
		r.Hops = enriched
		r.Route = analyzeRoute(r, enriched, enableTrace)
	}

	durationS := time.Since(t0).Seconds()
	safeSlug := strings.Trim(safeSlugRe.ReplaceAllString(title, "_"), "_")
	if safeSlug == "" {
		safeSlug = "report"
	}
	reportName := fmt.Sprintf("%s_%s.html", safeSlug, time.Now().Format("20060102_150405"))
	reportPath := filepath.Join(reportsDir, reportName)
	reportHTML := generateReportHTML(title, filename, results, infoNodes, startedAt, durationS, enableTrace, enableAI)
	if err := os.WriteFile(reportPath, []byte(reportHTML), 0644); err != nil {
		fail(err)
		return
	}

	var fastest *NodeResult
	for i := range results {
		if !results[i].OK || results[i].LatencyMS == nil {
			continue
		}
		if fastest == nil || *results[i].LatencyMS < *fastest.LatencyMS {
			fastest = &results[i]
		}
	}
	fName := "无"
	var fMS *int
	if fastest != nil {
		fName = fastest.Name
		fMS = fastest.LatencyMS
	}

	encName := url.PathEscape(reportName)
	updateTask(taskID, func(t *TaskState) {
		t.Status = "done"
		t.Stage = "全部完成"
		t.Pct = 100
		t.ReportName = reportName
		t.ReportURL = "/reports/" + encName
		t.DownloadURL = "/reports/" + encName + "?download=1"
		t.Summary = &TaskSummary{
			Total:       len(results),
			Alive:       aliveCnt,
			FastestName: fName,
			FastestMS:   fMS,
			DurationS:   float64(int(durationS*10+0.5)) / 10.0,
		}
		addLog(t, fmt.Sprintf("报告生成成功：%s（总耗时 %.1fs）。", reportName, durationS))
	})
}

func generateReportHTML(title, sourceName string, rows []NodeResult, infoNodes []string, startedAt string, durationS float64, traceEnabled, aiEnabled bool) string {
	total := len(rows)
	var alive []NodeResult
	for _, r := range rows {
		if r.OK {
			alive = append(alive, r)
		}
	}
	deadCnt := total - len(alive)
	sort.Slice(alive, func(i, j int) bool {
		li, lj := 99999, 99999
		if alive[i].LatencyMS != nil {
			li = *alive[i].LatencyMS
		}
		if alive[j].LatencyMS != nil {
			lj = *alive[j].LatencyMS
		}
		return li < lj
	})

	fastestMS := "—"
	fastestSub := "无"
	if len(alive) > 0 && alive[0].LatencyMS != nil {
		fastestMS = fmt.Sprintf("%d ms", *alive[0].LatencyMS)
		fastestSub = fmt.Sprintf("%s · %s %s", html.EscapeString(alive[0].Name), html.EscapeString(alive[0].ExitCountryCN), html.EscapeString(alive[0].ExitCity))
	}

	resCnt, relayCnt, mismatchCnt, detourCnt := 0, 0, 0, 0
	gptOK, claudeOK, geminiOK := 0, 0, 0
	exitCounts := map[string]int{}
	osCounts := map[string]int{}
	for _, r := range alive {
		if strings.Contains(r.Route.IPType, "家宽") || strings.Contains(r.Route.IPType, "ISP") {
			resCnt++
		}
		if r.RouteMode != "" && r.RouteMode != "直连" {
			relayCnt++
		}
		if r.RegionMismatch {
			mismatchCnt++
		}
		if r.Route.Detour {
			detourCnt++
		}
		if r.AI.ChatGPT == "解锁" {
			gptOK++
		}
		if r.AI.Claude == "解锁" {
			claudeOK++
		}
		if r.AI.Gemini == "解锁" {
			geminiOK++
		}
		exitCounts[r.Route.CNExit]++
		osCounts[r.Route.FirstOverseas]++
	}

	type kv struct {
		K string
		V int
	}
	toPills := func(m map[string]int, limit int) string {
		var list []kv
		for k, v := range m {
			list = append(list, kv{k, v})
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].V != list[j].V {
				return list[i].V > list[j].V
			}
			return list[i].K < list[j].K
		})
		if limit > 0 && len(list) > limit {
			list = list[:limit]
		}
		var sb strings.Builder
		for _, it := range list {
			fmt.Fprintf(&sb, `<span class="pill"><strong>%s</strong>: %d</span>`, html.EscapeString(it.K), it.V)
		}
		if sb.Len() == 0 {
			return `<span class="muted">无</span>`
		}
		return sb.String()
	}

	var presentGroups []string
	groupSeen := map[string]bool{}
	for _, g := range groupRules {
		if g.Name == "澳洲" {
			continue
		}
		for _, r := range rows {
			if r.Group == g.Name && !groupSeen[g.Name] {
				groupSeen[g.Name] = true
				presentGroups = append(presentGroups, g.Name)
			}
		}
	}
	for _, r := range rows {
		if r.Group == "其他" && !groupSeen["其他"] {
			groupSeen["其他"] = true
			presentGroups = append(presentGroups, "其他")
		}
	}

	protoSet := map[string]bool{}
	for _, r := range rows {
		if r.Proto != "" {
			protoSet[r.Proto] = true
		}
	}
	var presentProtos []string
	for p := range protoSet {
		presentProtos = append(presentProtos, p)
	}
	sort.Strings(presentProtos)

	var groupOpts, protoOpts, groupCards strings.Builder
	for _, g := range presentGroups {
		fmt.Fprintf(&groupOpts, `<option value="%s">%s</option>`, html.EscapeString(g), html.EscapeString(g))
		gTotal, gAlive, sumMS := 0, 0, 0
		minMS := -1
		for _, r := range rows {
			if r.Group == g {
				gTotal++
				if r.OK {
					gAlive++
					if r.LatencyMS != nil {
						ms := *r.LatencyMS
						sumMS += ms
						if minMS == -1 || ms < minMS {
							minMS = ms
						}
					}
				}
			}
		}
		pct := 0
		if gTotal > 0 {
			pct = gAlive * 100 / gTotal
		}
		minTxt, avgTxt := "—", "—"
		if minMS >= 0 {
			minTxt = fmt.Sprintf("%d ms", minMS)
		}
		if gAlive > 0 && sumMS > 0 {
			avgTxt = fmt.Sprintf("%d ms", sumMS/gAlive)
		}
		fmt.Fprintf(&groupCards, `
        <div class="group-card" onclick="filterByGroup('%s')">
          <div class="group-title">%s</div>
          <div class="group-nums"><strong>%d</strong> / %d 可用 (%d%%)</div>
          <div class="bar-bg"><div class="bar-fill" style="width:%d%%"></div></div>
          <div class="group-meta">最快 %s · 均延 %s</div>
        </div>`, html.EscapeString(g), html.EscapeString(g), gAlive, gTotal, pct, pct, minTxt, avgTxt)
	}
	for _, p := range presentProtos {
		fmt.Fprintf(&protoOpts, `<option value="%s">%s</option>`, html.EscapeString(p), html.EscapeString(p))
	}

	dataJSON, _ := json.Marshal(rows)
	modeDesc := "极速模式（测速 + 家宽）"
	if traceEnabled {
		modeDesc = "完整模式（测速 + 家宽 + 逐跳路由）"
	}
	if aiEnabled {
		modeDesc += " + AI 解锁检测"
	}
	aiSummaryVal := "未检测"
	aiSummarySub := "勾选 AI 检测后显示"
	if aiEnabled {
		aiSummaryVal = fmt.Sprintf("%d / %d / %d", gptOK, claudeOK, geminiOK)
		aiSummarySub = "GPT / Claude / Gemini 解锁数"
	}

	return fmt.Sprintf(reportTemplate,
		html.EscapeString(title),
		html.EscapeString(title),
		html.EscapeString(sourceName),
		html.EscapeString(modeDesc),
		html.EscapeString(startedAt),
		durationS,
		len(infoNodes),
		len(alive), total, deadCnt,
		fastestMS, fastestSub,
		aiSummaryVal, aiSummarySub,
		resCnt, relayCnt, detourCnt, mismatchCnt,
		groupCards.String(),
		toPills(exitCounts, 0),
		toPills(osCounts, 8),
		groupOpts.String(),
		protoOpts.String(),
		string(dataJSON),
	)
}

func randomID() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(b)
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	if path == "/" || path == "/index.html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, indexHTML)
		return
	}

	if path == "/api/open-dir" && r.Method == http.MethodPost {
		_ = exec.Command("explorer", reportsDir).Start()
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}

	if path == "/api/reports" {
		if r.Method == http.MethodGet {
			entries, _ := os.ReadDir(reportsDir)
			type rep struct {
				Name  string `json:"name"`
				Size  int64  `json:"size"`
				Mtime string `json:"mtime"`
				ts    int64
			}
			var items []rep
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".html") {
					continue
				}
				if fi, err := e.Info(); err == nil {
					items = append(items, rep{
						Name:  e.Name(),
						Size:  fi.Size(),
						Mtime: fi.ModTime().Format("2006-01-02 15:04:05"),
						ts:    fi.ModTime().UnixNano(),
					})
				}
			}
			sort.Slice(items, func(i, j int) bool { return items[i].ts > items[j].ts })
			if items == nil {
				items = []rep{}
			}
			writeJSON(w, 200, items)
			return
		}
		if r.Method == http.MethodDelete {
			entries, _ := os.ReadDir(reportsDir)
			deleted := 0
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".html") {
					if os.Remove(filepath.Join(reportsDir, e.Name())) == nil {
						deleted++
					}
				}
			}
			writeJSON(w, 200, map[string]any{"ok": true, "deleted": deleted})
			return
		}
	}

	if strings.HasPrefix(path, "/api/reports/") && r.Method == http.MethodDelete {
		fname := filepath.Base(strings.TrimPrefix(path, "/api/reports/"))
		fpath := filepath.Join(reportsDir, fname)
		if !strings.HasSuffix(fname, ".html") {
			writeJSON(w, 404, map[string]string{"error": "报告不存在"})
			return
		}
		if _, err := os.Stat(fpath); err != nil {
			writeJSON(w, 404, map[string]string{"error": "报告不存在"})
			return
		}
		if err := os.Remove(fpath); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "deleted": fname})
		return
	}

	if path == "/api/start" && r.Method == http.MethodPost {
		var req StartReq
		if err := json.NewDecoder(io.LimitReader(r.Body, 10<<20)).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		req.SubURL = strings.TrimSpace(req.SubURL)
		if req.SubURL == "" && strings.TrimSpace(req.YAMLText) == "" {
			writeJSON(w, 400, map[string]string{"error": "请输入订阅链接或上传 YAML 文件"})
			return
		}
		if req.Title == "" {
			req.Title = "节点测速报告"
		}
		if req.Filename == "" {
			req.Filename = "subscription.yaml"
		}
		if req.ProxyMode == "" {
			req.ProxyMode = "auto"
		}

		tid := randomID()
		taskMu.Lock()
		tasks[tid] = &TaskState{
			ID:     tid,
			Status: "queued",
			Stage:  "排队中...",
			Pct:    1,
			Logs:   []string{fmt.Sprintf("[%s] 任务已创建：%s", time.Now().Format("15:04:05"), req.Title)},
		}
		taskMu.Unlock()

		go runBenchmarkTask(tid, req.Title, req.Filename, req.YAMLText, req.EnableTrace, req.EnableAI, req.SubURL, req.ProxyMode)
		writeJSON(w, 200, map[string]string{"task_id": tid})
		return
	}

	if strings.HasPrefix(path, "/api/task/") && r.Method == http.MethodGet {
		tid := strings.TrimPrefix(path, "/api/task/")
		taskMu.RLock()
		t, ok := tasks[tid]
		taskMu.RUnlock()
		if !ok {
			writeJSON(w, 404, map[string]string{"error": "Task not found"})
			return
		}
		writeJSON(w, 200, t)
		return
	}

	if strings.HasPrefix(path, "/reports/") && r.Method == http.MethodGet {
		fname := filepath.Base(strings.TrimPrefix(path, "/reports/"))
		fpath := filepath.Join(reportsDir, fname)
		if !strings.HasSuffix(fname, ".html") {
			writeJSON(w, 404, map[string]string{"error": "Report not found"})
			return
		}
		data, err := os.ReadFile(fpath)
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": "Report not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(fname)))
		}
		_, _ = w.Write(data)
		return
	}

	writeJSON(w, 404, map[string]string{"error": "Not found"})
}

func openBrowser(targetURL string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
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

func main() {
	enableHighDPI()
	webMode := flag.Bool("web", false, "Run in browser/web mode instead of desktop window")
	port := flag.Int("port", 0, "HTTP listen port (0 = auto in desktop mode, 18080 in web mode)")
	flag.Parse()

	exePath, err := os.Executable()
	if err == nil {
		appDir = filepath.Dir(exePath)
	} else {
		appDir, _ = os.Getwd()
	}
	reportsDir = filepath.Join(appDir, "reports")
	runtimeDir = filepath.Join(appDir, "runtime")
	binDir = filepath.Join(appDir, "bin")
	_ = os.MkdirAll(reportsDir, 0755)
	_ = os.MkdirAll(runtimeDir, 0755)
	_ = os.MkdirAll(binDir, 0755)

	listenPort := *port
	if *webMode && listenPort == 0 {
		listenPort = 18080
	}
	addr := fmt.Sprintf("127.0.0.1:%d", listenPort)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("[错误] 无法监听 %s：%v\n", addr, err)
		os.Exit(1)
	}
	actualAddr := ln.Addr().String()
	urlStr := "http://" + actualAddr

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleAPI)

	if *webMode {
		fmt.Printf("Clash Bench Web UI running at %s\n", urlStr)
		go func() {
			time.Sleep(300 * time.Millisecond)
			openBrowser(urlStr)
		}()
		_ = http.Serve(ln, mux)
		return
	}

	// Desktop App mode: run embedded HTTP server in background and open native WebView2 window
	go func() {
		_ = http.Serve(ln, mux)
	}()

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

