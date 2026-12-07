# Clash Bench

Windows 本地运行的 **Clash / Mihomo 订阅节点极速测速、AI 解锁核验与物理出海路由分析桌面工具**（纯 Go + Windows 原生 WebView2，免 Python、无黑框、单文件脱敏 HTML 报告）。

## 核心特性

- **开箱即用的独立桌面应用**：基于 Go + Windows 原生 WebView2（`PerMonitorV2` 高分屏清晰渲染），双击即开，不弹命令行黑框、不依赖浏览器或 Python 环境。
- **支持粘贴订阅链接 & 上传 YAML**：自动模拟 Clash 客户端 UA 拉取订阅，支持「直连失败自动回退本地 `127.0.0.1:7890` 代理」；所有订阅链接与节点密码仅在本地内存/临时配置中使用，**绝不写入日志或 HTML 报告**。
- **64 并发极速测速与全并行流水线**：
  - 本地隔离启动 `mihomo.exe`（不影响你当前正在使用的代理客户端）；
  - 直接调用 Windows 原生 `iphlpapi.dll`（`IcmpSendEcho`）执行**全 TTL（1~18）并发路由追踪**，比传统 `tracert.exe` 快 50 倍以上且无需管理员权限；
  - 结合 `NextTrace` 国内骨干地理库与 `ip-api`，精准标注 **广州 / 上海 / 北京物理出海口**、**跨境第一落地点**与**绕路警告**（如去新加坡绕美、华南北上北京出海）。
- **真家宽（PTR + ISP）核验**：对落地 IP 执行反向 DNS（PTR）与 ISP 联合判定（如实锤中华电信 `dynamic-ip.hinet.net`、香港宽频 HKBN 等）。
- **国外 AI 解锁检测**：并发检测 **ChatGPT (OpenAI)**、**Claude (Anthropic)**、**Google Gemini** 的地区可用性与连通状态。
- **Apple 清爽浅色风交互式 HTML 报告**：支持暗黑/浅色一键切换、按地区/协议/家宽/AI 解锁/名实不符筛选、点击卡片展开竖向连线路由时间轴，生成的独立 `.html` 文件可离线分享。

## 快速使用（推荐）

前往右侧 **[Releases](https://github.com/RyanTens/clash-bench/releases)** 下载最新版 `clash-bench-win64.zip`，解压后直接双击 `clash-bench.exe` 即可运行（已内置 `mihomo.exe` 与 `nexttrace.exe`）。

> 如需改用本地浏览器模式，可在命令行运行：`clash-bench.exe -web -port 18080`

## 从源码编译（Windows amd64）

要求：Go 1.23+

```powershell
cd go-src
go run github.com/akavel/rsrc@latest -arch amd64 -ico app.ico -manifest app.manifest -o rsrc_windows_amd64.syso
go build -trimpath -ldflags="-H=windowsgui -s -w" -o ..\clash-bench.exe .
```

将 `mihomo.exe`（以及可选的 `nexttrace.exe`）放入同级 `bin/` 目录即可运行。

## 致谢

- [MetaCubeX/mihomo](https://github.com/MetaCubeX/mihomo)
- [nxtrace/NTrace-core](https://github.com/nxtrace/NTrace-core)
- [jchv/go-webview2](https://github.com/jchv/go-webview2)

## License

MIT
