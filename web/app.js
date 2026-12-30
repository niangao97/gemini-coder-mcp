const I18N = {
  zh: {
    wizardTitle: "三步开始使用",
    collapse: "收起向导",
    expand: "展开向导",
    step1Title: "第 1 步：选择项目文件夹",
    step1Help: "选择 Gemini 可以读写的本地项目目录。所有文件工具都会被限制在这个文件夹内。",
    browse: "浏览文件夹",
    saveWorkspace: "使用此文件夹",
    step2Title: "第 2 步：启动安全隧道并获取链接",
    tabQuick: "免费临时地址（免注册，推荐新手）",
    tabNamed: "固定域名（重启不变）",
    tabCustom: "Tailscale Funnel / 自定义 HTTPS",
    quickCallout: "临时地址无需注册任何账号即可立刻使用；每次重启软件或电脑后地址会更新，届时只需回到这里点「重新复制链接」，在桌面端 Gemini 的自定义连接器里替换一下 URL 即可（3 秒完成）。",
    downloadCf: "一键下载 cloudflared",
    startTunnel: "启动免费隧道",
    stopTunnel: "停止隧道",
    namedHelp: "在 Cloudflare Zero Trust 创建 Named Tunnel，把 Token 和你的固定主机名贴到这里。重启后 URL 保持不变。",
    tokenLabel: "Cloudflare Tunnel Token",
    hostLabel: "固定主机名",
    startNamed: "启动固定域名隧道",
    customHelp: "如果你已经用 Tailscale Funnel 或自己的反向代理提供了 HTTPS，把完整地址贴在这里。",
    saveCustom: "使用此 HTTPS 地址",
    mcpLinkLabel: "把下面的 MCP 链接填到 Gemini 自定义连接器",
    copy: "复制",
    copyAgain: "重新复制链接",
    step3Title: "第 3 步：连接桌面端 Gemini 并开始写代码",
    copyPrompt: "一键复制推荐编程指令 (Antigravity 风格)",
    activity: "实时调用日志",
    changes: "代码变更与撤回",
    settings: "安全设置",
    pause: "暂停",
    resume: "继续",
    running: "运行中",
    paused: "已暂停",
    pickerTitle: "选择项目文件夹",
    pickerSelect: "选择当前文件夹",
    approvalTitle: "命令等待你的确认",
    riskyReason: "检测到可能有风险的命令",
    allReason: "当前策略要求每条命令都经过确认",
    allow: "允许",
    deny: "拒绝",
    rollback: "一键撤回 (Rollback)",
    rolledBack: "已撤回",
    approvalLabel: "命令审批策略",
    risky: "仅审批高风险命令（默认）",
    all: "每条命令都要审批",
    auto: "全部自动批准",
    securityNote: "文件工具被严格限制在工作区内。Shell 命令在工作区目录启动，但操作系统本身不能完全沙箱化，因此高风险命令默认需要你在本地面板批准。控制台和文件夹浏览接口只接受本机访问。",
    noChanges: "还没有文件变更。",
    noActivity: "等待 Gemini 调用工具…",
    cfMissing: "未检测到 cloudflared。点击上方按钮即可自动下载官方版本。",
    cfReady: "已找到 cloudflared：",
    localHint: "当前显示的是本机地址，Gemini 网页无法访问。请先启动隧道，再复制 https 链接。",
    copied: "已复制",
    pausedByUser: "已由用户暂停",
    resumed: "已继续",
    approvalUpdated: "审批状态已更新",
    filesChanged: "工作区文件已变更",
    kind_tool_call: "工具调用",
    kind_tool_result: "工具结果",
    kind_pause: "暂停开关",
    kind_approval: "命令审批",
    kind_rollback: "撤回",
    kind_change: "文件变更",
    kind_edit: "修改",
    kind_create: "新建",
    kind_delete: "删除",
    status_running: "进行中",
    status_ok: "成功",
    status_error: "失败",
    status_paused: "已暂停",
    status_update: "已更新",
    steps: [
      "打开 gemini.google.com（自定义应用目前需在网页端添加，之后可在桌面端 Gemini 使用）。",
      "进入 设置 → 关联应用 / Connected Apps → 自定义应用，粘贴上面的 MCP 链接，点击下一步。",
      "在弹出的授权页确认客户端名称和工作区范围，点击「批准」。",
      "回到 Gemini，切换到 Task 模式，用 @ 选中刚添加的自定义应用。",
      "粘贴推荐编程指令，描述你的开发任务，即可开始写代码。"
    ]
  },
  en: {
    wizardTitle: "Get started in 3 steps",
    collapse: "Collapse wizard",
    expand: "Expand wizard",
    step1Title: "Step 1: Choose a project folder",
    step1Help: "Pick the local project directory Gemini may read and write. File tools are confined to this folder.",
    browse: "Browse folders",
    saveWorkspace: "Use this folder",
    step2Title: "Step 2: Start a secure tunnel and copy the link",
    tabQuick: "Free temporary URL (no signup, recommended)",
    tabNamed: "Fixed domain (survives restarts)",
    tabCustom: "Tailscale Funnel / custom HTTPS",
    quickCallout: "The temporary URL works immediately with no account signup. After you restart the app or computer the address changes; come back here, click Copy link again, and replace the URL in the Gemini custom connector (about 3 seconds).",
    downloadCf: "Download cloudflared",
    startTunnel: "Start free tunnel",
    stopTunnel: "Stop tunnel",
    namedHelp: "Create a Named Tunnel in Cloudflare Zero Trust, then paste the token and your stable hostname here. The URL stays the same across restarts.",
    tokenLabel: "Cloudflare Tunnel Token",
    hostLabel: "Fixed hostname",
    startNamed: "Start named tunnel",
    customHelp: "If Tailscale Funnel or your own reverse proxy already provides HTTPS, paste the full URL here.",
    saveCustom: "Use this HTTPS URL",
    mcpLinkLabel: "Paste this MCP URL into the Gemini custom connector",
    copy: "Copy",
    copyAgain: "Copy link again",
    step3Title: "Step 3: Connect Gemini Desktop and start coding",
    copyPrompt: "Copy recommended coding prompt (Antigravity style)",
    activity: "Live Activity",
    changes: "Diff & Rollback",
    settings: "Safety settings",
    pause: "Pause",
    resume: "Resume",
    running: "Running",
    paused: "Paused",
    pickerTitle: "Choose a project folder",
    pickerSelect: "Select current folder",
    approvalTitle: "A command is waiting for your confirmation",
    riskyReason: "potentially dangerous command",
    allReason: "every command requires approval",
    allow: "Allow",
    deny: "Deny",
    rollback: "Rollback",
    rolledBack: "Rolled back",
    approvalLabel: "Command approval policy",
    risky: "Approve risky commands only (default)",
    all: "Approve every command",
    auto: "Auto-approve all",
    securityNote: "File tools are strictly confined to the workspace. Shell commands start in the workspace directory, but the OS cannot fully sandbox a shell, so risky commands wait for local approval by default. The dashboard and folder browser accept localhost requests only.",
    noChanges: "No file changes yet.",
    noActivity: "Waiting for Gemini tool calls…",
    cfMissing: "cloudflared was not found. Use the button above to download the official build.",
    cfReady: "cloudflared found: ",
    localHint: "This is still a local address. Gemini on the web cannot reach it. Start a tunnel, then copy the https link.",
    copied: "Copied",
    pausedByUser: "Paused by user",
    resumed: "Resumed",
    approvalUpdated: "Approval state updated",
    filesChanged: "Workspace files changed",
    kind_tool_call: "Tool call",
    kind_tool_result: "Tool result",
    kind_pause: "Pause switch",
    kind_approval: "Command approval",
    kind_rollback: "Rollback",
    kind_change: "File change",
    kind_edit: "Edit",
    kind_create: "Create",
    kind_delete: "Delete",
    status_running: "Running",
    status_ok: "OK",
    status_error: "Error",
    status_paused: "Paused",
    status_update: "Updated",
    steps: [
      "Open gemini.google.com (custom apps are added on the web, then available in Gemini Desktop).",
      "Go to Settings → Connected Apps → Custom apps, paste the MCP URL above, and click Next.",
      "On the consent page, confirm the client name and workspace scope, then click Approve.",
      "Return to Gemini, switch to Task mode, and @-mention the custom app.",
      "Paste the recommended coding prompt, describe the task, and start coding."
    ]
  }
};

const state = {
  lang: "zh",
  status: null,
  pickerPath: "",
  wizardOpen: true
};

const $ = (id) => document.getElementById(id);

function t(key) { return I18N[state.lang][key]; }

function applyI18n() {
  document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
  $("langBtn").textContent = state.lang === "zh" ? "EN" : "中";
  $("wizardTitle").textContent = t("wizardTitle");
  $("toggleWizard").textContent = state.wizardOpen ? t("collapse") : t("expand");
  $("step1Title").textContent = t("step1Title");
  $("step1Help").textContent = t("step1Help");
  $("browseBtn").textContent = t("browse");
  $("saveWorkspaceBtn").textContent = t("saveWorkspace");
  $("step2Title").textContent = t("step2Title");
  $("tabQuick").textContent = t("tabQuick");
  $("tabNamed").textContent = t("tabNamed");
  $("tabCustom").textContent = t("tabCustom");
  $("quickCallout").textContent = t("quickCallout");
  $("downloadCfBtn").textContent = t("downloadCf");
  $("startTunnelBtn").textContent = t("startTunnel");
  $("stopTunnelBtn").textContent = t("stopTunnel");
  $("namedHelp").textContent = t("namedHelp");
  $("tokenLabel").textContent = t("tokenLabel");
  $("hostLabel").textContent = t("hostLabel");
  $("startNamedBtn").textContent = t("startNamed");
  $("customHelp").textContent = t("customHelp");
  $("saveCustomBtn").textContent = t("saveCustom");
  $("mcpLinkLabel").textContent = t("mcpLinkLabel");
  $("copyMcpBtn").textContent = t("copy");
  $("copyPublicBtn").textContent = t("copyAgain");
  $("step3Title").textContent = t("step3Title");
  $("copyPromptBtn").textContent = t("copyPrompt");
  $("tabActivity").textContent = t("activity");
  $("tabChanges").textContent = t("changes");
  $("tabSettings").textContent = t("settings");
  $("activityTitle").textContent = t("activity");
  $("changesTitle").textContent = t("changes");
  $("settingsTitle").textContent = t("settings");
  $("pickerTitle").textContent = t("pickerTitle");
  $("pickerSelect").textContent = t("pickerSelect");
  $("approvalLabel").textContent = t("approvalLabel");
  $("approvalMode").options[0].textContent = t("risky");
  $("approvalMode").options[1].textContent = t("all");
  $("approvalMode").options[2].textContent = t("auto");
  $("securityNote").textContent = t("securityNote");
  $("geminiSteps").innerHTML = t("steps").map((s) => `<li>${escapeHtml(s)}</li>`).join("");
  renderStatus();
}

async function api(path, opts) {
  const res = await fetch(path, opts);
  if (!res.ok) throw new Error(await res.text());
  const ct = res.headers.get("content-type") || "";
  if (ct.includes("application/json")) return res.json();
  return res.text();
}

async function refreshStatus() {
  state.status = await api("/api/status");
  if (state.status.lang) state.lang = state.status.lang;
  renderStatus();
}

function renderStatus() {
  const st = state.status;
  if (!st) return;
  $("versionLabel").textContent = `${st.name} ${st.version}`;
  $("workspaceInput").value = st.workspace || $("workspaceInput").value;
  $("statusPill").textContent = st.paused ? t("paused") : t("running");
  $("statusPill").classList.toggle("paused", !!st.paused);
  $("pauseBtn").textContent = st.paused ? t("resume") : t("pause");
  const mcp = st.mcp_url || st.local_mcp;
  $("mcpUrl").textContent = mcp;
  $("publicMcp").textContent = mcp;
  const localOnly = !String(mcp).startsWith("https://");
  $("localHint").classList.toggle("hidden", !localOnly);
  $("localHint").textContent = t("localHint");
  const tunnel = st.tunnel || {};
  $("cfStatus").textContent = tunnel.cloudflared_ok ? (t("cfReady") + tunnel.cloudflared_path) : t("cfMissing");
  $("approvalMode").value = st.approval || "risky";
  renderApprovals(st.pending || []);
}

function renderApprovals(list) {
  const box = $("approvalBanner");
  if (!list.length) {
    box.classList.add("hidden");
    box.innerHTML = "";
    return;
  }
  box.classList.remove("hidden");
  box.innerHTML = `<strong>${escapeHtml(t("approvalTitle"))}</strong>` + list.map((p) => `
    <div>
      <div class="muted">${escapeHtml(translateReason(p.reason))}</div>
      <code>${escapeHtml(p.command)}</code>
      <div class="row">
        <button class="primary" data-allow="${p.id}" type="button">${t("allow")}</button>
        <button class="ghost" data-deny="${p.id}" type="button">${t("deny")}</button>
      </div>
    </div>`).join("");
}

async function refreshActivity() {
  const events = await api("/api/activity");
  const list = $("activityList");
  if (!events.length) {
    list.innerHTML = `<div class="muted">${t("noActivity")}</div>`;
    return;
  }
  list.innerHTML = events.slice().reverse().map((ev) => `
    <div class="log-item">
      <div class="meta">${escapeHtml(formatTime(ev.time))} · ${escapeHtml(labelKind(ev.kind))} · ${escapeHtml(labelStatus(ev.status))} ${ev.duration_ms ? ev.duration_ms + "ms" : ""}</div>
      <strong>${escapeHtml(ev.tool || translateMessage(ev.message) || "")}</strong>
      ${ev.detail ? `<pre>${escapeHtml(ev.detail)}</pre>` : ""}
    </div>`).join("");
}

function formatTime(value) {
  if (!value) return "";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return d.toLocaleString(state.lang === "zh" ? "zh-CN" : "en");
}

function labelKind(kind) {
  const key = "kind_" + kind;
  return I18N[state.lang][key] || kind || "";
}

function labelStatus(status) {
  const key = "status_" + status;
  return I18N[state.lang][key] || status || "";
}

function translateReason(reason) {
  if (reason === "potentially dangerous command") return t("riskyReason");
  if (reason === "every command requires approval") return t("allReason");
  return reason || "";
}

function translateMessage(message) {
  if (!message) return "";
  const map = {
    "Paused by user": t("pausedByUser"),
    "Resumed": t("resumed"),
    "approval state changed": t("approvalUpdated"),
    "workspace files changed": t("filesChanged")
  };
  return map[message] || message;
}

async function refreshChanges() {
  const changes = await api("/api/changes");
  const list = $("changesList");
  if (!changes.length) {
    list.innerHTML = `<div class="muted">${t("noChanges")}</div>`;
    return;
  }
  list.innerHTML = changes.map((ch) => `
    <div class="change">
      <div class="meta">${escapeHtml(formatTime(ch.created_at))} · ${escapeHtml(labelKind(ch.kind) || ch.kind)} · ${escapeHtml(ch.path)}</div>
      <div class="diff">${colorDiff(ch.diff || "")}</div>
      <div class="row">
        ${ch.rolled_back ? `<span class="muted">${t("rolledBack")}</span>` : `<button class="primary" data-rollback="${ch.id}" type="button">${t("rollback")}</button>`}
      </div>
    </div>`).join("");
}

function colorDiff(diff) {
  return escapeHtml(diff).split("\n").map((line) => {
    if (line.startsWith("+") && !line.startsWith("+++")) return `<div class="add">${line}</div>`;
    if (line.startsWith("-") && !line.startsWith("---")) return `<div class="del">${line}</div>`;
    if (line.startsWith("@@") || line.startsWith("---") || line.startsWith("+++")) return `<div class="hdr">${line}</div>`;
    return `<div>${line}</div>`;
  }).join("");
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    const ta = document.createElement("textarea");
    ta.value = text;
    document.body.appendChild(ta);
    ta.select();
    document.execCommand("copy");
    ta.remove();
  }
  toast(t("copied"));
}

function flash(btn, original) {
  btn.textContent = t("copied");
  clearTimeout(btn._timer);
  btn._timer = setTimeout(() => { btn.textContent = original; }, 1200);
}

function toast(message) {
  const el = $("toast");
  el.textContent = message;
  el.classList.remove("hidden");
  clearTimeout(toast._timer);
  toast._timer = setTimeout(() => el.classList.add("hidden"), 1400);
}

function humanError(err) {
  const raw = String(err && err.message || err);
  try {
    const parsed = JSON.parse(raw);
    if (parsed.error) return localizeError(parsed.error);
  } catch {}
  return localizeError(raw);
}

function localizeError(message) {
  if (message.includes("cloudflared not found")) return t("cfMissing");
  return message;
}

function setTunnelMode(mode) {
  document.querySelectorAll("#tunnelTabs .tab").forEach((el) => el.classList.toggle("active", el.dataset.mode === mode));
  $("quickPanel").classList.toggle("hidden", mode !== "quick");
  $("namedPanel").classList.toggle("hidden", mode !== "named");
  $("customPanel").classList.toggle("hidden", mode !== "custom");
}

async function openPicker(path) {
  $("picker").classList.remove("hidden");
  await loadPicker(path || "");
}

async function loadPicker(path) {
  const q = path ? `?path=${encodeURIComponent(path)}` : "";
  const data = await api("/api/fs/browse" + q);
  state.pickerPath = data.path || "";
  $("pickerPath").textContent = data.path || "/";
  $("pickerUp").onclick = () => loadPicker(data.parent || "");
  $("pickerList").innerHTML = (data.entries || []).map((e) =>
    `<button type="button" data-path="${escapeAttr(e.path)}">${escapeHtml(e.name)}</button>`
  ).join("") || `<div class="muted" style="padding:12px">—</div>`;
}

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
function escapeAttr(s) { return escapeHtml(s); }

function bind() {
  $("langBtn").onclick = async () => {
    state.lang = state.lang === "zh" ? "en" : "zh";
    await api("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ lang: state.lang }) });
    applyI18n();
    refreshActivity();
    refreshChanges();
  };
  $("toggleWizard").onclick = () => {
    state.wizardOpen = !state.wizardOpen;
    $("wizardBody").classList.toggle("hidden", !state.wizardOpen);
    $("toggleWizard").textContent = state.wizardOpen ? t("collapse") : t("expand");
  };
  $("browseBtn").onclick = () => openPicker($("workspaceInput").value);
  $("closePicker").onclick = () => $("picker").classList.add("hidden");
  $("pickerSelect").onclick = () => {
    if (state.pickerPath) $("workspaceInput").value = state.pickerPath;
    $("picker").classList.add("hidden");
  };
  $("pickerList").onclick = (e) => {
    const btn = e.target.closest("button[data-path]");
    if (btn) loadPicker(btn.dataset.path);
  };
  $("saveWorkspaceBtn").onclick = async () => {
    await api("/api/workspace", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ path: $("workspaceInput").value }) });
    await refreshStatus();
  };
  document.querySelectorAll("#tunnelTabs .tab").forEach((el) => {
    el.onclick = () => setTunnelMode(el.dataset.mode);
  });
  $("downloadCfBtn").onclick = async () => {
    $("downloadCfBtn").disabled = true;
    try { await api("/api/tunnel/download-cloudflared", { method: "POST" }); await refreshStatus(); }
    catch (err) { toast(humanError(err)); }
    $("downloadCfBtn").disabled = false;
  };
  $("startTunnelBtn").onclick = async () => {
    try { await api("/api/tunnel/start", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ mode: "quick" }) }); await refreshStatus(); }
    catch (err) { toast(humanError(err)); $("cfStatus").textContent = humanError(err); }
  };
  $("stopTunnelBtn").onclick = async () => { await api("/api/tunnel/stop", { method: "POST" }); await refreshStatus(); };
  $("startNamedBtn").onclick = async () => {
    try {
      await api("/api/tunnel/start", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ mode: "named", named_token: $("namedToken").value, named_hostname: $("namedHost").value }) });
      await refreshStatus();
    } catch (err) { toast(humanError(err)); }
  };
  $("saveCustomBtn").onclick = async () => {
    try {
      await api("/api/tunnel/start", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ mode: "custom", custom_url: $("customUrl").value }) });
      await refreshStatus();
    } catch (err) { toast(humanError(err)); }
  };
  $("copyMcpBtn").onclick = async () => {
    await copyText($("mcpUrl").textContent);
    flash($("copyMcpBtn"), t("copy"));
  };
  $("copyPublicBtn").onclick = async () => {
    await copyText($("publicMcp").textContent);
    flash($("copyPublicBtn"), t("copyAgain"));
  };
  $("copyPromptBtn").onclick = async () => {
    const data = await api("/api/prompt?lang=" + state.lang);
    await copyText(data.prompt);
    flash($("copyPromptBtn"), t("copyPrompt"));
  };
  $("pauseBtn").onclick = async () => {
    const paused = state.status && state.status.paused;
    await api(paused ? "/api/resume" : "/api/pause", { method: "POST" });
    await refreshStatus();
  };
  $("approvalMode").onchange = async () => {
    await api("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ approval_mode: $("approvalMode").value }) });
  };
  document.querySelectorAll(".work-tabs .tab").forEach((el) => {
    el.onclick = () => {
      document.querySelectorAll(".work-tabs .tab").forEach((x) => x.classList.toggle("active", x === el));
      if (el.dataset.panel === "settings") {
        $("panel-settings").classList.remove("hidden");
      } else {
        $("panel-settings").classList.add("hidden");
        $("panel-" + el.dataset.panel).scrollIntoView({ behavior: "smooth", block: "start" });
      }
      if (el.dataset.panel === "changes") refreshChanges();
    };
  });
  $("approvalBanner").onclick = async (e) => {
    const allow = e.target.closest("[data-allow]");
    const deny = e.target.closest("[data-deny]");
    if (allow) await api(`/api/approvals/${allow.dataset.allow}/allow`, { method: "POST" });
    if (deny) await api(`/api/approvals/${deny.dataset.deny}/deny`, { method: "POST" });
    await refreshStatus();
  };
  $("changesList").onclick = async (e) => {
    const btn = e.target.closest("[data-rollback]");
    if (!btn) return;
    await api(`/api/changes/${btn.dataset.rollback}/rollback`, { method: "POST" });
    await refreshChanges();
  };
}

function connectSSE() {
  const es = new EventSource("/api/events");
  es.addEventListener("activity", () => {
    refreshStatus();
    refreshActivity();
    refreshChanges();
  });
}

async function boot() {
  bind();
  applyI18n();
  await refreshStatus();
  applyI18n();
  await refreshActivity();
  await refreshChanges();
  connectSSE();
  setInterval(refreshStatus, 4000);
}

boot().catch((err) => {
  document.body.insertAdjacentHTML("beforeend", `<pre>${escapeHtml(err.message)}</pre>`);
});
