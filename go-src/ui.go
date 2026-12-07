package main

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>Clash 订阅测速与路由分析台</title>
<style>
  :root {
    --bg: #f5f5f7;
    --surface: #ffffff;
    --surface-2: #f2f2f7;
    --border: rgba(0, 0, 0, 0.08);
    --border-strong: rgba(0, 0, 0, 0.14);
    --text: #1d1d1f;
    --text-2: #6e6e73;
    --text-3: #86868b;
    --accent: #0071e3;
    --accent-hover: #0077ed;
    --accent-soft: rgba(0, 113, 227, 0.10);
    --green: #248a3d;
    --green-bg: rgba(52, 199, 89, 0.14);
    --red: #d70015;
    --red-bg: rgba(255, 59, 48, 0.10);
    --shadow-sm: 0 1px 2px rgba(0, 0, 0, 0.04);
    --shadow-md: 0 4px 20px rgba(0, 0, 0, 0.045), 0 1px 3px rgba(0, 0, 0, 0.03);
    --radius-lg: 20px;
    --radius-md: 12px;
    --radius-sm: 9px;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    background: var(--bg);
    color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", "Segoe UI", "Microsoft YaHei", sans-serif;
    -webkit-font-smoothing: antialiased;
    line-height: 1.5;
    padding: 24px 24px 48px;
  }
  .wrap { max-width: 960px; margin: 0 auto; }

  /* Top App Bar */
  .topbar {
    display: flex; align-items: center; justify-content: space-between;
    gap: 16px; margin-bottom: 22px; flex-wrap: wrap;
  }
  .brand { display: flex; align-items: center; gap: 13px; }
  .logo {
    width: 44px; height: 44px; border-radius: 12px;
    background: linear-gradient(145deg, #0071e3, #34c759);
    display: grid; place-items: center;
    box-shadow: 0 6px 16px rgba(0, 113, 227, 0.24);
    flex-shrink: 0;
  }
  .brand h1 { margin: 0; font-size: 21px; font-weight: 700; letter-spacing: -0.02em; color: var(--text); }
  .brand p { margin: 2px 0 0; font-size: 13px; color: var(--text-2); }
  .status-pill {
    display: inline-flex; align-items: center; gap: 7px;
    background: var(--surface); border: 1px solid var(--border);
    border-radius: 999px; padding: 6px 13px; font-size: 12px; font-weight: 600;
    color: var(--text-2); box-shadow: var(--shadow-sm);
  }
  .dot-live {
    width: 8px; height: 8px; border-radius: 50%; background: #34c759;
    box-shadow: 0 0 0 3px rgba(52, 199, 89, 0.22);
  }

  /* Main Surface Card */
  .card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    padding: 24px;
    margin-bottom: 18px;
    box-shadow: var(--shadow-md);
  }

  /* macOS Segmented Control */
  .seg {
    display: inline-flex; background: #e8e8ed; padding: 3px; border-radius: 11px; gap: 2px;
  }
  .seg-btn {
    border: none; background: transparent; color: var(--text-2);
    font-size: 13px; font-weight: 600; padding: 7px 16px; border-radius: 8px;
    cursor: pointer; transition: all 0.18s ease;
  }
  .seg-btn.active {
    background: var(--surface); color: var(--text);
    box-shadow: 0 1px 4px rgba(0,0,0,0.10), 0 0 1px rgba(0,0,0,0.06);
  }
  .seg-sm .seg-btn { padding: 5px 11px; font-size: 12px; }

  /* URL Input Spotlight */
  .input-box {
    position: relative; margin-top: 16px;
  }
  .input-icon {
    position: absolute; left: 14px; top: 50%; transform: translateY(-50%);
    color: var(--text-3); pointer-events: none; display: flex;
  }
  .url-input {
    width: 100%; background: var(--surface-2); color: var(--text);
    border: 1.5px solid transparent; border-radius: 13px;
    padding: 13px 42px 13px 42px; font-size: 14px; outline: none;
    font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
    transition: all 0.18s ease;
  }
  .url-input:hover { background: #ebebef; }
  .url-input:focus {
    background: var(--surface); border-color: var(--accent);
    box-shadow: 0 0 0 4px rgba(0, 113, 227, 0.14);
  }
  .clear-btn {
    position: absolute; right: 10px; top: 50%; transform: translateY(-50%);
    width: 24px; height: 24px; border-radius: 50%; border: none;
    background: rgba(0,0,0,0.08); color: var(--text-2);
    cursor: pointer; display: none; align-items: center; justify-content: center;
    font-size: 13px; line-height: 1;
  }
  .clear-btn:hover { background: rgba(0,0,0,0.15); color: var(--text); }
  .hint { font-size: 12px; color: var(--text-3); margin-top: 8px; }

  /* Dropzone */
  .dropzone {
    margin-top: 16px; border: 1.5px dashed rgba(0, 113, 227, 0.35);
    border-radius: 14px; padding: 30px 20px; text-align: center;
    cursor: pointer; background: rgba(0, 113, 227, 0.025);
    transition: all 0.18s ease;
  }
  .dropzone:hover, .dropzone.drag {
    border-color: var(--accent); background: rgba(0, 113, 227, 0.06);
  }
  .drop-title { font-size: 15px; font-weight: 600; color: var(--text); }
  .drop-sub { font-size: 12px; color: var(--text-2); margin-top: 5px; }
  .file-badge {
    display: inline-flex; align-items: center; gap: 6px; margin-top: 12px;
    padding: 5px 12px; border-radius: 999px;
    background: var(--green-bg); color: var(--green); font-size: 12px; font-weight: 600;
  }

  /* Controls Grid */
  .options-grid {
    display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 14px; margin-top: 18px; padding-top: 18px;
    border-top: 1px solid var(--border);
  }
  .opt-item { display: flex; flex-direction: column; gap: 7px; }
  .opt-label { font-size: 12px; font-weight: 600; color: var(--text-2); }
  .text-input {
    width: 100%; background: var(--surface-2); color: var(--text);
    border: 1.5px solid transparent; border-radius: 10px;
    padding: 8px 12px; font-size: 13px; outline: none; transition: all 0.15s;
  }
  .text-input:focus {
    background: var(--surface); border-color: var(--accent);
    box-shadow: 0 0 0 3px rgba(0, 113, 227, 0.13);
  }

  /* iOS Switch */
  .switch-row {
    display: flex; align-items: center; justify-content: space-between;
    background: var(--surface-2); border-radius: 12px; padding: 10px 14px;
    margin-top: 14px; gap: 12px; flex-wrap: wrap;
  }
  .switch-meta strong { font-size: 13px; color: var(--text); display: block; }
  .switch-meta span { font-size: 12px; color: var(--text-2); }
  .ios-switch { position: relative; display: inline-block; width: 46px; height: 26px; flex-shrink: 0; }
  .ios-switch input { opacity: 0; width: 0; height: 0; }
  .slider {
    position: absolute; cursor: pointer; inset: 0; background: #d2d2d7;
    transition: 0.22s; border-radius: 999px;
  }
  .slider:before {
    position: absolute; content: ""; height: 22px; width: 22px; left: 2px; top: 2px;
    background: #fff; transition: 0.22s; border-radius: 50%;
    box-shadow: 0 2px 5px rgba(0,0,0,0.18);
  }
  .ios-switch input:checked + .slider { background: #34c759; }
  .ios-switch input:checked + .slider:before { transform: translateX(20px); }

  /* Action Bar */
  .action-row {
    display: flex; justify-content: flex-end; align-items: center;
    margin-top: 18px; gap: 10px;
  }
  .btn-primary {
    background: var(--accent); color: #fff; border: none;
    border-radius: 999px; padding: 11px 26px; font-size: 14px; font-weight: 600;
    cursor: pointer; transition: all 0.18s ease;
    box-shadow: 0 4px 12px rgba(0, 113, 227, 0.26);
    text-decoration: none; display: inline-flex; align-items: center; gap: 7px;
  }
  .btn-primary:hover:not(:disabled) { background: var(--accent-hover); transform: translateY(-1px); }
  .btn-primary:disabled { opacity: 0.42; cursor: not-allowed; box-shadow: none; transform: none; }
  .btn-sec {
    background: var(--surface-2); color: var(--text); border: 1px solid var(--border);
    border-radius: 999px; padding: 7px 14px; font-size: 12px; font-weight: 600;
    text-decoration: none; cursor: pointer; display: inline-flex; align-items: center; gap: 5px;
    transition: all 0.15s;
  }
  .btn-sec:hover { background: #e5e5ea; border-color: var(--border-strong); }
  .btn-danger {
    background: var(--red-bg); color: var(--red); border: 1px solid rgba(255, 59, 48, 0.2);
    border-radius: 999px; padding: 7px 13px; font-size: 12px; font-weight: 600;
    cursor: pointer; display: inline-flex; align-items: center; gap: 5px; transition: all 0.15s;
  }
  .btn-danger:hover { background: rgba(255, 59, 48, 0.18); }

  /* Progress & Stepper */
  .progress-wrap {
    margin-top: 20px; padding-top: 18px; border-top: 1px solid var(--border);
  }
  .stepper {
    display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; margin-bottom: 14px;
  }
  .step {
    background: var(--surface-2); border-radius: 10px; padding: 8px 10px;
    font-size: 12px; color: var(--text-3); font-weight: 600;
    display: flex; align-items: center; gap: 7px; transition: all 0.2s;
  }
  .step-dot {
    width: 18px; height: 18px; border-radius: 50%; background: #d2d2d7; color: #fff;
    display: grid; place-items: center; font-size: 10px; flex-shrink: 0;
  }
  .step.active { background: var(--accent-soft); color: var(--accent); }
  .step.active .step-dot { background: var(--accent); }
  .step.done { background: var(--green-bg); color: var(--green); }
  .step.done .step-dot { background: #34c759; }
  .stage-row { display: flex; justify-content: space-between; font-size: 13px; font-weight: 600; margin-bottom: 7px; }
  .bar-bg { height: 8px; background: #e8e8ed; border-radius: 99px; overflow: hidden; }
  .bar-fill {
    height: 100%; width: 0%;
    background: linear-gradient(90deg, #0071e3, #34c759);
    border-radius: 99px; transition: width 0.28s ease;
  }
  .logs {
    margin-top: 12px; background: #f8f8fa; border: 1px solid var(--border);
    border-radius: 12px; padding: 11px 13px; max-height: 170px; overflow-y: auto;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px; color: var(--text-2); line-height: 1.6;
  }
  .result-banner {
    margin-top: 14px; padding: 16px 18px; border-radius: 14px;
    background: rgba(52, 199, 89, 0.10); border: 1px solid rgba(52, 199, 89, 0.28);
    display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px;
  }
  .err-banner {
    margin-top: 14px; padding: 14px 16px; border-radius: 12px;
    background: var(--red-bg); border: 1px solid rgba(255, 59, 48, 0.25);
    color: var(--red); font-size: 13px; font-weight: 500;
  }

  /* History List */
  .card-head {
    display: flex; justify-content: space-between; align-items: center;
    gap: 10px; flex-wrap: wrap; margin-bottom: 10px;
  }
  .card-head h2 { margin: 0; font-size: 16px; font-weight: 700; letter-spacing: -0.01em; }
  .hist-item {
    display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 10px;
    padding: 12px 10px; border-radius: 11px; transition: background 0.15s;
    border-bottom: 1px solid var(--border);
  }
  .hist-item:last-child { border-bottom: none; }
  .hist-item:hover { background: var(--surface-2); }
  .hist-name { font-weight: 600; font-size: 14px; color: var(--text); }
  .hist-meta { font-size: 12px; color: var(--text-3); margin-top: 2px; }
</style>
</head>
<body>
<div class="wrap">
  <div class="topbar">
    <div class="brand">
      <div class="logo">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none">
          <path d="M13 2L4.5 13.5H11.5L10.5 22L19.5 10.5H12.5L13 2Z" fill="#fff" stroke="#fff" stroke-width="1.2" stroke-linejoin="round"/>
        </svg>
      </div>
      <div>
        <h1>Clash 订阅测速与路由分析台</h1>
        <p>本地隔离内核 · 极速并发测速 · AI 解锁核验 · 物理出海路由</p>
      </div>
    </div>
    <div class="status-pill"><span class="dot-live"></span>本地隔离内核就绪</div>
  </div>

  <div class="card">
    <div style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;">
      <div class="seg">
        <button id="tabUrl" class="seg-btn active" onclick="switchTab('url')">粘贴订阅链接</button>
        <button id="tabFile" class="seg-btn" onclick="switchTab('file')">上传本地 YAML</button>
      </div>
      <span style="font-size:12px;color:var(--text-3);">不上传、不保存任何订阅链接与节点密码</span>
    </div>

    <div id="paneUrl">
      <div class="input-box">
        <span class="input-icon">
          <svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/>
            <path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>
          </svg>
        </span>
        <input id="urlInput" class="url-input" type="text" placeholder="粘贴 Clash / Mihomo 订阅地址，如 https://example.com/api/v1/client/subscribe?token=..." oninput="updateStartBtn()" />
        <button id="clearUrlBtn" class="clear-btn" title="清空" onclick="clearUrl()">×</button>
      </div>
      <div class="hint">自动使用 Clash 客户端 UA 拉取；若直连失败会自动尝试走本地代理 127.0.0.1:7890。</div>
    </div>

    <div id="paneFile" style="display:none;">
      <div id="dropzone" class="dropzone" onclick="document.getElementById('fileInput').click()">
        <div class="drop-title">点击选择或拖拽 Clash / Mihomo 配置文件到此处</div>
        <div class="drop-sub">支持 .yaml / .yml 格式</div>
        <div id="fileBadge" class="file-badge" style="display:none;"></div>
        <input id="fileInput" type="file" accept=".yaml,.yml,text/yaml,text/plain" style="display:none;" />
      </div>
    </div>

    <div class="options-grid">
      <div class="opt-item">
        <span class="opt-label">报告名称（可选）</span>
        <input id="titleInput" class="text-input" type="text" placeholder="留空则自动识别机场名" />
      </div>
      <div class="opt-item">
        <span class="opt-label">测速模式</span>
        <div class="seg seg-sm" id="modeSeg">
          <button class="seg-btn active" data-val="full" onclick="setMode('full')">完整分析（含路由）</button>
          <button class="seg-btn" data-val="fast" onclick="setMode('fast')">极速测速</button>
        </div>
      </div>
      <div class="opt-item" id="proxyOptBox">
        <span class="opt-label">拉取订阅网络</span>
        <div class="seg seg-sm" id="proxySeg">
          <button class="seg-btn active" data-val="auto" onclick="setProxy('auto')">自动回退</button>
          <button class="seg-btn" data-val="direct" onclick="setProxy('direct')">仅直连</button>
          <button class="seg-btn" data-val="proxy" onclick="setProxy('proxy')">走 7890</button>
        </div>
      </div>
    </div>

    <div class="switch-row">
      <div class="switch-meta">
        <strong>检测国外 AI 解锁（ChatGPT / Claude / Gemini）</strong>
        <span>并行探测官方公开端点与地区合规性，几乎不增加额外耗时</span>
      </div>
      <label class="ios-switch">
        <input id="aiCheck" type="checkbox" checked />
        <span class="slider"></span>
      </label>
    </div>

    <div class="action-row">
      <button id="startBtn" class="btn-primary" onclick="startBench()" disabled>
        <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor"><path d="M8 5v14l11-7z"/></svg>
        开始分析并生成报告
      </button>
    </div>

    <div id="progressBox" class="progress-wrap" style="display:none;">
      <div class="stepper">
        <div class="step" id="st1"><span class="step-dot">1</span>读取配置</div>
        <div class="step" id="st2"><span class="step-dot">2</span>并发测速 & AI</div>
        <div class="step" id="st3"><span class="step-dot">3</span>路由与地理</div>
        <div class="step" id="st4"><span class="step-dot">4</span>生成报告</div>
      </div>
      <div class="stage-row">
        <span id="stageText">准备中...</span>
        <span id="pctText" style="color:var(--accent);">0%</span>
      </div>
      <div class="bar-bg"><div id="barFill" class="bar-fill"></div></div>
      <div id="logBox" class="logs"></div>
      <div id="doneBox"></div>
    </div>
  </div>

  <div class="card">
    <div class="card-head">
      <h2>历史报告</h2>
      <div style="display:flex;gap:8px;flex-wrap:wrap;">
        <button class="btn-sec" onclick="openReportsDir()">打开文件夹</button>
        <button class="btn-sec" onclick="loadHistory()">刷新</button>
        <button class="btn-danger" onclick="clearAllReports()">清空全部</button>
      </div>
    </div>
    <div id="histList" style="color:var(--text-3);font-size:13px;">加载中...</div>
  </div>
</div>

<script>
let activeTab = 'url';
let benchMode = 'full';
let proxyMode = 'auto';
let selectedFile = null;
let selectedText = '';
let pollTimer = null;

const dz = document.getElementById('dropzone');
const fi = document.getElementById('fileInput');
const badge = document.getElementById('fileBadge');
const titleInput = document.getElementById('titleInput');
const urlInput = document.getElementById('urlInput');
const clearUrlBtn = document.getElementById('clearUrlBtn');
const startBtn = document.getElementById('startBtn');

function switchTab(tab) {
  activeTab = tab;
  document.getElementById('tabUrl').classList.toggle('active', tab === 'url');
  document.getElementById('tabFile').classList.toggle('active', tab === 'file');
  document.getElementById('paneUrl').style.display = tab === 'url' ? 'block' : 'none';
  document.getElementById('paneFile').style.display = tab === 'file' ? 'block' : 'none';
  document.getElementById('proxyOptBox').style.display = tab === 'url' ? 'flex' : 'none';
  updateStartBtn();
}

function setMode(v) {
  benchMode = v;
  document.querySelectorAll('#modeSeg .seg-btn').forEach(b => b.classList.toggle('active', b.dataset.val === v));
}

function setProxy(v) {
  proxyMode = v;
  document.querySelectorAll('#proxySeg .seg-btn').forEach(b => b.classList.toggle('active', b.dataset.val === v));
}

function clearUrl() {
  urlInput.value = '';
  updateStartBtn();
  urlInput.focus();
}

function updateStartBtn() {
  clearUrlBtn.style.display = urlInput.value.length > 0 ? 'flex' : 'none';
  if (activeTab === 'url') {
    const v = urlInput.value.trim();
    startBtn.disabled = !(v.startsWith('http://') || v.startsWith('https://'));
  } else {
    startBtn.disabled = !selectedText;
  }
}

function updateStepper(pct, done) {
  const s = [document.getElementById('st1'), document.getElementById('st2'), document.getElementById('st3'), document.getElementById('st4')];
  s.forEach(el => { el.classList.remove('active', 'done'); });
  if (done) { s.forEach(el => el.classList.add('done')); return; }
  if (pct < 15) { s[0].classList.add('active'); }
  else if (pct < 75) { s[0].classList.add('done'); s[1].classList.add('active'); }
  else if (pct < 98) { s[0].classList.add('done'); s[1].classList.add('done'); s[2].classList.add('active'); }
  else { s[0].classList.add('done'); s[1].classList.add('done'); s[2].classList.add('done'); s[3].classList.add('active'); }
}

function handleFile(file) {
  if (!file) return;
  selectedFile = file;
  const reader = new FileReader();
  reader.onload = () => {
    selectedText = reader.result || '';
    badge.textContent = '已加载：' + file.name + ' (' + (file.size / 1024).toFixed(1) + ' KB)';
    badge.style.display = 'inline-flex';
    if (!titleInput.value.trim()) titleInput.value = file.name.replace(/\.(yaml|yml)$/i, '');
    updateStartBtn();
  };
  reader.readAsText(file, 'utf-8');
}

fi.addEventListener('change', e => handleFile(e.target.files[0]));
dz.addEventListener('dragover', e => { e.preventDefault(); dz.classList.add('drag'); });
dz.addEventListener('dragleave', () => dz.classList.remove('drag'));
dz.addEventListener('drop', e => {
  e.preventDefault();
  dz.classList.remove('drag');
  if (e.dataTransfer.files && e.dataTransfer.files[0]) handleFile(e.dataTransfer.files[0]);
});
urlInput.addEventListener('keydown', e => { if (e.key === 'Enter' && !startBtn.disabled) startBench(); });

async function startBench() {
  const payload = {
    title: titleInput.value.trim() || '节点测速报告',
    enable_trace: benchMode === 'full',
    enable_ai: document.getElementById('aiCheck').checked,
  };
  if (activeTab === 'url') {
    const u = urlInput.value.trim();
    if (!u) return;
    payload.sub_url = u;
    payload.proxy_mode = proxyMode;
  } else {
    if (!selectedText) return;
    payload.filename = selectedFile ? selectedFile.name : 'subscription.yaml';
    payload.yaml_text = selectedText;
  }

  startBtn.disabled = true;
  document.getElementById('progressBox').style.display = 'block';
  document.getElementById('doneBox').innerHTML = '';
  document.getElementById('logBox').innerHTML = '正在提交任务...';
  document.getElementById('barFill').style.width = '4%';
  document.getElementById('pctText').textContent = '4%';
  updateStepper(4, false);

  try {
    const resp = await fetch('/api/start', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    const data = await resp.json();
    if (!resp.ok || !data.task_id) throw new Error(data.error || '任务提交失败');
    pollTask(data.task_id);
  } catch (err) {
    document.getElementById('doneBox').innerHTML = '<div class="err-banner">启动失败：' + err.message + '</div>';
    updateStartBtn();
  }
}

function pollTask(taskId) {
  if (pollTimer) clearInterval(pollTimer);
  pollTimer = setInterval(async () => {
    try {
      const resp = await fetch('/api/task/' + taskId);
      const t = await resp.json();
      const pct = t.pct || 0;
      document.getElementById('stageText').textContent = t.stage || '运行中...';
      document.getElementById('pctText').textContent = pct + '%';
      document.getElementById('barFill').style.width = pct + '%';
      updateStepper(pct, t.status === 'done');
      const logBox = document.getElementById('logBox');
      logBox.innerHTML = (t.logs || []).map(l => '<div>' + l.replace(/</g,'&lt;') + '</div>').join('');
      logBox.scrollTop = logBox.scrollHeight;

      if (t.status === 'done') {
        clearInterval(pollTimer);
        updateStartBtn();
        const s = t.summary || {};
        document.getElementById('doneBox').innerHTML =
          '<div class="result-banner">' +
            '<div>' +
              '<strong style="color:var(--green);font-size:15px;">分析完成 · 可用 ' + s.alive + ' / ' + s.total + ' 个节点（耗时 ' + s.duration_s + 's）</strong>' +
              '<div style="font-size:13px;color:var(--text-2);margin-top:3px;">最快节点：' + s.fastest_name + '（' + (s.fastest_ms ?? '—') + ' ms）</div>' +
            '</div>' +
            '<div style="display:flex;gap:8px;flex-wrap:wrap;">' +
              '<a class="btn-primary" style="padding:9px 18px;font-size:13px;" href="' + t.report_url + '">查看完整报告</a>' +
              '<a class="btn-sec" href="' + t.download_url + '">另存为 HTML</a>' +
            '</div>' +
          '</div>';
        loadHistory();
      } else if (t.status === 'error') {
        clearInterval(pollTimer);
        updateStartBtn();
        document.getElementById('doneBox').innerHTML = '<div class="err-banner">执行出错：' + (t.error || '未知错误').replace(/</g,'&lt;') + '</div>';
      }
    } catch (e) {}
  }, 500);
}

async function loadHistory() {
  const el = document.getElementById('histList');
  try {
    const resp = await fetch('/api/reports');
    const items = await resp.json();
    if (!items.length) {
      el.innerHTML = '<div style="padding:18px 0;text-align:center;color:var(--text-3);">暂无历史报告，粘贴订阅链接开始第一次测速吧。</div>';
      return;
    }
    el.innerHTML = items.map(it =>
      '<div class="hist-item">' +
        '<div>' +
          '<div class="hist-name">' + it.name.replace(/</g,'&lt;') + '</div>' +
          '<div class="hist-meta">' + it.mtime + ' · ' + (it.size/1024).toFixed(1) + ' KB</div>' +
        '</div>' +
        '<div style="display:flex;gap:8px;">' +
          '<a class="btn-sec" href="/reports/' + encodeURIComponent(it.name) + '">查看</a>' +
          '<a class="btn-sec" href="/reports/' + encodeURIComponent(it.name) + '?download=1">另存为</a>' +
          '<button class="btn-danger" data-name="' + encodeURIComponent(it.name) + '" onclick="deleteReport(decodeURIComponent(this.dataset.name))">删除</button>' +
        '</div>' +
      '</div>'
    ).join('');
  } catch (e) {
    el.innerHTML = '加载失败';
  }
}

async function deleteReport(name) {
  if (!confirm('确定删除报告「' + name + '」吗？')) return;
  try {
    const resp = await fetch('/api/reports/' + encodeURIComponent(name), { method: 'DELETE' });
    if (!resp.ok) { alert('删除失败'); return; }
    loadHistory();
  } catch (e) { alert('删除出错：' + e.message); }
}

async function openReportsDir() {
  try { await fetch('/api/open-dir', { method: 'POST' }); } catch (e) {}
}

async function clearAllReports() {
  if (!confirm('确定清空全部历史报告吗？此操作不可恢复。')) return;
  try {
    const resp = await fetch('/api/reports', { method: 'DELETE' });
    if (!resp.ok) { alert('清空失败'); return; }
    loadHistory();
  } catch (e) { alert('清空出错：' + e.message); }
}

loadHistory();
</script>
</body>
</html>`

const reportTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>%s · 节点测速与路由报告</title>
<style>
  :root {
    --bg: #f5f5f7;
    --surface: #ffffff;
    --surface-2: #f2f2f7;
    --surface-3: #fafafa;
    --border: rgba(0, 0, 0, 0.08);
    --border-strong: rgba(0, 0, 0, 0.14);
    --text: #1d1d1f;
    --text-2: #6e6e73;
    --text-3: #86868b;
    --accent: #0071e3;
    --accent-bg: rgba(0, 113, 227, 0.10);
    --green: #1e7e34;
    --green-bg: rgba(52, 199, 89, 0.15);
    --yellow: #a16207;
    --yellow-bg: rgba(255, 204, 0, 0.22);
    --orange: #c2410c;
    --orange-bg: rgba(255, 149, 0, 0.16);
    --red: #c91c28;
    --red-bg: rgba(255, 59, 48, 0.12);
    --purple: #6d28d9;
    --purple-bg: rgba(175, 82, 222, 0.14);
    --shadow: 0 4px 18px rgba(0, 0, 0, 0.04), 0 1px 2px rgba(0, 0, 0, 0.03);
  }
  body.dark {
    --bg: #0b0d12;
    --surface: #161922;
    --surface-2: #1f2430;
    --surface-3: #12151d;
    --border: rgba(255, 255, 255, 0.09);
    --border-strong: rgba(255, 255, 255, 0.18);
    --text: #f5f5f7;
    --text-2: #a1a1aa;
    --text-3: #71717a;
    --accent: #38bdf8;
    --accent-bg: rgba(56, 189, 248, 0.15);
    --green: #4ade80;
    --green-bg: rgba(34, 197, 94, 0.16);
    --yellow: #facc15;
    --yellow-bg: rgba(234, 179, 8, 0.18);
    --orange: #fb923c;
    --orange-bg: rgba(249, 115, 22, 0.18);
    --red: #f87171;
    --red-bg: rgba(239, 68, 68, 0.18);
    --purple: #c4b5fd;
    --purple-bg: rgba(167, 139, 250, 0.18);
    --shadow: 0 4px 20px rgba(0, 0, 0, 0.35);
  }
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 24px 24px 48px; background: var(--bg); color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "PingFang SC", "Segoe UI", "Microsoft YaHei", sans-serif;
    -webkit-font-smoothing: antialiased; line-height: 1.5; transition: background .2s, color .2s;
  }
  .container { max-width: 1480px; margin: 0 auto; }

  header {
    display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-start;
    gap: 12px; margin-bottom: 22px;
  }
  .back-link {
    display: inline-flex; align-items: center; gap: 5px;
    color: var(--accent); text-decoration: none; font-size: 13px; font-weight: 600;
    margin-bottom: 6px;
  }
  .back-link:hover { text-decoration: underline; }
  h1 { margin: 0; font-size: 26px; font-weight: 700; letter-spacing: -0.02em; }
  .sub { font-size: 13px; color: var(--text-2); margin-top: 5px; }
  .theme-btn {
    background: var(--surface); color: var(--text); border: 1px solid var(--border);
    border-radius: 999px; padding: 7px 14px; font-size: 12px; font-weight: 600;
    cursor: pointer; box-shadow: var(--shadow);
  }

  /* KPI Grid */
  .kpi-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(195px, 1fr)); gap: 14px; margin-bottom: 18px; }
  .kpi {
    background: var(--surface); border: 1px solid var(--border); border-radius: 16px;
    padding: 16px 18px; box-shadow: var(--shadow);
  }
  .kpi-label { font-size: 12px; font-weight: 600; color: var(--text-2); }
  .kpi-val { font-size: 26px; font-weight: 700; letter-spacing: -0.02em; margin-top: 4px; }
  .kpi-sub { font-size: 12px; color: var(--text-3); margin-top: 4px; }

  /* Group Cards */
  .group-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(195px, 1fr)); gap: 12px; margin-bottom: 16px; }
  .group-card {
    background: var(--surface); border: 1px solid var(--border); border-radius: 14px;
    padding: 14px 16px; cursor: pointer; box-shadow: var(--shadow);
    transition: transform .15s, border-color .15s;
  }
  .group-card:hover { transform: translateY(-2px); border-color: var(--accent); }
  .group-title { font-weight: 700; font-size: 15px; }
  .group-nums { font-size: 12px; color: var(--text-2); margin: 4px 0 8px; }
  .group-nums strong { color: var(--text); font-size: 16px; }
  .bar-bg { height: 6px; background: var(--surface-2); border-radius: 99px; overflow: hidden; }
  .bar-fill { height: 100%%; background: linear-gradient(90deg, #0071e3, #34c759); border-radius: 99px; }
  .group-meta { font-size: 12px; color: var(--text-3); margin-top: 8px; }

  /* Route Summary Pills */
  .summary-box {
    background: var(--surface); border: 1px solid var(--border); border-radius: 16px;
    padding: 14px 18px; margin-bottom: 16px; box-shadow: var(--shadow);
    display: flex; flex-direction: column; gap: 9px;
  }
  .summary-row { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; font-size: 13px; }
  .summary-title { color: var(--text-2); font-weight: 600; min-width: 112px; }
  .pill {
    background: var(--surface-2); border: 1px solid var(--border);
    border-radius: 999px; padding: 3px 11px; font-size: 12px; color: var(--text);
  }

  /* Filter Toolbar */
  .controls {
    display: flex; flex-wrap: wrap; gap: 9px; align-items: center;
    background: var(--surface); border: 1px solid var(--border); border-radius: 16px;
    padding: 12px 16px; margin-bottom: 16px; box-shadow: var(--shadow);
  }
  .controls input[type=text], .controls select {
    background: var(--surface-2); color: var(--text); border: 1.5px solid transparent;
    border-radius: 10px; padding: 7px 12px; font-size: 13px; outline: none;
  }
  .controls input[type=text]:focus, .controls select:focus {
    background: var(--surface); border-color: var(--accent);
  }
  .chip-toggle {
    display: inline-flex; align-items: center; gap: 5px;
    background: var(--surface-2); border: 1px solid var(--border);
    border-radius: 999px; padding: 5px 11px; font-size: 12px; font-weight: 600;
    color: var(--text-2); cursor: pointer; user-select: none; transition: all .15s;
  }
  .chip-toggle input { accent-color: var(--accent); margin: 0; }
  .chip-toggle:has(input:checked) {
    background: var(--accent-bg); border-color: var(--accent); color: var(--accent);
  }
  .btn {
    background: var(--surface-2); color: var(--text); border: 1px solid var(--border);
    border-radius: 999px; padding: 6px 13px; font-size: 12px; font-weight: 600; cursor: pointer;
  }
  .btn:hover { border-color: var(--accent); color: var(--accent); }
  .count-info { margin-left: auto; font-size: 12px; font-weight: 600; color: var(--text-3); }

  /* Node Cards */
  .list { display: flex; flex-direction: column; gap: 10px; }
  .node-card {
    background: var(--surface); border: 1px solid var(--border); border-radius: 15px;
    overflow: hidden; box-shadow: var(--shadow); transition: border-color .15s;
  }
  .node-card:hover { border-color: var(--border-strong); }
  .node-head {
    display: grid; grid-template-columns: 235px 96px 190px 185px 1fr 185px;
    gap: 12px; align-items: center; padding: 13px 18px; cursor: pointer;
  }
  @media (max-width: 1180px) { .node-head { grid-template-columns: 1fr 1fr; } }
  .mono { font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace; font-size: 12px; }
  .muted { color: var(--text-2); font-size: 12px; }
  .tag {
    display: inline-block; padding: 2px 8px; border-radius: 999px;
    font-size: 11px; font-weight: 600; margin: 1px 3px 1px 0; white-space: nowrap;
  }
  .tag-ok, .tag-fast { background: var(--green-bg); color: var(--green); }
  .tag-fail, .tag-warn { background: var(--red-bg); color: var(--red); }
  .tag-mid { background: var(--yellow-bg); color: var(--yellow); }
  .tag-slow { background: var(--orange-bg); color: var(--orange); }
  .tag-res { background: var(--purple-bg); color: var(--purple); }
  .tag-dc { background: var(--surface-2); color: var(--text-2); }
  .tag-blue { background: var(--accent-bg); color: var(--accent); }

  /* Metro-style Waypoints */
  .chain { display: flex; flex-wrap: wrap; align-items: center; gap: 4px; font-size: 12px; }
  .hop-chip {
    background: var(--surface-2); border: 1px solid var(--border);
    border-radius: 7px; padding: 2px 8px; font-weight: 500; color: var(--text);
  }
  .arrow { color: var(--text-3); font-size: 11px; }

  /* Expanded Timeline Detail */
  .node-detail {
    display: none; border-top: 1px solid var(--border);
    background: var(--surface-3); padding: 14px 20px 18px;
  }
  .node-card.open .node-detail { display: block; }
  .detail-meta {
    font-size: 12px; color: var(--text-2); margin-bottom: 12px;
    padding: 8px 12px; background: var(--surface); border: 1px solid var(--border); border-radius: 10px;
  }
  .timeline { display: flex; flex-direction: column; gap: 0; position: relative; padding-left: 14px; }
  .tl-item {
    display: grid; grid-template-columns: 44px 150px 76px 1fr;
    gap: 10px; align-items: center; padding: 6px 8px; font-size: 12px;
    border-left: 2px solid var(--border); position: relative;
  }
  .tl-item::before {
    content: ""; position: absolute; left: -6px; top: 50%%; transform: translateY(-50%%);
    width: 10px; height: 10px; border-radius: 50%%; background: #cbd5e1; border: 2px solid var(--surface-3);
  }
  .tl-cn::before { background: #0071e3; }
  .tl-os::before { background: #34c759; }
  .tl-star { color: var(--text-3); }
  .tl-cn .tl-geo { color: var(--accent); font-weight: 500; }
  .tl-os .tl-geo { color: var(--green); font-weight: 500; }
</style>
</head>
<body>
<div class="container">
  <header>
    <div>
      <a class="back-link" href="/">← 返回测速主界面</a>
      <h1>%s · 节点测速与路由链路报告</h1>
      <div class="sub">来源：<code>%s</code>（已脱敏，不含密码/UUID） · %s · 实测时间：%s · 耗时 %.1fs · 跳过 %d 个占位项</div>
    </div>
    <button class="theme-btn" id="themeBtn" onclick="toggleTheme()">🌙 切换深色</button>
  </header>

  <section class="kpi-grid">
    <div class="kpi"><div class="kpi-label">可用节点 / 总数</div><div class="kpi-val"><span style="color:var(--green)">%d</span> / %d</div><div class="kpi-sub">不可用/超时：%d 个</div></div>
    <div class="kpi"><div class="kpi-label">最快延迟 (204)</div><div class="kpi-val" style="color:var(--accent)">%s</div><div class="kpi-sub">%s</div></div>
    <div class="kpi"><div class="kpi-label">国外 AI 解锁</div><div class="kpi-val" style="color:var(--green)">%s</div><div class="kpi-sub">%s</div></div>
    <div class="kpi"><div class="kpi-label">住宅 / 家宽 / ISP</div><div class="kpi-val" style="color:var(--purple)">%d</div><div class="kpi-sub">结合 PTR + ISP 校验</div></div>
    <div class="kpi"><div class="kpi-label">中转 / 套 CDN 分离</div><div class="kpi-val" style="color:var(--accent)">%d</div><div class="kpi-sub">入口 IP ≠ 落地 IP</div></div>
    <div class="kpi"><div class="kpi-label">绕路 / 名实不符</div><div class="kpi-val" style="color:var(--orange)">%d / %d</div><div class="kpi-sub">绕路节点 / 地区漂移</div></div>
  </section>

  <section class="group-grid">%s</section>

  <section class="summary-box">
    <div class="summary-row"><span class="summary-title">境内物理出海口</span>%s</div>
    <div class="summary-row"><span class="summary-title">跨境第一落地点</span>%s</div>
  </section>

  <section class="controls">
    <input id="q" type="text" placeholder="搜索节点名 / 协议 / IP / 城市 / 运营商 / PTR..." style="min-width:250px;" oninput="render()" />
    <select id="groupFilter" onchange="render()"><option value="">全部分组</option>%s</select>
    <select id="protoFilter" onchange="render()"><option value="">全部协议</option>%s</select>
    <select id="sortBy" onchange="render()">
      <option value="latency">按延迟升序（最快优先）</option>
      <option value="name">按节点名称</option>
    </select>
    <label class="chip-toggle"><input id="onlyAlive" type="checkbox" onchange="render()" /> 仅看可用</label>
    <label class="chip-toggle"><input id="onlyRes" type="checkbox" onchange="render()" /> 家宽/ISP</label>
    <label class="chip-toggle"><input id="onlyGPT" type="checkbox" onchange="render()" /> 解锁 GPT</label>
    <label class="chip-toggle"><input id="onlyClaude" type="checkbox" onchange="render()" /> 解锁 Claude</label>
    <label class="chip-toggle"><input id="onlyGemini" type="checkbox" onchange="render()" /> 解锁 Gemini</label>
    <label class="chip-toggle"><input id="onlyMismatch" type="checkbox" onchange="render()" /> 名实不符</label>
    <button class="btn" onclick="toggleAll(true)">全部展开</button>
    <button class="btn" onclick="toggleAll(false)">全部折叠</button>
    <button class="btn" onclick="resetFilters()">重置</button>
    <span class="count-info" id="countInfo"></span>
  </section>

  <section class="list" id="list"></section>
</div>

<script>
const DATA = %s;
let openSet = new Set();

function toggleTheme() {
  const isDark = document.body.classList.toggle('dark');
  document.getElementById('themeBtn').textContent = isDark ? '☀️ 切换浅色' : '🌙 切换深色';
}
function esc(s) { return String(s ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }
function msBadge(ok, ms, firstMs) {
  if (!ok || ms === null || ms === undefined) return '<span class="tag tag-fail">超时</span>';
  const cls = ms < 100 ? 'tag-fast' : (ms < 250 ? 'tag-mid' : 'tag-slow');
  return '<span class="tag ' + cls + '" title="首次握手: ' + (firstMs ?? ms) + ' ms">' + ms + ' ms</span>';
}
function filterByGroup(g) { document.getElementById('groupFilter').value = g; render(); }
function toggleCard(name) {
  if (openSet.has(name)) openSet.delete(name); else openSet.add(name);
  const el = document.querySelector('[data-node="' + CSS.escape(name) + '"]');
  if (el) el.classList.toggle('open', openSet.has(name));
}
function toggleAll(open) { if (open) DATA.forEach(r => openSet.add(r.name)); else openSet.clear(); render(); }
function resetFilters() {
  document.getElementById('q').value = '';
  document.getElementById('groupFilter').value = '';
  document.getElementById('protoFilter').value = '';
  document.getElementById('sortBy').value = 'latency';
  ['onlyAlive','onlyRes','onlyGPT','onlyClaude','onlyGemini','onlyMismatch'].forEach(id => document.getElementById(id).checked = false);
  render();
}
function aiBadge(label, status) {
  if (!status) return '';
  if (status === '解锁') return '<span class="tag tag-ok">' + label + ' ✓</span>';
  if (status === '受限') return '<span class="tag tag-mid">' + label + ' 盾</span>';
  return '<span class="tag tag-fail">' + label + ' ✗</span>';
}
function render() {
  const q = document.getElementById('q').value.trim().toLowerCase();
  const gf = document.getElementById('groupFilter').value;
  const pf = document.getElementById('protoFilter').value;
  const sortBy = document.getElementById('sortBy').value;
  const onlyAlive = document.getElementById('onlyAlive').checked;
  const onlyRes = document.getElementById('onlyRes').checked;
  const onlyGPT = document.getElementById('onlyGPT').checked;
  const onlyClaude = document.getElementById('onlyClaude').checked;
  const onlyGemini = document.getElementById('onlyGemini').checked;
  const onlyMismatch = document.getElementById('onlyMismatch').checked;

  let rows = DATA.filter(r => {
    if (gf && r.group !== gf) return false;
    if (pf && r.proto !== pf) return false;
    if (onlyAlive && !r.ok) return false;
    if (onlyRes && !(r.route.ip_type.includes('家宽') || r.route.ip_type.includes('ISP'))) return false;
    if (onlyGPT && (!r.ai || r.ai.chatgpt !== '解锁')) return false;
    if (onlyClaude && (!r.ai || r.ai.claude !== '解锁')) return false;
    if (onlyGemini && (!r.ai || r.ai.gemini !== '解锁')) return false;
    if (onlyMismatch && !r.region_mismatch) return false;
    if (q) {
      const hopStr = (r.hops || []).map(h => h.ip + ' ' + h.geo.label).join(' ');
      const hay = [r.name, r.proto, r.entry_ip, r.entry_loc, r.exit_ip, r.ptr, r.exit_country_cn, r.exit_city, r.exit_isp, r.route.cn_exit, hopStr].join(' ').toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });

  rows.sort((a, b) => {
    if (sortBy === 'latency') {
      const la = a.ok ? (a.latency_ms ?? 99999) : 999999;
      const lb = b.ok ? (b.latency_ms ?? 99999) : 999999;
      return la - lb;
    }
    return a.name.localeCompare(b.name, 'zh-CN');
  });

  document.getElementById('countInfo').textContent = '显示 ' + rows.length + ' / ' + DATA.length + ' 个节点';
  document.getElementById('list').innerHTML = rows.map(r => {
    const isOpen = openSet.has(r.name);
    const chainHtml = (r.route.waypoints && r.route.waypoints.length)
      ? r.route.waypoints.map(w => '<span class="hop-chip">' + esc(w) + '</span>').join('<span class="arrow">→</span>')
      : '<span class="muted">无路由数据</span>';

    let tags = '';
    if (r.ok) {
      if (r.route.ip_type.includes('家宽') || r.route.ip_type.includes('ISP')) tags += '<span class="tag tag-res">' + esc(r.route.ip_type) + '</span>';
      else tags += '<span class="tag tag-dc">' + esc(r.route.ip_type) + '</span>';
      if (r.route_mode === '直连') tags += '<span class="tag tag-ok">直连</span>';
      else if (r.route_mode) tags += '<span class="tag tag-blue">' + esc(r.route_mode) + '</span>';
      if (r.route.detour) tags += '<span class="tag tag-warn">' + esc(r.route.detour_reason) + '</span>';
      if (r.region_mismatch) tags += '<span class="tag tag-warn">名实不符</span>';
      if (r.ai && (r.ai.chatgpt || r.ai.claude || r.ai.gemini)) {
        tags += '<div style="margin-top:4px;">' + aiBadge('GPT', r.ai.chatgpt) + aiBadge('Claude', r.ai.claude) + aiBadge('Gemini', r.ai.gemini) + '</div>';
      }
    } else {
      tags = '<span class="tag tag-fail">不可用</span>';
    }

    const hopsTimeline = (r.hops || []).map(h => {
      const cls = h.ip === '*' ? 'tl-star' : (h.geo.is_cn ? 'tl-cn' : 'tl-os');
      const msTxt = h.ms !== null && h.ms !== undefined ? (h.ms + ' ms') : '*';
      return '<div class="tl-item ' + cls + '">' +
        '<span class="mono muted">#' + h.hop + '</span>' +
        '<span class="mono">' + esc(h.ip) + '</span>' +
        '<span class="mono">' + msTxt + '</span>' +
        '<span class="tl-geo">' + esc(h.geo.label) + '</span>' +
      '</div>';
    }).join('');

    return '<div class="node-card ' + (isOpen ? 'open' : '') + '" data-node="' + esc(r.name) + '">' +
      '<div class="node-head" data-name="' + encodeURIComponent(r.name) + '" onclick="toggleCard(decodeURIComponent(this.dataset.name))">' +
        '<div><strong>' + esc(r.name) + '</strong><div class="muted">' + esc(r.proto) + ' · 入口 <span class="mono">' + esc(r.entry_ip || 'DNS失败') + '</span></div></div>' +
        '<div>' + msBadge(r.ok, r.latency_ms, r.latency_first_ms) + '<div class="muted">' + (r.route.hop_count || 0) + ' 跳</div></div>' +
        '<div><div class="mono">' + esc(r.ok ? (r.exit_ip || '—') : '—') + '</div><div class="muted">' + (r.ok ? (esc(r.exit_country_cn) + ' ' + esc(r.exit_city) + (r.cf_colo ? ' · ' + esc(r.cf_colo) : '')) : '连接失败') + '</div></div>' +
        '<div><div><span class="tag tag-blue">' + esc(r.route.cn_exit) + '</span></div><div class="muted">首落: ' + esc(r.route.first_overseas) + (r.route.first_overseas_ms ? ' (' + r.route.first_overseas_ms + 'ms)' : '') + '</div></div>' +
        '<div class="chain">' + chainHtml + '</div>' +
        '<div>' + tags + '</div>' +
      '</div>' +
      '<div class="node-detail">' +
        '<div class="detail-meta">入口服务器：<span class="mono">' + esc(r.entry_ip || '无') + ':' + esc(r.entry_port) + '</span> (' + esc(r.entry_loc || '未知') + ') &nbsp;|&nbsp; 落地出口：<span class="mono">' + esc(r.exit_ip || '无') + '</span> · ' + esc(r.exit_isp || '无') + ' (' + esc(r.exit_as || '') + ') · PTR：<span class="mono">' + esc(r.ptr || '无') + '</span></div>' +
        '<div class="timeline">' + (hopsTimeline || '<div class="muted">未开启路由追踪或无逐跳数据</div>') + '</div>' +
      '</div>' +
    '</div>';
  }).join('');
}
render();
</script>
</body>
</html>`
