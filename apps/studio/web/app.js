(() => {
  "use strict";

  const I18N = {
    "zh-CN": {
      "top.new": "新建",
      "top.import": "导入",
      "top.preview": "桌面热推预览",
      "top.restore": "恢复正式",
      "rt.online": "Runtime ·",
      "rt.offline": "Runtime 未运行",
      "nav.core": "4 核心骨架",
      "nav.req": "必选",
      "nav.optional": "可选扩展",
      "nav.tools": "配置与校准",
      "tab.behaviors": "自主行为 (遛弯/趴边)",
      "tab.hitboxes": "触摸热区",
      "tab.dialogues": "台词与语音",
      "tab.config": "配置项",
      "tab.anchors": "对齐红线校准",
      "tab.assets": "素材库",
      "sidebar.autosave": "实时保存 · UTF-8 TOML",
      "mode.preview": "预览",
      "mode.hitbox": "框选热区",
      "mode.anchors": "对齐红线",
      "bg.silhouette": "Iris 剪影台",
      "bg.checker": "棋盘透明",
      "bg.dark": "深色桌面",
      "bg.light": "浅色桌面",
      "bg.raw": "原图",
      "stage.empty": "在右侧拖入或选择视频 / 透明立绘",
      "sim.title": "模拟预览",
      "sim.multi": "多 Agent",
      "export.pack": "导出 .aafpack",
      "export.activate": "打包并激活",
      "val.ok": "{ready}/{total} 骨架完备 · 可打包",
      "val.err": "{count} 项校验错误 ({ready}/{total})",
      "modal.new.title": "新建角色包草稿",
      "modal.new.desc": "自动生成带有 Iris 剪影占位的 4 核心骨架态（立即可校验与热推预览），之后拖入视频或立绘替换即可。",
      "modal.new.id": "角色包 ID (英文 / 连字符)",
      "modal.new.name": "角色名称",
      "modal.new.author": "作者",
      "modal.new.create": "创建并打开",
      "modal.state.title": "新增扩展状态",
      "modal.state.desc": "输入扩展状态标识符（仅支持小写英文、数字、下划线或连字符，如 sleeping、thinking）。",
      "modal.state.key": "状态 Key",
      "modal.import.title": "导入 / 克隆现有角色包",
      "modal.import.desc": "可直接从本机已安装的 .aafpack 克隆草稿进行二次编辑，或拖拽本地 .aafpack 文件。",
      "modal.import.drop": "点击选择或拖拽本地 .aafpack 文件到此处",
      "modal.val.title": "角色包契约校验报告",
      "common.cancel": "取消",
      "common.close": "关闭",
      "common.ok": "确定",
      "common.unset": "（未配置）",
      "common.dropHint": "拖拽或选择",
      "adv.title": "Advanced · 高级参数",
      "st.idle": "Idle 待机",
      "st.working": "Working 工作中",
      "st.asking": "Asking 待确认",
      "st.error": "Error 异常",
      "st.done": "Done 完工动作",
      "st.reqDesc": "设置该状态的主循环视频或静图；倍速、切入/退场过渡动画等在下方 Advanced 展开。",
      "st.optDesc": "完全可选状态；未配置或禁用时，运行时会平滑回退到核心骨架态。",
      "cfg.title": "配置项 · Config & Settings",
      "cfg.desc": "编辑角色包身份、画布、称呼与渲染模式；多 Agent 光点微调与原始清单收纳在 Advanced。",
      "cfg.identity": "身份与画布",
      "cfg.renderer": "渲染器与称呼"
    },
    "en-US": {
      "top.new": "New",
      "top.import": "Import",
      "top.preview": "Preview Live",
      "top.restore": "Restore",
      "rt.online": "Runtime ·",
      "rt.offline": "Runtime Offline",
      "nav.core": "BACKBONE · 4",
      "nav.req": "Required",
      "nav.optional": "OPTIONAL",
      "nav.tools": "CONFIG & TOOLS",
      "tab.behaviors": "Behaviors (Stroll / Peek)",
      "tab.hitboxes": "Touch Hitboxes",
      "tab.dialogues": "Dialogues & Audio",
      "tab.config": "Configuration",
      "tab.anchors": "Anchor Redlines",
      "tab.assets": "Asset Library",
      "sidebar.autosave": "Auto-saved · UTF-8 TOML",
      "mode.preview": "Preview",
      "mode.hitbox": "Hitboxes",
      "mode.anchors": "Redlines",
      "bg.silhouette": "Iris Silhouette",
      "bg.checker": "Checker",
      "bg.dark": "Dark Desk",
      "bg.light": "Light Desk",
      "bg.raw": "Raw",
      "stage.empty": "Drop or pick a video / transparent PNG on the right",
      "sim.title": "Simulate",
      "sim.multi": "Multi-Agent",
      "export.pack": "Export .aafpack",
      "export.activate": "Pack & Activate",
      "val.ok": "{ready}/{total} Backbone Ready",
      "val.err": "{count} Validation Error(s) ({ready}/{total})",
      "modal.new.title": "New Avatar Draft",
      "modal.new.desc": "Scaffolds 4 Iris-silhouette placeholder states ready to preview immediately; drop your own videos or sprites anytime.",
      "modal.new.id": "Pack ID (lowercase slug)",
      "modal.new.name": "Display Name",
      "modal.new.author": "Author",
      "modal.new.create": "Create & Open",
      "modal.state.title": "Add Custom State",
      "modal.state.desc": "Enter a lowercase state key (letters, digits, - or _, e.g. sleeping, thinking).",
      "modal.state.key": "State Key",
      "modal.import.title": "Import / Clone Pack",
      "modal.import.desc": "Clone an installed .aafpack into an editable draft or drop a local .aafpack archive below.",
      "modal.import.drop": "Click or drop a local .aafpack file here",
      "modal.val.title": "Pack Validation Report",
      "common.cancel": "Cancel",
      "common.close": "Close",
      "common.ok": "OK",
      "common.unset": "(Unassigned)",
      "common.dropHint": "Drop or pick",
      "adv.title": "Advanced Settings",
      "st.idle": "Idle",
      "st.working": "Working",
      "st.asking": "Asking",
      "st.error": "Error",
      "st.done": "Done (Optional)",
      "st.reqDesc": "Assign main loop video or image; playback speed, loop trim, and enter/exit clips live under Advanced.",
      "st.optDesc": "Optional state; safely falls back to the 4 backbone states when omitted or disabled.",
      "cfg.title": "Configuration",
      "cfg.desc": "Edit pack identity, canvas size, default names, and renderer mode; multi-agent physics and raw TOML live under Advanced.",
      "cfg.identity": "Identity & Canvas",
      "cfg.renderer": "Renderer & Naming"
    }
  };

  const BACKBONE_KEYS = ["idle", "working", "asking", "error"];
  const ICON_PLAY = `<svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><polygon points="6 4 20 12 6 20 6 4"/></svg>`;
  const ICON_PAUSE = `<svg viewBox="0 0 24 24" width="11" height="11" fill="currentColor"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>`;
  const ICON_EYE = `<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>`;
  const ICON_UPLOAD = `<svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>`;
  const ICON_CLEAR = `<svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>`;
  const ICON_DEL = `<svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2"><polyline points="3 6 5 6 21 6"/><path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6"/><path d="M10 11v6M14 11v6"/></svg>`;
  const ICON_CHEV = `<svg class="dd-chev" viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"><polyline points="6 9 12 15 18 9"/></svg>`;

  const state = {
    projects: [],
    installed: [],
    current: null,
    activeTab: "config",
    toolMode: "preview",
    backdrop: "silhouette",
    theme: localStorage.getItem("aaf-studio-theme") || "dark",
    lang: localStorage.getItem("aaf-studio-lang") || "zh-CN",
    selectedHitbox: -1,
    previewMediaPath: "",
    previewKind: "",
    previewOnce: false,
    previewReturnTo: "",
    previewLoopStartMs: 0,
    previewLoopEndMs: 0,
    seqImages: [],
    seqSpeed: 1.0,
    seqStartedAt: 0,
    dlgLocale: "",
    bubbleTimer: null,
    saveTimer: null,
    dragging: null,
    advOpen: {}
  };

  const $ = (sel) => document.querySelector(sel);
  const canvas = $("#previewCanvas");
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  const offCanvas = document.createElement("canvas");
  const offCtx = offCanvas.getContext("2d", { willReadFrequently: true });
  const overlaySvg = $("#overlaySvg");
  const guideBadges = $("#guideBadges");
  const srcVideo = $("#srcVideo");
  const srcImg = $("#srcImg");
  const audioEl = $("#auditionPlayer");

  function t(key, vars = {}) {
    const dict = I18N[state.lang] || I18N["zh-CN"];
    let str = dict[key] ?? I18N["zh-CN"][key] ?? key;
    for (const [k, v] of Object.entries(vars)) str = str.replace(`{${k}}`, String(v));
    return str;
  }

  function applyLang(lang) {
    state.lang = lang === "en-US" ? "en-US" : "zh-CN";
    localStorage.setItem("aaf-studio-lang", state.lang);
    document.documentElement.lang = state.lang;
    document.querySelectorAll("#langSwitch .seg").forEach(b => b.classList.toggle("active", b.dataset.langVal === state.lang));
    document.querySelectorAll("[data-i18n]").forEach(el => { el.textContent = t(el.dataset.i18n); });
    renderProjectDropdown();
    renderNavigation();
    renderValidationDock();
    renderInspector();
    refreshRuntimeStatus();
  }

  function applyTheme(theme) {
    state.theme = theme === "light" ? "light" : "dark";
    document.documentElement.setAttribute("data-theme", state.theme);
    localStorage.setItem("aaf-studio-theme", state.theme);
    document.querySelectorAll("#themeSwitch .seg").forEach(b => b.classList.toggle("active", b.dataset.themeVal === state.theme));
  }

  function fireSweep(el) {
    if (!el || !el.classList.contains("select-sweep")) return;
    el.setAttribute("data-sweeping", "false");
    requestAnimationFrame(() => el.setAttribute("data-sweeping", "true"));
  }

  function toast(msg, type = "ok") {
    const el = document.createElement("div");
    el.className = `toast toast-${type}`;
    el.textContent = msg;
    $("#toastStack").appendChild(el);
    setTimeout(() => el.remove(), 3200);
  }

  function closeAllDropdowns() {
    document.querySelectorAll(".dd-menu").forEach(m => m.classList.add("hidden"));
  }

  // Reusable Pixel-Aligned Custom Dropdown (replaces ugly native <select>)
  function createDropdown(options, currentVal, onSelect, fullWidth = true) {
    const wrap = document.createElement("div");
    wrap.className = "studio-dropdown";

    const cur = options.find(o => o.value === currentVal);
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = `dd-trigger ${fullWidth ? "dd-trigger-full" : ""} calm-ctl`;
    btn.innerHTML = `<span class="dd-label">${esc(cur ? cur.label : (currentVal || t("common.unset")))}</span>${ICON_CHEV}`;

    const menu = document.createElement("div");
    menu.className = "dd-menu hidden";
    for (const opt of options) {
      const item = document.createElement("button");
      item.type = "button";
      item.className = `dd-item ${opt.value === currentVal ? "selected" : ""}`;
      item.innerHTML = `<span class="dd-label">${esc(opt.label)}</span>${opt.sub ? `<span class="dd-item-sub">${esc(opt.sub)}</span>` : ""}`;
      item.onclick = (e) => {
        e.stopPropagation();
        closeAllDropdowns();
        btn.querySelector(".dd-label").textContent = opt.label;
        onSelect(opt.value);
      };
      menu.appendChild(item);
    }

    btn.onclick = (e) => {
      e.stopPropagation();
      const wasHidden = menu.classList.contains("hidden");
      closeAllDropdowns();
      if (wasHidden) menu.classList.remove("hidden");
    };

    wrap.appendChild(btn);
    wrap.appendChild(menu);
    return wrap;
  }

  async function api(url, opts = {}) {
    const res = await fetch(url, opts);
    const text = await res.text();
    let data = {};
    try { data = text ? JSON.parse(text) : {}; } catch { data = { raw: text }; }
    if (!res.ok) throw new Error(data.error || data.message || `HTTP ${res.status}`);
    return data;
  }

  async function refreshRuntimeStatus() {
    try {
      const st = await api("/studio/api/runtime/status");
      const pill = $("#runtimePill");
      const txt = $("#runtimeText");
      if (st.online) {
        const packName = st.health?.activePack?.name || "OK";
        txt.textContent = `${t("rt.online")} ${packName}`;
        pill.className = "pill pill-runtime pill-ok";
      } else {
        txt.textContent = t("rt.offline");
        pill.className = "pill pill-runtime";
      }
    } catch {
      $("#runtimeText").textContent = t("rt.offline");
      $("#runtimePill").className = "pill pill-runtime";
    }
  }

  function renderProjectDropdown() {
    const label = $("#projectLabel");
    const menu = $("#projectMenu");
    if (!label || !menu) return;
    menu.innerHTML = "";
    const curProj = state.projects.find(p => state.current && p.id === state.current.id);
    label.textContent = curProj ? `${curProj.name || curProj.id} · v${curProj.version || "1.0.0"}` : "—";

    for (const p of state.projects) {
      const item = document.createElement("button");
      item.type = "button";
      const isSel = state.current && p.id === state.current.id;
      item.className = `dd-item ${isSel ? "selected" : ""}`;
      const canDel = state.projects.length > 1;
      item.innerHTML = `<span class="dd-label">${esc(p.name || p.id)}</span>
        <span class="dd-item-actions">
          <span class="dd-item-sub">v${esc(p.version || "1.0.0")}</span>
          ${canDel ? `<span class="dd-del-btn" data-del-proj="${esc(p.id)}" title="Delete">✕</span>` : ""}
        </span>`;
      item.onclick = async (e) => {
        e.stopPropagation();
        const delBtn = e.target.closest("[data-del-proj]");
        if (delBtn) {
          const delId = delBtn.dataset.delProj;
          try {
            await api(`/studio/api/projects/${encodeURIComponent(delId)}`, { method: "DELETE" });
            toast(state.lang === "zh-CN" ? `已删除草稿 ${delId}` : `Deleted draft ${delId}`);
            if (state.current?.id === delId) state.current = null;
            await loadProjectList();
          } catch (err) {
            toast(err.message, "err");
          }
          return;
        }
        closeAllDropdowns();
        openProject(p.id);
      };
      menu.appendChild(item);
    }
  }

  async function loadProjectList(selectId = "") {
    const data = await api("/studio/api/projects");
    state.projects = data.projects || [];
    state.installed = data.installed || [];

    if (state.projects.length === 0) {
      const created = await api("/studio/api/projects/new", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ id: "starter-avatar", name: "Iris Draft", author: "Creator" })
      });
      await loadProjectList(created.id);
      return;
    }

    const target = selectId || (state.current && state.current.id) || state.projects[0].id;
    await openProject(target);
  }

  async function openProject(id) {
    const detail = await api(`/studio/api/projects/${encodeURIComponent(id)}`);
    ensureDefaults(detail);
    state.current = detail;
    state.selectedHitbox = detail.config.hitboxes?.length ? 0 : -1;
    renderProjectDropdown();
    syncCanvasSize();
    renderNavigation();
    renderValidationDock();
    selectPreviewForCurrentTab();
    renderInspector();
    renderOverlay();
  }

  function ensureDefaults(detail) {
    const c = detail.config;
    c.meta = c.meta || { id: detail.id, name: detail.id, version: "1.0.0", defaultNames: { self: "我", user: "User" } };
    c.meta.defaultNames = c.meta.defaultNames || { self: c.meta.name || "我", user: "User" };
    c.canvas = c.canvas || { width: 240, height: 430 };
    c.renderer = c.renderer || { type: "chroma_video", chromaColor: "#00FF00", similarity: 0.36, smoothness: 0.10, spillSuppress: 0.95 };
    c.states = c.states || {};
    c.behaviors = c.behaviors || {};
    c.anchors = c.anchors || {};
    if (!c.anchors.windowTopLedge) c.anchors.windowTopLedge = 0.399;
    if (!c.anchors.windowTopHead) c.anchors.windowTopHead = 0.285;
    if (!c.anchors.taskbarOffset) c.anchors.taskbarOffset = 0.936;
    if (!c.anchors.sideInset) c.anchors.sideInset = 0.070;
    c.multiagent = c.multiagent || { style: "fairy_glow", maxWisps: 8, rimLightStrength: 0.14, trailLength: 8, colors: {} };
    c.interaction = c.interaction || {};
    c.hitboxes = c.hitboxes || [];

    const d = detail.dialogues || {};
    d.lang = d.lang || "zh-CN";
    if (typeof d.subProbability !== "number") d.subProbability = 0.10;
    d.states = d.states || {};
    d.touch = d.touch || {};
    d.workingThoughts = d.workingThoughts || [];
    detail.dialogues = d;

    const locs = detail.localeDialogues || {};
    for (const [tag, ld] of Object.entries(locs)) {
      ld.lang = ld.lang || tag;
      if (typeof ld.subProbability !== "number") ld.subProbability = 0.10;
      ld.states = ld.states || {};
      ld.touch = ld.touch || {};
      ld.workingThoughts = ld.workingThoughts || [];
    }
    detail.localeDialogues = locs;
    if (state.dlgLocale && !locs[state.dlgLocale]) state.dlgLocale = "";
  }

  function activeDialogueConfig() {
    if (!state.current) return null;
    if (state.dlgLocale && state.current.localeDialogues?.[state.dlgLocale]) {
      return state.current.localeDialogues[state.dlgLocale];
    }
    return state.current.dialogues;
  }

  function scheduleSave(immediate = false) {
    if (!state.current) return;
    if (state.saveTimer) clearTimeout(state.saveTimer);
    const run = async () => {
      try {
        const updated = await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/config`, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            config: state.current.config,
            dialogues: state.current.dialogues,
            localeDialogues: state.current.localeDialogues || {}
          })
        });
        ensureDefaults(updated);
        state.current.validation = updated.validation;
        state.current.assets = updated.assets;
        renderProjectDropdown();
        renderNavigation();
        renderValidationDock();
      } catch (err) {
        toast("Save failed: " + err.message, "err");
      }
    };
    if (immediate) return run();
    state.saveTimer = setTimeout(run, 340);
  }

  function syncPresetsFromCanvas(c) {
    const w = Math.max(160, Math.min(600, Math.round(Number(c.canvas.width) || 240)));
    const h = Math.max(200, Math.min(760, Math.round(Number(c.canvas.height) || 430)));
    c.canvas.width = w;
    c.canvas.height = h;
    c.canvas.presets = {
      s: [Math.max(140, Math.round(w * 0.79)), Math.max(180, Math.round(h * 0.79))],
      m: [w, h],
      l: [Math.min(760, Math.round(w * 1.25)), Math.min(860, Math.round(h * 1.25))]
    };
  }

  function syncCanvasSize() {
    if (!state.current) return;
    const w = Math.max(160, Math.min(600, Math.round(Number(state.current.config.canvas.width) || 240)));
    const h = Math.max(200, Math.min(760, Math.round(Number(state.current.config.canvas.height) || 430)));
    canvas.width = w;
    canvas.height = h;
    offCanvas.width = w;
    offCanvas.height = h;
    overlaySvg.setAttribute("viewBox", `0 0 ${w} ${h}`);
    const stage = $("#canvasStage");
    const scale = Math.min(440 / w, 520 / h);
    stage.style.width = Math.round(w * scale) + "px";
    stage.style.height = Math.round(h * scale) + "px";
    stage.classList.toggle("can-pan", state.toolMode === "preview");
  }

  function renderValidationDock() {
    const rep = state.current?.validation;
    const btn = $("#btnValidation");
    const txt = $("#validationText");
    if (!rep || !btn) return;
    if (rep.valid) {
      txt.textContent = t("val.ok", { ready: rep.backboneReady, total: rep.backboneTotal });
      btn.className = "dock-status ok calm-ctl";
    } else {
      txt.textContent = t("val.err", { count: rep.errors?.length || 1, ready: rep.backboneReady, total: rep.backboneTotal });
      btn.className = "dock-status err calm-ctl";
    }
    $("#hitboxCount").textContent = String(state.current.config.hitboxes?.length || 0);
    $("#assetCount").textContent = String(state.current.assets?.length || 0);
  }

  function slotHasMedia(slot) {
    if (!slot || slot.enabled === false) return false;
    return !!(slot.fallbackImage || slot.loop?.src || slot.once?.src || (slot.variants && slot.variants.some(v => v.src)));
  }

  function renderNavigation() {
    if (!state.current) return;
    const statesMap = state.current.config.states || {};

    const bb = $("#backboneNav");
    bb.innerHTML = "";
    for (const key of BACKBONE_KEYS) {
      const ok = slotHasMedia(statesMap[key]);
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `nav-item select-sweep ${state.activeTab === "state:" + key ? "active" : ""}`;
      btn.innerHTML = `<span class="nav-label">${t("st." + key)}</span><span class="dot ${ok ? "dot-ok" : "dot-err"}"></span>`;
      btn.onclick = () => switchTab("state:" + key, btn);
      bb.appendChild(btn);
    }

    const opt = $("#optionalStatesNav");
    opt.innerHTML = "";
    const optKeys = new Set(["done", ...Object.keys(statesMap).filter(k => !BACKBONE_KEYS.includes(k))]);
    for (const key of optKeys) {
      const ok = slotHasMedia(statesMap[key]);
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = `nav-item select-sweep ${state.activeTab === "state:" + key ? "active" : ""}`;
      btn.innerHTML = `<span class="nav-label">${key === "done" ? t("st.done") : esc(key)}</span><span class="dot ${ok ? "dot-ok" : "dot-dim"}"></span>`;
      btn.onclick = () => switchTab("state:" + key, btn);
      opt.appendChild(btn);
    }

    document.querySelectorAll(".sidebar .nav-item[data-tab]").forEach(el => {
      el.classList.toggle("active", el.dataset.tab === state.activeTab);
    });
  }

  function switchTab(tab, sourceEl = null) {
    state.activeTab = tab;
    if (tab === "hitboxes") setToolMode("hitbox");
    else if (tab === "anchors") setToolMode("anchors");
    renderNavigation();
    if (sourceEl) fireSweep(sourceEl);
    selectPreviewForCurrentTab();
    renderInspector();
    renderOverlay();
  }

  function setToolMode(mode) {
    state.toolMode = mode;
    document.querySelectorAll("#toolModeGroup .seg").forEach(b => b.classList.toggle("active", b.dataset.mode === mode));
    overlaySvg.classList.toggle("interactive", mode !== "preview");
    renderOverlay();
  }

  // --- Media Loading & Chroma-Key ---
  function mediaURL(rel) {
    if (!state.current || !rel) return "";
    return `/studio/api/projects/${encodeURIComponent(state.current.id)}/files/${rel.split("/").map(encodeURIComponent).join("/")}`;
  }

  function substText(raw) {
    if (!raw || !state.current) return raw || "";
    const dn = state.current.config.meta?.defaultNames || {};
    const selfName = dn.self || state.current.config.meta?.name || "Iris";
    const userName = dn.user || "User";
    return String(raw).replace(/%Self%/gi, selfName).replace(/%User%/gi, userName);
  }

  function showSimBubble(speaker, text, tone = "normal") {
    const el = $("#simBubble");
    if (!el) return;
    if (state.bubbleTimer) { clearTimeout(state.bubbleTimer); state.bubbleTimer = null; }
    if (!text) { el.classList.add("hidden"); return; }
    el.dataset.tone = tone;
    el.innerHTML = `<div class="sim-bubble-head">${esc(speaker)}</div><div>${esc(substText(text))}</div>`;
    el.classList.remove("hidden");
    state.bubbleTimer = setTimeout(() => el.classList.add("hidden"), 5500);
  }

  function updateVideoHud() {
    const hud = $("#videoHud");
    const btn = $("#btnVideoPlayPause");
    const lbl = $("#videoTimeLabel");
    if (!hud || !btn || !lbl) return;
    if (state.previewKind !== "video" || !state.previewMediaPath) {
      hud.classList.add("hidden");
      return;
    }
    hud.classList.remove("hidden");
    btn.innerHTML = srcVideo.paused ? ICON_PLAY : ICON_PAUSE;
    const cur = srcVideo.currentTime || 0;
    const dur = Number.isFinite(srcVideo.duration) ? srcVideo.duration : 0;
    if (state.previewLoopEndMs > state.previewLoopStartMs) {
      lbl.textContent = `${cur.toFixed(2)}s [${(state.previewLoopStartMs / 1000).toFixed(2)}-${(state.previewLoopEndMs / 1000).toFixed(2)}s]`;
    } else {
      lbl.textContent = dur > 0 ? `${cur.toFixed(2)}s / ${dur.toFixed(2)}s` : `${cur.toFixed(2)}s`;
    }
  }

  function setPreviewMedia(rel, opts = {}) {
    const sil = $("#irisSilhouetteBg");
    state.previewOnce = !!opts.once;
    state.previewReturnTo = opts.returnTo || "";
    state.previewLoopStartMs = Number(opts.loopStartMs) || 0;
    state.previewLoopEndMs = Number(opts.loopEndMs) || 0;

    if (!rel) {
      state.previewMediaPath = "";
      state.previewKind = "";
      state.seqImages = [];
      srcVideo.pause();
      srcVideo.removeAttribute("src");
      sil.classList.remove("has-media");
      $("#canvasEmpty").classList.remove("hidden");
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      updateVideoHud();
      return;
    }
    const seqAsset = (state.current?.assets || []).find(a => a.kind === "sequence" && a.path === rel);
    const lower = rel.toLowerCase();
    const isVid = !seqAsset && (lower.endsWith(".mp4") || lower.endsWith(".webm") || lower.endsWith(".mov"));
    const sameMedia = state.previewMediaPath === rel && !opts.forceRestart;
    state.previewMediaPath = rel;
    sil.classList.add("has-media");
    $("#canvasEmpty").classList.add("hidden");
    const url = mediaURL(rel);

    if (seqAsset) {
      state.previewKind = "sequence";
      srcVideo.pause();
      state.seqSpeed = Math.max(0.25, Math.min(3.0, Number(opts.speed) || 1.0));
      state.seqStartedAt = performance.now();
      if (!sameMedia) {
        state.seqImages = (seqAsset.frames || []).map(fp => {
          const im = new Image();
          im.crossOrigin = "anonymous";
          im.src = mediaURL(fp);
          return im;
        });
      }
      updateVideoHud();
    } else if (isVid) {
      state.previewKind = "video";
      state.seqImages = [];
      srcVideo.loop = !state.previewOnce;
      srcVideo.playbackRate = Math.max(0.25, Math.min(3.0, Number(opts.speed) || 1.0));
      const seekAndPlay = () => {
        if (opts.startAtMs !== undefined) {
          srcVideo.currentTime = Math.max(0, Number(opts.startAtMs) / 1000);
        } else if (state.previewLoopStartMs > 0) {
          srcVideo.currentTime = state.previewLoopStartMs / 1000;
        }
        srcVideo.play().catch(() => {});
        updateVideoHud();
      };
      if (!sameMedia || srcVideo.src !== new URL(url, location.href).href) {
        srcVideo.src = url;
        srcVideo.onloadedmetadata = seekAndPlay;
      } else {
        seekAndPlay();
      }
    } else {
      state.previewKind = "image";
      state.seqImages = [];
      srcVideo.pause();
      srcImg.src = url;
      updateVideoHud();
    }
  }

  srcVideo.addEventListener("ended", () => {
    if (state.previewOnce && state.previewReturnTo) {
      const target = state.previewReturnTo;
      setPreviewMedia(target);
      document.querySelectorAll(".sim-btn[data-sim]").forEach(b => b.classList.toggle("active", b.dataset.sim === "idle"));
    }
  });

  function clipMetaForState(stKey) {
    const slot = state.current?.config?.states?.[stKey];
    if (!slot || slot.enabled === false) return { src: "" };
    if (stKey === "done" && slot.once?.src) {
      return { src: slot.once.src, once: true, speed: slot.once.speed || 1.0, returnTo: firstMediaOfState("idle") };
    }
    if (slot.loop?.src) {
      return { src: slot.loop.src, speed: slot.loop.speed || 1.0, loopStartMs: slot.loop.loopStartMs || 0, loopEndMs: slot.loop.loopEndMs || 0 };
    }
    if (slot.variants?.length && slot.variants[0].src) {
      return { src: slot.variants[0].src, speed: slot.variants[0].speed || 1.0 };
    }
    return { src: slot.fallbackImage || "" };
  }

  function firstMediaOfState(stKey) {
    return clipMetaForState(stKey).src || "";
  }

  function selectPreviewForCurrentTab() {
    if (!state.current) return;
    if (state.activeTab.startsWith("state:")) {
      const k = state.activeTab.slice(6);
      const m = clipMetaForState(k);
      if (m.src) return setPreviewMedia(m.src, m);
      return setPreviewMedia(firstMediaOfState("idle"), clipMetaForState("idle"));
    }
    if (state.activeTab === "behaviors") {
      const st = state.current.config.behaviors?.stroll;
      if (st?.walk?.src) {
        return setPreviewMedia(st.walk.src, { speed: st.walk.speed || 1.0, loopStartMs: st.walk.loopStartMs || 0, loopEndMs: st.walk.loopEndMs || 0 });
      }
    }
    if (state.activeTab === "anchors") {
      const pk = state.current.config.behaviors?.peek;
      const pkSrc = pk?.windowTop?.src || pk?.bottom?.src;
      if (pkSrc) return setPreviewMedia(pkSrc);
    }
    if (state.activeTab === "hitboxes") {
      const hb = state.current.config.hitboxes?.[state.selectedHitbox];
      if (hb?.clip?.src) return setPreviewMedia(hb.clip.src, { once: true, speed: hb.clip.speed || 1.0, returnTo: firstMediaOfState("idle") });
    }
    setPreviewMedia(firstMediaOfState("idle"), clipMetaForState("idle"));
  }

  function pickDialogueForState(stKey) {
    const dlg = state.current?.dialogues;
    if (!dlg) return null;
    const pool = stKey === "working" ? (dlg.workingThoughts || []) : (dlg.states?.[stKey] || []);
    if (!pool.length) return null;
    return pool[Math.floor(Math.random() * pool.length)];
  }

  function playHitboxTest(hb) {
    if (!hb) return;
    if (hb.clip?.src) {
      setPreviewMedia(hb.clip.src, { once: true, speed: hb.clip.speed || 1.0, returnTo: firstMediaOfState("idle"), forceRestart: true });
    }
    const lines = state.current?.dialogues?.touch?.[hb.id] || [];
    const entry = lines.length ? lines[Math.floor(Math.random() * lines.length)] : null;
    if (entry?.text) showSimBubble(hb.id, entry.text, "normal");
    else showSimBubble(hb.id, state.lang === "zh-CN" ? `触发热区：${hb.id}` : `Hitbox triggered: ${hb.id}`, "normal");
    if (entry?.audio) {
      audioEl.src = mediaURL(entry.audio);
      audioEl.play().catch(() => {});
    }
  }

  function smoothstep(e0, e1, x) {
    const t = Math.max(0, Math.min(1, (x - e0) / (e1 - e0)));
    return t * t * (3 - 2 * t);
  }

  function renderFrameLoop() {
    requestAnimationFrame(renderFrameLoop);
    if (!state.current || !state.previewMediaPath) return;

    if (state.previewKind === "video" && !state.previewOnce && state.previewLoopEndMs > state.previewLoopStartMs && !srcVideo.paused) {
      const curMs = srcVideo.currentTime * 1000;
      if (curMs >= state.previewLoopEndMs) {
        srcVideo.currentTime = state.previewLoopStartMs / 1000;
      }
    }
    if (state.previewKind === "video") updateVideoHud();

    const w = canvas.width;
    const h = canvas.height;
    const canvasTop = Math.round(h * 0.08);
    const canvasH = Math.max(1, h - canvasTop);

    const drawFramed = (media, srcW, srcH) => {
      offCtx.clearRect(0, 0, w, h);
      const c = state.current?.config?.canvas || {};
      const cScale = Math.max(0.35, Math.min(2.5, Number(c.contentScale) || 1.0));
      const cOffX = Math.max(-0.6, Math.min(0.6, Number(c.contentOffsetX) || 0.0));
      const cOffY = Math.max(-0.6, Math.min(0.6, Number(c.contentOffsetY) || 0.0));
      const srcAspect = srcW / Math.max(1, srcH);
      const dstAspect = w / Math.max(1, canvasH);
      const hasCustom = Math.abs(cScale - 1.0) > 0.002 || Math.abs(cOffX) > 0.001 || Math.abs(cOffY) > 0.001 || Math.abs(dstAspect - srcAspect) > 0.09;
      if (!hasCustom) {
        offCtx.drawImage(media, 0, canvasTop, w, canvasH);
        return;
      }
      let fitW = w, fitH = canvasH;
      if (Math.abs(dstAspect - srcAspect) > 0.09) {
        if (dstAspect > srcAspect) fitW = canvasH * srcAspect;
        else fitH = w / srcAspect;
      }
      const drawW = fitW * cScale;
      const drawH = fitH * cScale;
      const drawX = (w - drawW) * 0.5 + cOffX * w;
      const drawY = canvasTop + (canvasH - drawH) * 0.5 + cOffY * canvasH;
      offCtx.drawImage(media, drawX, drawY, drawW, drawH);
    };

    let ready = false;
    if (state.previewKind === "video" && srcVideo.readyState >= 2) {
      drawFramed(srcVideo, srcVideo.videoWidth || w, srcVideo.videoHeight || canvasH);
      ready = true;
    } else if (state.previewKind === "sequence" && state.seqImages.length > 0) {
      const elapsedSec = Math.max(0, (performance.now() - state.seqStartedAt) / 1000) * (state.seqSpeed || 1.0);
      const total = state.seqImages.length;
      const idx = state.previewOnce ? Math.min(total - 1, Math.floor(elapsedSec * 24)) : Math.floor(elapsedSec * 24) % total;
      const fr = state.seqImages[idx];
      if (fr && fr.complete && fr.naturalWidth > 0) {
        drawFramed(fr, fr.naturalWidth, fr.naturalHeight);
        ready = true;
      }
      if (state.previewOnce && elapsedSec * 24 >= total && state.previewReturnTo) {
        setPreviewMedia(state.previewReturnTo);
      }
    } else if (state.previewKind === "image" && srcImg.complete && srcImg.naturalWidth > 0) {
      drawFramed(srcImg, srcImg.naturalWidth, srcImg.naturalHeight);
      ready = true;
    }
    if (!ready) return;

    const keyEnabled = state.current.config.renderer.type === "chroma_video" && state.backdrop !== "raw";
    if (!keyEnabled) {
      ctx.clearRect(0, 0, w, h);
      ctx.drawImage(offCanvas, 0, 0);
      return;
    }

    const sim = Number(state.current.config.renderer.similarity) || 0.36;
    const sm = Number(state.current.config.renderer.smoothness) || 0.10;
    const sp = state.current.config.renderer.spillSuppress ?? 0.95;
    const d0 = Math.max(0.10, sim - sm);
    const d1 = Math.min(0.65, sim + sm);
    const keepBase = 1.0 - sp;

    const imgData = offCtx.getImageData(0, 0, w, h);
    const d = imgData.data;
    const inv255 = 1 / 255;

    for (let i = 0; i < d.length; i += 4) {
      if (d[i + 3] === 0) continue;
      let r = d[i] * inv255;
      let g = d[i + 1] * inv255;
      let b = d[i + 2] * inv255;
      const maxRB = r > b ? r : b;
      const gDom = g - maxRB;
      if (gDom <= -0.04) continue;

      const cb = -0.168736 * r - 0.331264 * g + 0.5 * b;
      const cr = 0.5 * r - 0.418688 * g - 0.081312 * b;
      const dcb = cb + 0.331264;
      const dcr = cr + 0.418688;
      const dist = Math.sqrt(dcb * dcb + dcr * dcr);

      if (dist >= d1) {
        if (g > maxRB) {
          const spill = g - maxRB;
          g = maxRB + spill * keepBase;
          r = Math.min(1, r + spill * 0.04);
          b = Math.min(1, b + spill * 0.06);
          d[i] = Math.round(r * 255);
          d[i + 1] = Math.round(g * 255);
          d[i + 2] = Math.round(b * 255);
        }
        continue;
      }

      const aDist = smoothstep(d0, d1, dist);
      const aDom = 1.0 - smoothstep(0.05, 0.24, gDom);
      let alpha = Math.max(aDist, aDom * 0.94);
      if (gDom > 0.10 && dist < 0.36) {
        alpha *= 1.0 - smoothstep(0.10, 0.22, gDom) * (1.0 - smoothstep(0.24, 0.36, dist));
      }
      if (alpha < 0.92) alpha = smoothstep(0.08, 0.92, alpha);
      if (alpha <= 0.01) {
        d[i + 3] = 0;
        continue;
      }
      const sr = Math.min(1, r / alpha);
      const sb = Math.min(1, b / alpha);
      const maxSRB = sr > sb ? sr : sb;
      let sg = Math.max(0, Math.min(1, (g - (1 - alpha)) / alpha));
      if (sg > maxSRB) sg = maxSRB;
      d[i] = Math.round(sr * 255);
      d[i + 1] = Math.round(sg * 255);
      d[i + 2] = Math.round(sb * 255);
      d[i + 3] = Math.round(alpha * 255);
    }
    ctx.putImageData(imgData, 0, 0);
  }

  // --- SVG Interactive Overlay (Figma-style crisp 1px guides + external badges) ---
  function renderOverlay() {
    overlaySvg.innerHTML = "";
    if (guideBadges) guideBadges.innerHTML = "";
    if (!state.current) return;
    const W = canvas.width;
    const H = canvas.height;
    const canvasTop = Math.round(H * 0.08);
    const canvasH = Math.max(1, H - canvasTop);

    const ns = "http://www.w3.org/2000/svg";
    const mk = (tag, attrs) => {
      const el = document.createElementNS(ns, tag);
      for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, String(v));
      return el;
    };

    if (state.toolMode === "hitbox") {
      const list = state.current.config.hitboxes || [];
      list.forEach((hb, idx) => {
        const sel = idx === state.selectedHitbox;
        if (hb.shape === "polygon" && hb.points && hb.points.length >= 3) {
          const ptsStr = hb.points.map(p => `${p[0] * W},${canvasTop + p[1] * canvasH}`).join(" ");
          const g = mk("g", { "data-hb": idx, style: "cursor:move" });
          g.appendChild(mk("polygon", {
            points: ptsStr,
            fill: sel ? "rgba(108,142,232,0.18)" : "rgba(108,142,232,0.08)",
            stroke: sel ? "#6c8ee8" : "#969aa6",
            "stroke-width": sel ? 1.4 : 1,
            "vector-effect": "non-scaling-stroke",
            "stroke-dasharray": sel ? "" : "4 3"
          }));
          const cx = hb.points.reduce((a, p) => a + p[0], 0) / hb.points.length * W;
          const cy = canvasTop + hb.points.reduce((a, p) => a + p[1], 0) / hb.points.length * canvasH;
          const lbl = mk("text", {
            x: cx, y: cy, fill: "#ffffff", "font-size": 10, "font-weight": 600, "text-anchor": "middle",
            style: "text-shadow:0 1px 3px rgba(0,0,0,0.92)"
          });
          lbl.textContent = hb.id || `poly_${idx + 1}`;
          g.appendChild(lbl);
          if (sel) {
            hb.points.forEach((p, pi) => {
              g.appendChild(mk("circle", {
                cx: p[0] * W, cy: canvasTop + p[1] * canvasH, r: 4,
                fill: "#ffffff", stroke: "#6c8ee8", "stroke-width": 1.3,
                "vector-effect": "non-scaling-stroke",
                "data-hb-pt": pi, style: "cursor:grab"
              }));
            });
          }
          overlaySvg.appendChild(g);
          return;
        }
        if (!hb.uv || hb.uv.length !== 4) return;
        const [u0, v0, u1, v1] = hb.uv;
        const x = u0 * W;
        const y = canvasTop + v0 * canvasH;
        const rw = Math.max(4, (u1 - u0) * W);
        const rh = Math.max(4, (v1 - v0) * canvasH);
        const g = mk("g", { "data-hb": idx, style: "cursor:move" });
        g.appendChild(mk("rect", {
          x, y, width: rw, height: rh, rx: 4,
          fill: sel ? "rgba(108,142,232,0.18)" : "rgba(108,142,232,0.08)",
          stroke: sel ? "#6c8ee8" : "#969aa6",
          "stroke-width": sel ? 1.4 : 1,
          "vector-effect": "non-scaling-stroke",
          "stroke-dasharray": sel ? "" : "4 3"
        }));
        const lbl = mk("text", {
          x: x + 5, y: y + 12, fill: "#ffffff", "font-size": 10, "font-weight": 600,
          style: "text-shadow:0 1px 3px rgba(0,0,0,0.92)"
        });
        lbl.textContent = hb.id || `zone_${idx + 1}`;
        g.appendChild(lbl);
        if (sel) {
          const hs = 6;
          const corners = [
            ["nw", x, y, "nwse-resize"],
            ["ne", x + rw, y, "nesw-resize"],
            ["sw", x, y + rh, "nesw-resize"],
            ["se", x + rw, y + rh, "nwse-resize"]
          ];
          for (const [dir, cx, cy, cur] of corners) {
            g.appendChild(mk("rect", {
              x: cx - hs / 2, y: cy - hs / 2, width: hs, height: hs, rx: 1.5,
              fill: "#ffffff", stroke: "#6c8ee8", "stroke-width": 1.2,
              "vector-effect": "non-scaling-stroke",
              "data-hb-handle": dir, style: `cursor:${cur}`
            }));
          }
        }
        overlaySvg.appendChild(g);
      });
    } else if (state.toolMode === "anchors") {
      const a = state.current.config.anchors;
      const drawHLine = (key, frac, color, label) => {
        const y = frac * H;
        const g = mk("g", { "data-anchor": key, style: "cursor:ns-resize" });
        // Transparent wide hit-area so 1px hairline is easy to grab
        g.appendChild(mk("line", {
          x1: -12, y1: y, x2: W, y2: y, stroke: "transparent",
          "stroke-width": 10, "vector-effect": "non-scaling-stroke"
        }));
        // Outer leader stem connecting external pill to card border
        g.appendChild(mk("line", {
          x1: -11, y1: y, x2: 0, y2: y, stroke: color,
          "stroke-width": 1, "vector-effect": "non-scaling-stroke", "stroke-opacity": 0.72
        }));
        // Inner Figma 1px hairline guide
        g.appendChild(mk("line", {
          x1: 0, y1: y, x2: W, y2: y, stroke: color,
          "stroke-width": 1, "vector-effect": "non-scaling-stroke",
          "stroke-dasharray": "4 3", "stroke-opacity": 0.9
        }));
        overlaySvg.appendChild(g);

        if (guideBadges) {
          const pill = document.createElement("div");
          pill.className = "guide-pill guide-pill-h";
          pill.dataset.anchor = key;
          pill.style.right = "calc(100% + 14px)";
          pill.style.top = (frac * 100).toFixed(3) + "%";
          pill.style.borderColor = color;
          pill.style.color = color;
          pill.innerHTML = `<span class="guide-pill-dot" style="background:${color}"></span><span>${label} ${frac.toFixed(3)}</span>`;
          guideBadges.appendChild(pill);
        }
      };
      const drawVLine = (key, frac, color, label) => {
        const x = (1 - frac) * W;
        const g = mk("g", { "data-anchor": key, style: "cursor:ew-resize" });
        g.appendChild(mk("line", {
          x1: x, y1: -12, x2: x, y2: H, stroke: "transparent",
          "stroke-width": 10, "vector-effect": "non-scaling-stroke"
        }));
        g.appendChild(mk("line", {
          x1: x, y1: -11, x2: x, y2: 0, stroke: color,
          "stroke-width": 1, "vector-effect": "non-scaling-stroke", "stroke-opacity": 0.72
        }));
        g.appendChild(mk("line", {
          x1: x, y1: 0, x2: x, y2: H, stroke: color,
          "stroke-width": 1, "vector-effect": "non-scaling-stroke",
          "stroke-dasharray": "4 3", "stroke-opacity": 0.9
        }));
        overlaySvg.appendChild(g);

        if (guideBadges) {
          const pill = document.createElement("div");
          pill.className = "guide-pill guide-pill-v";
          pill.dataset.anchor = key;
          pill.style.bottom = "calc(100% + 14px)";
          pill.style.left = ((1 - frac) * 100).toFixed(3) + "%";
          pill.style.borderColor = color;
          pill.style.color = color;
          pill.innerHTML = `<span class="guide-pill-dot" style="background:${color}"></span><span>${label} ${frac.toFixed(3)}</span>`;
          guideBadges.appendChild(pill);
        }
      };
      drawHLine("windowTopLedge", a.windowTopLedge, "#e06c75", "Ledge");
      drawHLine("windowTopHead", Math.max(0.05, a.windowTopLedge - a.windowTopHead), "#e0a44b", "Head");
      drawHLine("taskbarOffset", a.taskbarOffset, "#47b881", "Taskbar");
      drawVLine("sideInset", a.sideInset, "#6c8ee8", "Side");
    }
  }

  function svgPoint(ev) {
    const rect = overlaySvg.getBoundingClientRect();
    const x = ((ev.clientX - rect.left) / rect.width) * canvas.width;
    const y = ((ev.clientY - rect.top) / rect.height) * canvas.height;
    return { x: Math.max(0, Math.min(canvas.width, x)), y: Math.max(0, Math.min(canvas.height, y)) };
  }

  if (guideBadges) {
    guideBadges.addEventListener("pointerdown", (ev) => {
      if (!state.current || state.toolMode !== "anchors") return;
      const pill = ev.target.closest("[data-anchor]");
      if (!pill) return;
      ev.preventDefault();
      state.dragging = { kind: "anchor", key: pill.dataset.anchor };
    });
  }

  overlaySvg.addEventListener("pointerdown", (ev) => {
    if (!state.current || state.toolMode === "preview") return;
    overlaySvg.setPointerCapture(ev.pointerId);
    const pt = svgPoint(ev);
    const W = canvas.width, H = canvas.height;
    const canvasTop = Math.round(H * 0.08);
    const canvasH = Math.max(1, H - canvasTop);

    if (state.toolMode === "anchors") {
      const target = ev.target.closest("[data-anchor]");
      if (target) state.dragging = { kind: "anchor", key: target.dataset.anchor };
      return;
    }

    if (state.toolMode === "hitbox") {
      const ptEl = ev.target.closest("[data-hb-pt]");
      const hdl = ev.target.closest("[data-hb-handle]");
      const target = ev.target.closest("[data-hb]");
      if (ptEl && target) {
        const idx = Number(target.dataset.hb);
        state.selectedHitbox = idx;
        state.dragging = { kind: "move_hb_pt", idx, ptIdx: Number(ptEl.dataset.hbPt) };
        renderOverlay();
      } else if (hdl && target) {
        const idx = Number(target.dataset.hb);
        state.selectedHitbox = idx;
        state.dragging = { kind: "resize_hb", idx, dir: hdl.dataset.hbHandle, origUV: [...state.current.config.hitboxes[idx].uv] };
        renderOverlay();
      } else if (target) {
        const idx = Number(target.dataset.hb);
        state.selectedHitbox = idx;
        const hb = state.current.config.hitboxes[idx];
        if (hb.shape === "polygon" && hb.points) {
          state.dragging = { kind: "move_hb_poly", idx, startPt: pt, origPts: hb.points.map(p => [...p]) };
        } else {
          state.dragging = { kind: "move_hb", idx, startPt: pt, origUV: [...hb.uv] };
        }
        renderInspector();
        renderOverlay();
      } else {
        const u = Math.max(0, Math.min(1, pt.x / W));
        const v = Math.max(0, Math.min(1, (pt.y - canvasTop) / canvasH));
        const id = `zone_${(state.current.config.hitboxes.length || 0) + 1}`;
        state.current.config.hitboxes.push({ id, shape: "rect", uv: [u, v, Math.min(1, u + 0.02), Math.min(1, v + 0.02)] });
        const idx = state.current.config.hitboxes.length - 1;
        state.selectedHitbox = idx;
        state.dragging = { kind: "draw_hb", idx, u0: u, v0: v };
        renderValidationDock();
        renderInspector();
        renderOverlay();
      }
    }
  });

  window.addEventListener("pointermove", (ev) => {
    if (!state.dragging || !state.current) return;
    const pt = svgPoint(ev);
    const W = canvas.width, H = canvas.height;
    const canvasTop = Math.round(H * 0.08);
    const canvasH = Math.max(1, H - canvasTop);

    if (state.dragging.kind === "anchor") {
      const a = state.current.config.anchors;
      const k = state.dragging.key;
      if (k === "windowTopLedge") a.windowTopLedge = round3(Math.max(0.12, Math.min(0.85, pt.y / H)));
      else if (k === "windowTopHead") a.windowTopHead = round3(Math.max(0.08, Math.min(0.70, a.windowTopLedge - pt.y / H)));
      else if (k === "taskbarOffset") a.taskbarOffset = round3(Math.max(0.40, Math.min(1.0, pt.y / H)));
      else if (k === "sideInset") a.sideInset = round3(Math.max(0.005, Math.min(0.35, 1.0 - pt.x / W)));
      renderOverlay();
      if (state.activeTab === "anchors") renderInspector();
      return;
    }

    if (state.dragging.kind === "draw_hb") {
      const u1 = Math.max(0, Math.min(1, pt.x / W));
      const v1 = Math.max(0, Math.min(1, (pt.y - canvasTop) / canvasH));
      const hb = state.current.config.hitboxes[state.dragging.idx];
      hb.uv = [
        round3(Math.min(state.dragging.u0, u1)),
        round3(Math.min(state.dragging.v0, v1)),
        round3(Math.max(state.dragging.u0, u1)),
        round3(Math.max(state.dragging.v0, v1))
      ];
      renderOverlay();
      return;
    }

    if (state.dragging.kind === "move_hb_pt") {
      const u = round3(Math.max(0, Math.min(1, pt.x / W)));
      const v = round3(Math.max(0, Math.min(1, (pt.y - canvasTop) / canvasH)));
      const hb = state.current.config.hitboxes[state.dragging.idx];
      if (hb?.points?.[state.dragging.ptIdx]) {
        hb.points[state.dragging.ptIdx] = [u, v];
      }
      renderOverlay();
      return;
    }

    if (state.dragging.kind === "move_hb_poly") {
      const du = (pt.x - state.dragging.startPt.x) / W;
      const dv = (pt.y - state.dragging.startPt.y) / canvasH;
      const hb = state.current.config.hitboxes[state.dragging.idx];
      hb.points = state.dragging.origPts.map(([u, v]) => [
        round3(Math.max(0, Math.min(1, u + du))),
        round3(Math.max(0, Math.min(1, v + dv)))
      ]);
      renderOverlay();
      return;
    }

    if (state.dragging.kind === "resize_hb") {
      const u = Math.max(0, Math.min(1, pt.x / W));
      const v = Math.max(0, Math.min(1, (pt.y - canvasTop) / canvasH));
      let [u0, v0, u1, v1] = state.dragging.origUV;
      const d = state.dragging.dir;
      if (d.includes("w")) u0 = Math.min(u1 - 0.04, u);
      if (d.includes("e")) u1 = Math.max(u0 + 0.04, u);
      if (d.includes("n")) v0 = Math.min(v1 - 0.04, v);
      if (d.includes("s")) v1 = Math.max(v0 + 0.04, v);
      state.current.config.hitboxes[state.dragging.idx].uv = [round3(u0), round3(v0), round3(u1), round3(v1)];
      renderOverlay();
      return;
    }

    if (state.dragging.kind === "resize_canvas") {
      const d = state.dragging;
      const dx = (ev.clientX - d.startClientX) / Math.max(0.2, d.dispScale);
      const dy = (ev.clientY - d.startClientY) / Math.max(0.2, d.dispScale);
      let nw = d.origW, nh = d.origH;
      if (d.dir === "e" || d.dir === "se") nw = Math.round(Math.max(160, Math.min(600, d.origW + dx)));
      if (d.dir === "s" || d.dir === "se") nh = Math.round(Math.max(200, Math.min(760, d.origH + dy)));
      if (d.dir === "se" && ev.shiftKey) {
        const ratio = d.origW / Math.max(1, d.origH);
        nh = Math.round(Math.max(200, Math.min(760, nw / ratio)));
      }
      state.current.config.canvas.width = nw;
      state.current.config.canvas.height = nh;
      syncPresetsFromCanvas(state.current.config);
      syncCanvasSize();
      renderOverlay();
      const badge = $("#canvasSizeBadge");
      if (badge) {
        badge.textContent = `${nw} × ${nh} · ${(nw / nh).toFixed(2)}`;
        badge.classList.remove("hidden");
      }
      if ($("#fCanW")) $("#fCanW").value = String(nw);
      if ($("#fCanH")) $("#fCanH").value = String(nh);
      return;
    }

    if (state.dragging.kind === "pan_content") {
      const d = state.dragging;
      const rect = $("#canvasFrame").getBoundingClientRect();
      const ox = round3(Math.max(-0.6, Math.min(0.6, d.origX + (ev.clientX - d.startClientX) / Math.max(1, rect.width))));
      const oy = round3(Math.max(-0.6, Math.min(0.6, d.origY + (ev.clientY - d.startClientY) / Math.max(1, rect.height * 0.92))));
      state.current.config.canvas.contentOffsetX = ox;
      state.current.config.canvas.contentOffsetY = oy;
      if ($("#fOffX")) $("#fOffX").value = String(ox);
      if ($("#fOffY")) $("#fOffY").value = String(oy);
      return;
    }

    if (state.dragging.kind === "move_hb") {
      const du = (pt.x - state.dragging.startPt.x) / W;
      const dv = (pt.y - state.dragging.startPt.y) / canvasH;
      const [u0, v0, u1, v1] = state.dragging.origUV;
      const uw = u1 - u0, vh = v1 - v0;
      const nu0 = Math.max(0, Math.min(1 - uw, u0 + du));
      const nv0 = Math.max(0, Math.min(1 - vh, v0 + dv));
      state.current.config.hitboxes[state.dragging.idx].uv = [round3(nu0), round3(nv0), round3(nu0 + uw), round3(nv0 + vh)];
      renderOverlay();
    }
  });

  window.addEventListener("pointerup", () => {
    if (!state.dragging) return;
    const wasCanvas = state.dragging.kind === "resize_canvas";
    const wasPan = state.dragging.kind === "pan_content";
    state.dragging = null;
    if (wasCanvas) {
      $("#canvasStage")?.classList.remove("resizing-canvas");
      $("#canvasSizeBadge")?.classList.add("hidden");
    }
    if (wasPan) {
      $("#canvasStage")?.classList.remove("panning");
    }
    scheduleSave();
    renderInspector();
  });

  // Free-ratio canvas edge/corner resize handles & preview-mode character pan/zoom
  document.querySelectorAll("[data-resize-canvas]").forEach(el => {
    el.addEventListener("pointerdown", (ev) => {
      if (!state.current) return;
      ev.preventDefault();
      ev.stopPropagation();
      const origW = Number(state.current.config.canvas.width) || 240;
      const origH = Number(state.current.config.canvas.height) || 430;
      const rect = $("#canvasFrame").getBoundingClientRect();
      state.dragging = {
        kind: "resize_canvas",
        dir: el.dataset.resizeCanvas,
        origW, origH,
        startClientX: ev.clientX,
        startClientY: ev.clientY,
        dispScale: rect.width / Math.max(1, origW)
      };
      $("#canvasStage")?.classList.add("resizing-canvas");
      const badge = $("#canvasSizeBadge");
      if (badge) {
        badge.textContent = `${origW} × ${origH} · ${(origW / origH).toFixed(2)}`;
        badge.classList.remove("hidden");
      }
    });
  });

  $("#canvasFrame").addEventListener("pointerdown", (ev) => {
    if (!state.current || state.toolMode !== "preview") return;
    if (ev.button !== 0) return;
    ev.preventDefault();
    const c = state.current.config.canvas;
    state.dragging = {
      kind: "pan_content",
      origX: Number(c.contentOffsetX) || 0,
      origY: Number(c.contentOffsetY) || 0,
      startClientX: ev.clientX,
      startClientY: ev.clientY
    };
    $("#canvasStage")?.classList.add("panning");
  });

  $("#canvasStage").addEventListener("wheel", (ev) => {
    if (!state.current || state.toolMode !== "preview") return;
    ev.preventDefault();
    const c = state.current.config.canvas;
    const cur = Number(c.contentScale) || 1.0;
    const step = ev.deltaY < 0 ? 0.04 : -0.04;
    const next = round3(Math.max(0.35, Math.min(2.5, cur + step)));
    c.contentScale = next;
    if ($("#fContentScale")) $("#fContentScale").value = String(next);
    scheduleSave();
  }, { passive: false });

  function round3(n) { return Math.round(n * 1000) / 1000; }

  async function uploadAssetFile(file) {
    const fd = new FormData();
    fd.append("file", file);
    const item = await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/assets`, {
      method: "POST", body: fd
    });
    if (!state.current.assets.some(a => a.path === item.path)) state.current.assets.push(item);
    toast(item.name);
    return item;
  }

  function makeAssetPicker(label, kinds, currentVal, onChange, allowSpeed = false, currentSpeed = 1.0, onSpeedChange = null) {
    const wrap = document.createElement("div");
    wrap.className = "slot-drop";

    const head = document.createElement("div");
    head.className = "slot-meta";
    head.innerHTML = `<span>${label}</span><span class="slot-meta-hint">${t("common.dropHint")}</span>`;
    wrap.appendChild(head);

    const row = document.createElement("div");
    row.className = "slot-row";

    const matching = (state.current.assets || []).filter(a => kinds.includes(a.kind));
    const opts = [{ value: "", label: t("common.unset") }];
    for (const a of matching) opts.push({ value: a.path, label: a.name, sub: a.kind });
    if (currentVal && !matching.some(a => a.path === currentVal)) {
      opts.push({ value: currentVal, label: currentVal, sub: "!" });
    }

    const dd = createDropdown(opts, currentVal || "", (val) => {
      onChange(val);
      if (val && !kinds.includes("audio")) setPreviewMedia(val);
      scheduleSave();
      renderInspector();
    }, true);
    row.appendChild(dd);

    if (allowSpeed && onSpeedChange) {
      const sp = document.createElement("input");
      sp.type = "number";
      sp.className = "slot-speed";
      sp.step = "0.05"; sp.min = "0.25"; sp.max = "3.0";
      sp.value = String(currentSpeed || 1.0);
      sp.title = "Speed";
      sp.onchange = () => { onSpeedChange(Number(sp.value) || 1.0); scheduleSave(); };
      row.appendChild(sp);
    }

    const applyUploaded = async (file) => {
      if (!file) return;
      try {
        const item = await uploadAssetFile(file);
        onChange(item.path);
        if (item.kind !== "audio") setPreviewMedia(item.path);
        scheduleSave(true);
        renderInspector();
      } catch (err) {
        toast(err.message, "err");
      }
    };

    const upInput = document.createElement("input");
    upInput.type = "file";
    upInput.style.display = "none";
    if (kinds.includes("video") && !kinds.includes("image")) upInput.accept = ".mp4,.webm,.mov";
    else if (kinds.includes("image") && !kinds.includes("video")) upInput.accept = ".png,.jpg,.jpeg,.webp";
    else if (kinds.includes("audio")) upInput.accept = ".wav,.mp3,.ogg";
    upInput.onchange = () => { if (upInput.files?.[0]) applyUploaded(upInput.files[0]); upInput.value = ""; };
    wrap.appendChild(upInput);

    const upBtn = document.createElement("button");
    upBtn.type = "button";
    upBtn.className = "icon-btn calm-ctl";
    upBtn.title = state.lang === "zh-CN" ? "上传本地文件" : "Upload file";
    upBtn.innerHTML = ICON_UPLOAD;
    upBtn.onclick = () => upInput.click();
    row.appendChild(upBtn);

    if (kinds.includes("audio")) {
      const play = document.createElement("button");
      play.type = "button";
      play.className = "icon-btn calm-ctl";
      play.innerHTML = ICON_PLAY;
      play.onclick = () => {
        if (!currentVal) return;
        audioEl.src = mediaURL(currentVal);
        audioEl.play().catch(err => toast(err.message, "err"));
      };
      row.appendChild(play);
    } else if (currentVal) {
      const pv = document.createElement("button");
      pv.type = "button";
      pv.className = "icon-btn calm-ctl";
      pv.innerHTML = ICON_EYE;
      pv.onclick = () => setPreviewMedia(currentVal, { forceRestart: true });
      row.appendChild(pv);
    }

    if (currentVal) {
      const clr = document.createElement("button");
      clr.type = "button";
      clr.className = "icon-btn calm-ctl";
      clr.title = state.lang === "zh-CN" ? "清除" : "Clear";
      clr.innerHTML = ICON_CLEAR;
      clr.onclick = () => {
        onChange("");
        scheduleSave();
        renderInspector();
      };
      row.appendChild(clr);
    }

    wrap.appendChild(row);
    wrap.addEventListener("dragover", (e) => { e.preventDefault(); wrap.classList.add("dragover"); });
    wrap.addEventListener("dragleave", () => wrap.classList.remove("dragover"));
    wrap.addEventListener("drop", async (e) => {
      e.preventDefault();
      wrap.classList.remove("dragover");
      await applyUploaded(e.dataTransfer?.files?.[0]);
    });
    return wrap;
  }

  function usedAssetPaths() {
    const used = new Set();
    const cfg = state.current?.config;
    const dlg = state.current?.dialogues;
    const add = (p) => { if (p) used.add(p); };
    if (cfg) {
      for (const s of Object.values(cfg.states || {})) {
        add(s.fallbackImage); add(s.loop?.src); add(s.once?.src); add(s.enterFromIdle?.src); add(s.exitToIdle?.src);
        for (const v of (s.variants || [])) add(v.src);
      }
      if (cfg.behaviors?.stroll) { add(cfg.behaviors.stroll.walk?.src); add(cfg.behaviors.stroll.stop?.src); }
      if (cfg.behaviors?.peek) {
        add(cfg.behaviors.peek.windowTop?.src); add(cfg.behaviors.peek.bottom?.src);
        for (const m of (cfg.behaviors.peek.sideMoods || [])) add(m.src);
      }
      for (const hb of (cfg.hitboxes || [])) add(hb.clip?.src);
    }
    if (dlg) {
      for (const arr of Object.values(dlg.states || {})) for (const e of arr) add(e.audio);
      for (const e of (dlg.workingThoughts || [])) add(e.audio);
      for (const arr of Object.values(dlg.touch || {})) for (const e of arr) add(e.audio);
    }
    return used;
  }

  function formatBytes(n) {
    if (!n || n < 1024) return `${n || 0} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(0)} KB`;
    return `${(n / (1024 * 1024)).toFixed(1)} MB`;
  }

  function maybeAppendChromaBanner(root) {
    const cfg = state.current?.config;
    if (!cfg || cfg.renderer?.type !== "static_image") return;
    const hasVideo = (state.current.assets || []).some(a => a.kind === "video");
    if (!hasVideo) return;
    const isZh = state.lang === "zh-CN";
    const ban = document.createElement("div");
    ban.className = "chroma-banner";
    ban.innerHTML = `<span>${isZh ? "检测到视频素材，是否切换为绿幕抠像？" : "Video uploaded; switch renderer to chroma_video?"}</span>
      <button type="button" class="btn btn-ghost calm-ctl" style="height:24px;padding:0 8px;font-size:11px">${isZh ? "切换" : "Switch"}</button>`;
    ban.querySelector("button").onclick = () => {
      cfg.renderer.type = "chroma_video";
      scheduleSave(true);
      renderInspector();
    };
    root.appendChild(ban);
  }

  function makeAdvancedAccordion(key, buildFn) {
    const det = document.createElement("details");
    det.className = "adv-details";
    det.open = !!state.advOpen[key];
    det.ontoggle = () => { state.advOpen[key] = det.open; };

    const sum = document.createElement("summary");
    sum.className = "adv-summary";
    sum.innerHTML = `<span>${t("adv.title")}</span><span class="dd-chev">${det.open ? "▾" : "▸"}</span>`;
    det.ontoggle = () => {
      state.advOpen[key] = det.open;
      sum.querySelector(".dd-chev").textContent = det.open ? "▾" : "▸";
    };

    const body = document.createElement("div");
    body.className = "adv-body";
    buildFn(body);

    det.appendChild(sum);
    det.appendChild(body);
    return det;
  }

  // --- Right Inspector ---
  function renderInspector() {
    const root = $("#inspector");
    root.innerHTML = "";
    if (!state.current) return;

    if (state.activeTab === "config") return renderConfigInspector(root);
    if (state.activeTab.startsWith("state:")) return renderStateInspector(root, state.activeTab.slice(6));
    if (state.activeTab === "behaviors") return renderBehaviorsInspector(root);
    if (state.activeTab === "hitboxes") return renderHitboxesInspector(root);
    if (state.activeTab === "anchors") return renderAnchorsInspector(root);
    if (state.activeTab === "dialogues") return renderDialoguesInspector(root);
    if (state.activeTab === "assets") return renderAssetsInspector(root);
  }

  function renderConfigInspector(root) {
    const c = state.current.config;
    const isZh = state.lang === "zh-CN";
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("cfg.title")}</h2>
      <p class="insp-desc">${t("cfg.desc")}</p></div>`;

    const card1 = document.createElement("div");
    card1.className = "card";
    card1.innerHTML = `<div class="card-head">${t("cfg.identity")}</div>
      <div class="row-2">
        <label class="field"><span>Pack ID</span><input type="text" class="font-code" id="fMetaId" value="${esc(c.meta.id)}"/></label>
        <label class="field"><span>Version</span><input type="text" class="font-code" id="fMetaVer" value="${esc(c.meta.version)}"/></label>
      </div>
      <div class="row-2">
        <label class="field"><span>${isZh ? "角色名称" : "Display Name"}</span><input type="text" id="fMetaName" value="${esc(c.meta.name)}"/></label>
        <label class="field"><span>${isZh ? "作者" : "Author"}</span><input type="text" id="fMetaAuthor" value="${esc(c.meta.author || "")}"/></label>
      </div>
      <div class="row-2">
        <label class="field"><span>${isZh ? "画布宽度 (px)" : "Canvas Width"}</span><input type="number" class="font-code" id="fCanW" min="160" max="600" value="${c.canvas.width || 240}"/></label>
        <label class="field"><span>${isZh ? "画布高度 (px)" : "Canvas Height"}</span><input type="number" class="font-code" id="fCanH" min="200" max="760" value="${c.canvas.height || 430}"/></label>
      </div>
      <div class="preset-pills" id="canvasPresetPills">
        <button type="button" class="preset-pill" data-pw="190" data-ph="340">S · 190×340</button>
        <button type="button" class="preset-pill" data-pw="240" data-ph="430">M · 240×430</button>
        <button type="button" class="preset-pill" data-pw="300" data-ph="535">L · 300×535</button>
        <button type="button" class="preset-pill" data-pw="300" data-ph="430">${isZh ? "宽幅" : "Wide"} · 300×430</button>
      </div>
      <div class="framing-row">
        <label class="field"><span>${isZh ? "角色缩放" : "Scale"}</span><input type="number" class="font-code" id="fContentScale" step="0.02" min="0.35" max="2.5" value="${(Number(c.canvas.contentScale) || 1.0).toFixed(2)}"/></label>
        <label class="field"><span>${isZh ? "中心 X" : "Offset X"}</span><input type="number" class="font-code" id="fOffX" step="0.01" min="-0.6" max="0.6" value="${(Number(c.canvas.contentOffsetX) || 0).toFixed(2)}"/></label>
        <label class="field"><span>${isZh ? "中心 Y" : "Offset Y"}</span><input type="number" class="font-code" id="fOffY" step="0.01" min="-0.6" max="0.6" value="${(Number(c.canvas.contentOffsetY) || 0).toFixed(2)}"/></label>
        <button type="button" class="btn btn-ghost calm-ctl" id="btnResetFraming" title="${isZh ? "重置中心与缩放" : "Reset Center & Scale"}">${isZh ? "归中" : "Reset"}</button>
      </div>`;
    root.appendChild(card1);
    const syncPresetPills = () => {
      const cw = Number(c.canvas.width) || 240, ch = Number(c.canvas.height) || 430;
      card1.querySelectorAll(".preset-pill").forEach(b => {
        b.classList.toggle("active", Number(b.dataset.pw) === cw && Number(b.dataset.ph) === ch);
      });
    };
    syncPresetPills();
    card1.querySelectorAll(".preset-pill").forEach(b => {
      b.onclick = () => {
        c.canvas.width = Number(b.dataset.pw);
        c.canvas.height = Number(b.dataset.ph);
        syncPresetsFromCanvas(c);
        $("#fCanW").value = String(c.canvas.width);
        $("#fCanH").value = String(c.canvas.height);
        syncPresetPills();
        syncCanvasSize();
        renderOverlay();
        scheduleSave();
      };
    });
    $("#btnResetFraming").onclick = () => {
      c.canvas.contentScale = 1.0;
      c.canvas.contentOffsetX = 0;
      c.canvas.contentOffsetY = 0;
      $("#fContentScale").value = "1.00";
      $("#fOffX").value = "0.00";
      $("#fOffY").value = "0.00";
      scheduleSave();
    };
    maybeAppendChromaBanner(root);

    const card2 = document.createElement("div");
    card2.className = "card";
    card2.innerHTML = `<div class="card-head">${t("cfg.renderer")}</div>
      <div class="field"><span>${isZh ? "渲染模式" : "Renderer Type"}</span><div id="ddRendererSlot"></div></div>
      <div class="row-2">
        <label class="field"><span>%Self%</span><input type="text" id="fNameSelf" value="${esc(c.meta.defaultNames?.self || "")}"/></label>
        <label class="field"><span>%User%</span><input type="text" id="fNameUser" value="${esc(c.meta.defaultNames?.user || "")}"/></label>
      </div>`;
    root.appendChild(card2);

    $("#ddRendererSlot").appendChild(createDropdown([
      { value: "chroma_video", label: isZh ? "chroma_video (绿幕抠像)" : "chroma_video (Chroma Key)" },
      { value: "static_image", label: isZh ? "static_image (透明 PNG)" : "static_image (Alpha PNG)" },
      { value: "alpha_sequence", label: isZh ? "alpha_sequence (PNG 序列帧)" : "alpha_sequence (PNG Sequence)" }
    ], ["static_image", "alpha_sequence"].includes(c.renderer.type) ? c.renderer.type : "chroma_video", (v) => {
      c.renderer.type = v;
      scheduleSave();
    }));

    // Collapsible Advanced Panel (#3: All heavy parameters neatly tucked in Advanced)
    const ma = c.multiagent;
    const r = c.renderer;
    root.appendChild(makeAdvancedAccordion("config", (adv) => {
      adv.innerHTML = `
        <div class="field">
          <span>${isZh ? "绿幕容差 (Similarity)" : "Chroma Similarity"}</span>
          <div class="range-row"><input type="range" id="rngSim" min="0.15" max="0.60" step="0.01" value="${r.similarity || 0.36}"/><span class="range-val font-code" id="valSim">${(r.similarity || 0.36).toFixed(2)}</span></div>
        </div>
        <div class="field">
          <span>${isZh ? "边缘羽化 (Smoothness)" : "Chroma Smoothness"}</span>
          <div class="range-row"><input type="range" id="rngSmooth" min="0.02" max="0.30" step="0.01" value="${r.smoothness || 0.10}"/><span class="range-val font-code" id="valSmooth">${(r.smoothness || 0.10).toFixed(2)}</span></div>
        </div>
        <div class="field">
          <span>${isZh ? "溢色抑制 (Spill Suppress)" : "Spill Suppress"}</span>
          <div class="range-row"><input type="range" id="rngSpill" min="0.00" max="1.00" step="0.05" value="${r.spillSuppress ?? 0.95}"/><span class="range-val font-code" id="valSpill">${(r.spillSuppress ?? 0.95).toFixed(2)}</span></div>
        </div>
        <div class="row-3">
          <label class="field"><span>${isZh ? "星火风格" : "MultiAgent"}</span><input type="text" class="font-code" id="fMaStyle" value="${esc(ma.style || "fairy_glow")}"/></label>
          <label class="field"><span>${isZh ? "上限数" : "Max Wisps"}</span><input type="number" class="font-code" id="fMaMax" min="0" max="16" value="${ma.maxWisps ?? 8}"/></label>
          <label class="field"><span>${isZh ? "轮廓光" : "Rim Light"}</span><input type="number" class="font-code" id="fMaRim" step="0.02" min="0" max="0.4" value="${ma.rimLightStrength ?? 0.14}"/></label>
        </div>
        <div class="field">
          <span>${isZh ? "草稿路径" : "Draft Directory"}</span>
          <pre class="toml-pre">${esc(state.current.dir)}</pre>
        </div>`;

      adv.querySelector("#rngSim").oninput = (e) => { r.similarity = Number(e.target.value); adv.querySelector("#valSim").textContent = r.similarity.toFixed(2); scheduleSave(); };
      adv.querySelector("#rngSmooth").oninput = (e) => { r.smoothness = Number(e.target.value); adv.querySelector("#valSmooth").textContent = r.smoothness.toFixed(2); scheduleSave(); };
      adv.querySelector("#rngSpill").oninput = (e) => { r.spillSuppress = Number(e.target.value); adv.querySelector("#valSpill").textContent = r.spillSuppress.toFixed(2); scheduleSave(); };
      adv.querySelector("#fMaStyle").oninput = (e) => { ma.style = e.target.value.trim(); scheduleSave(); };
      adv.querySelector("#fMaMax").oninput = (e) => { ma.maxWisps = Number(e.target.value) || 0; scheduleSave(); };
      adv.querySelector("#fMaRim").oninput = (e) => { ma.rimLightStrength = Number(e.target.value) || 0; scheduleSave(); };
    }));

    const bind = (id, fn) => $(id).addEventListener("input", (e) => { fn(e.target.value); scheduleSave(); });
    bind("#fMetaId", v => c.meta.id = v.trim());
    bind("#fMetaVer", v => c.meta.version = v.trim());
    bind("#fMetaName", v => c.meta.name = v);
    bind("#fMetaAuthor", v => c.meta.author = v);
    bind("#fNameSelf", v => c.meta.defaultNames.self = v);
    bind("#fNameUser", v => c.meta.defaultNames.user = v);
    bind("#fCanW", v => { c.canvas.width = Number(v) || 240; syncPresetsFromCanvas(c); syncPresetPills(); syncCanvasSize(); renderOverlay(); });
    bind("#fCanH", v => { c.canvas.height = Number(v) || 430; syncPresetsFromCanvas(c); syncPresetPills(); syncCanvasSize(); renderOverlay(); });
    bind("#fContentScale", v => { c.canvas.contentScale = Math.max(0.35, Math.min(2.5, Number(v) || 1.0)); });
    bind("#fOffX", v => { c.canvas.contentOffsetX = Math.max(-0.6, Math.min(0.6, Number(v) || 0)); });
    bind("#fOffY", v => { c.canvas.contentOffsetY = Math.max(-0.6, Math.min(0.6, Number(v) || 0)); });
  }

  function renderStateInspector(root, stKey) {
    const isReq = BACKBONE_KEYS.includes(stKey);
    const statesMap = state.current.config.states;
    if (!statesMap[stKey]) statesMap[stKey] = {};
    const slot = statesMap[stKey];
    const isZh = state.lang === "zh-CN";

    const hdr = document.createElement("div");
    hdr.className = "insp-header";
    hdr.innerHTML = `<h2 class="insp-title">${esc(BACKBONE_KEYS.includes(stKey) || stKey === "done" ? t("st." + stKey) : stKey)}
      <span class="badge-pill ${isReq ? "badge-req" : "badge-opt"}">${isReq ? t("nav.req") : t("nav.optional")}</span></h2>
      <p class="insp-desc">${isReq ? t("st.reqDesc") : t("st.optDesc")}</p>`;
    root.appendChild(hdr);

    if (!isReq) {
      const toggleCard = document.createElement("div");
      toggleCard.className = "card";
      toggleCard.innerHTML = `<div class="card-head">
        <label class="inline-check"><input type="checkbox" id="chkStEnabled" ${slot.enabled !== false ? "checked" : ""}/> ${isZh ? "启用此状态" : "Enable State"}</label>
        ${stKey !== "done" ? `<button type="button" class="btn btn-danger" id="btnDelState">${isZh ? "删除" : "Delete"}</button>` : ""}
      </div>`;
      root.appendChild(toggleCard);
      $("#chkStEnabled").onchange = (e) => { slot.enabled = e.target.checked; scheduleSave(); renderNavigation(); };
      const del = $("#btnDelState");
      if (del) del.onclick = () => { delete statesMap[stKey]; state.activeTab = "config"; scheduleSave(true); renderNavigation(); renderInspector(); };
    }

    const setClip = (field, src, speed) => {
      if (!src) { slot[field] = null; return; }
      slot[field] = { ...(slot[field] || {}), src, speed: speed || (slot[field]?.speed || 1.0) };
    };

    const primaryCard = document.createElement("div");
    primaryCard.className = "card";
    primaryCard.innerHTML = `<div class="card-head">${isZh ? "基础媒体配置" : "Primary Media"}</div>`;
    if (stKey === "done") {
      primaryCard.appendChild(makeAssetPicker(isZh ? "完工动画 (once)" : "One-shot Clip (once)", ["video", "sequence"], slot.once?.src || "",
        (v) => setClip("once", v)));
    }
    primaryCard.appendChild(makeAssetPicker(isZh ? "主循环视频 / 序列帧 (loop)" : "Loop Video / Sequence", ["video", "sequence"], slot.loop?.src || "",
      (v) => setClip("loop", v)));
    primaryCard.appendChild(makeAssetPicker(isZh ? "兜底静图 / 透明 PNG" : "Fallback Image (PNG/JPG)", ["image"], slot.fallbackImage || "",
      (v) => { slot.fallbackImage = v; }));
    root.appendChild(primaryCard);
    maybeAppendChromaBanner(root);

    root.appendChild(makeAdvancedAccordion("state:" + stKey, (adv) => {
      const mainRef = stKey === "done" && slot.once?.src ? slot.once : slot.loop;
      const refName = stKey === "done" && slot.once?.src ? "once" : "loop";
      const spRow = document.createElement("div");
      spRow.className = "row-3";
      spRow.innerHTML = `
        <label class="field"><span>${isZh ? "倍速" : "Speed"}</span><input type="number" class="font-code" id="stSpd" step="0.05" min="0.25" max="3.0" value="${mainRef?.speed || 1.0}"/></label>
        <label class="field"><span>${isZh ? "循环起点 ms" : "Loop Start"}</span><input type="number" class="font-code" id="stLoopS" step="10" min="0" value="${mainRef?.loopStartMs || 0}"/></label>
        <label class="field"><span>${isZh ? "循环终点 ms" : "Loop End"}</span><input type="number" class="font-code" id="stLoopE" step="10" min="0" value="${mainRef?.loopEndMs || 0}"/></label>`;
      adv.appendChild(spRow);
      spRow.querySelector("#stSpd").oninput = (e) => { if (slot[refName]) { slot[refName].speed = Number(e.target.value) || 1.0; scheduleSave(); } };
      spRow.querySelector("#stLoopS").oninput = (e) => { if (slot[refName]) { slot[refName].loopStartMs = Number(e.target.value) || 0; scheduleSave(); } };
      spRow.querySelector("#stLoopE").oninput = (e) => { if (slot[refName]) { slot[refName].loopEndMs = Number(e.target.value) || 0; scheduleSave(); } };

      if (stKey !== "idle") {
        adv.appendChild(makeAssetPicker("enter_from_idle", ["video", "sequence"], slot.enterFromIdle?.src || "",
          (v) => setClip("enterFromIdle", v), true, slot.enterFromIdle?.speed || 1.25, (sp) => { if (slot.enterFromIdle) slot.enterFromIdle.speed = sp; }));
        adv.appendChild(makeAssetPicker("exit_to_idle", ["video", "sequence"], slot.exitToIdle?.src || "",
          (v) => setClip("exitToIdle", v), true, slot.exitToIdle?.speed || 1.25, (sp) => { if (slot.exitToIdle) slot.exitToIdle.speed = sp; }));
      }
    }));
  }

  function renderBehaviorsInspector(root) {
    const b = state.current.config.behaviors;
    const isZh = state.lang === "zh-CN";
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.behaviors")}</h2>
      <p class="insp-desc">${isZh ? "全部可选；关闭后桌面右键菜单自动隐藏对应项。" : "Optional behaviors; hidden automatically from desktop menu when disabled."}</p></div>`;

    b.stroll = b.stroll || { enabled: false };
    const stCard = document.createElement("div");
    stCard.className = "card";
    stCard.innerHTML = `<div class="card-head"><label class="inline-check"><input type="checkbox" id="chkStroll" ${b.stroll.enabled !== false ? "checked" : ""}/> ${isZh ? "启用桌面遛弯 (stroll)" : "Enable Desktop Stroll"}</label></div>`;
    stCard.appendChild(makeAssetPicker("walk", ["video", "sequence"], b.stroll.walk?.src || "",
      (v) => b.stroll.walk = v ? { ...(b.stroll.walk || {}), src: v, speed: b.stroll.walk?.speed || 1.0 } : null));
    stCard.appendChild(makeAssetPicker("stop", ["video", "sequence"], b.stroll.stop?.src || "",
      (v) => b.stroll.stop = v ? { ...(b.stroll.stop || {}), src: v, speed: b.stroll.stop?.speed || 1.0 } : null));
    root.appendChild(stCard);
    $("#chkStroll").onchange = (e) => { b.stroll.enabled = e.target.checked; scheduleSave(); };

    b.peek = b.peek || { enabled: false, sideMoods: [] };
    b.peek.sideMoods = b.peek.sideMoods || [];
    const pkCard = document.createElement("div");
    pkCard.className = "card";
    pkCard.innerHTML = `<div class="card-head">
      <label class="inline-check"><input type="checkbox" id="chkPeek" ${b.peek.enabled !== false ? "checked" : ""}/> ${isZh ? "启用趴窗 / 趴屏边 / 趴任务栏" : "Enable Window / Edge Peeks"}</label>
      <button type="button" class="mini-add calm-ctl" id="btnAddMood">＋</button>
    </div>`;
    pkCard.appendChild(makeAssetPicker("window_top", ["video", "sequence"], b.peek.windowTop?.src || "",
      (v) => b.peek.windowTop = v ? { src: v, speed: 1.0 } : null));
    pkCard.appendChild(makeAssetPicker("bottom", ["video", "sequence"], b.peek.bottom?.src || "",
      (v) => b.peek.bottom = v ? { src: v, speed: 1.0 } : null));
    b.peek.sideMoods.forEach((m, idx) => {
      pkCard.appendChild(makeAssetPicker(`side_moods #${idx + 1}`, ["video", "sequence"], m.src || "",
        (v) => { if (!v) b.peek.sideMoods.splice(idx, 1); else b.peek.sideMoods[idx] = { src: v, speed: m.speed || 1.0 }; renderInspector(); }));
    });
    root.appendChild(pkCard);
    $("#chkPeek").onchange = (e) => { b.peek.enabled = e.target.checked; scheduleSave(); };
    $("#btnAddMood").onclick = () => { b.peek.sideMoods.push({ src: "", speed: 1.0 }); renderInspector(); };

    root.appendChild(makeAdvancedAccordion("beh:stroll", (adv) => {
      adv.innerHTML = `<div class="row-3">
        <label class="field"><span>Walk Speed</span><input type="number" class="font-code" id="stSp" step="0.05" value="${b.stroll.walk?.speed || 1.0}"/></label>
        <label class="field"><span>Loop End ms</span><input type="number" class="font-code" id="stLE" step="10" value="${b.stroll.walk?.loopEndMs || 0}"/></label>
        <label class="field"><span>Stop Speed</span><input type="number" class="font-code" id="stStopSp" step="0.05" value="${b.stroll.stop?.speed || 1.0}"/></label>
      </div>
      <div style="display:flex;justify-content:flex-end">
        <button type="button" class="btn calm-ctl" id="btnTestWalkSeam">${isZh ? "测试循环末段衔接" : "Preview Loop Seam"}</button>
      </div>`;
      adv.querySelector("#stSp").oninput = (e) => { if (b.stroll.walk) { b.stroll.walk.speed = Number(e.target.value) || 1.0; scheduleSave(); } };
      adv.querySelector("#stLE").oninput = (e) => { if (b.stroll.walk) { b.stroll.walk.loopEndMs = Number(e.target.value) || 0; scheduleSave(); } };
      adv.querySelector("#stStopSp").oninput = (e) => { if (b.stroll.stop) { b.stroll.stop.speed = Number(e.target.value) || 1.0; scheduleSave(); } };
      adv.querySelector("#btnTestWalkSeam").onclick = () => {
        if (!b.stroll.walk?.src) return;
        const ls = b.stroll.walk.loopStartMs || 0;
        const le = b.stroll.walk.loopEndMs || 0;
        setPreviewMedia(b.stroll.walk.src, {
          speed: b.stroll.walk.speed || 1.0,
          loopStartMs: ls,
          loopEndMs: le,
          startAtMs: le > ls ? Math.max(ls, le - 850) : ls,
          forceRestart: true
        });
      };
    }));
  }

  function renderHitboxesInspector(root) {
    const hbs = state.current.config.hitboxes;
    const inter = state.current.config.interaction;
    const isZh = state.lang === "zh-CN";

    const head = document.createElement("div");
    head.className = "insp-header";
    head.innerHTML = `<h2 class="insp-title">${t("tab.hitboxes")} <span class="count-chip font-code">${hbs.length}</span></h2>
      <p class="insp-desc">${isZh ? "切换到中间画布「框选热区」模式并拖动框选，UV 自动归一化。" : "Switch canvas to Hitboxes mode and drag directly on the character."}</p>`;
    root.appendChild(head);

    const listCard = document.createElement("div");
    listCard.className = "card";
    listCard.innerHTML = `<div class="card-head">
      <span>${isZh ? "热区列表" : "Zones"}</span>
      <span style="display:inline-flex;gap:5px">
        <button type="button" class="btn calm-ctl" id="btnAddHB">＋ Rect</button>
        <button type="button" class="btn calm-ctl" id="btnAddPolyHB">＋ Poly</button>
      </span>
    </div>`;

    hbs.forEach((hb, idx) => {
      const el = document.createElement("div");
      el.className = `hitbox-item ${idx === state.selectedHitbox ? "selected" : ""}`;
      const isPoly = hb.shape === "polygon";
      const uv = hb.uv || [0.3, 0.2, 0.7, 0.4];
      const metaLbl = isPoly
        ? `${hb.points?.length || 0} pts`
        : `[${uv.map(n => Number(n).toFixed(2)).join(", ")}]`;
      el.innerHTML = `<div class="card-head">
          <input type="text" class="compact-input hb-id" value="${esc(hb.id)}" style="width:96px"/>
          <span class="font-code" style="font-size:10.5px;color:var(--text-secondary)">${metaLbl}</span>
          <span style="display:inline-flex;gap:4px">
            <button type="button" class="btn calm-ctl hb-shape" style="height:26px;padding:0 7px;font-size:10.5px" title="Toggle rect/polygon">${isPoly ? "Poly" : "Rect"}</button>
            ${isPoly ? `<button type="button" class="btn calm-ctl hb-pt-add" style="height:26px;padding:0 7px;font-size:10.5px" title="${isZh ? "增加顶点" : "Add vertex"}">+Pt</button>` : ""}
            <button type="button" class="icon-btn calm-ctl hb-test" title="${isZh ? "试播" : "Test"}">${ICON_PLAY}</button>
            <button type="button" class="btn btn-danger hb-del" style="height:28px;padding:0 8px">✕</button>
          </span>
        </div>`;
      el.onclick = (e) => {
        if (e.target.closest("input,button,.studio-dropdown")) return;
        state.selectedHitbox = idx;
        if (hb.clip?.src) setPreviewMedia(hb.clip.src);
        renderInspector();
        renderOverlay();
      };
      el.querySelector(".hb-id").oninput = (e) => { hb.id = e.target.value.trim(); scheduleSave(); renderOverlay(); };
      el.querySelector(".hb-shape").onclick = () => {
        if (hb.shape === "polygon") {
          const pts = hb.points || [[0.3, 0.2], [0.7, 0.2], [0.7, 0.4], [0.3, 0.4]];
          const us = pts.map(p => p[0]), vs = pts.map(p => p[1]);
          hb.shape = "rect";
          hb.uv = [round3(Math.min(...us)), round3(Math.min(...vs)), round3(Math.max(...us)), round3(Math.max(...vs))];
          delete hb.points;
        } else {
          const [u0, v0, u1, v1] = hb.uv || [0.3, 0.2, 0.7, 0.4];
          hb.shape = "polygon";
          hb.points = [[u0, v0], [u1, v0], [u1, v1], [u0, v1]];
          delete hb.uv;
        }
        state.selectedHitbox = idx;
        scheduleSave(); renderInspector(); renderOverlay();
      };
      const addPtBtn = el.querySelector(".hb-pt-add");
      if (addPtBtn) {
        addPtBtn.onclick = () => {
          hb.points = hb.points || [[0.3, 0.2], [0.7, 0.2], [0.5, 0.4]];
          const last = hb.points[hb.points.length - 1], first = hb.points[0];
          hb.points.push([round3((last[0] + first[0]) / 2), round3((last[1] + first[1]) / 2)]);
          state.selectedHitbox = idx;
          scheduleSave(); renderInspector(); renderOverlay();
        };
      }
      el.querySelector(".hb-test").onclick = () => { state.selectedHitbox = idx; playHitboxTest(hb); renderOverlay(); };
      el.querySelector(".hb-del").onclick = () => {
        hbs.splice(idx, 1);
        state.selectedHitbox = Math.min(state.selectedHitbox, hbs.length - 1);
        scheduleSave(); renderValidationDock(); renderInspector(); renderOverlay();
      };
      el.appendChild(makeAssetPicker("clip", ["video", "sequence"], hb.clip?.src || "",
        (v) => hb.clip = v ? { src: v, speed: 1.0 } : null));
      listCard.appendChild(el);
    });
    root.appendChild(listCard);
    $("#btnAddHB").onclick = () => {
      hbs.push({ id: `zone_${hbs.length + 1}`, shape: "rect", uv: [0.30, 0.20, 0.70, 0.40] });
      state.selectedHitbox = hbs.length - 1;
      setToolMode("hitbox");
      scheduleSave(); renderValidationDock(); renderInspector(); renderOverlay();
    };
    $("#btnAddPolyHB").onclick = () => {
      hbs.push({ id: `poly_${hbs.length + 1}`, shape: "polygon", points: [[0.36, 0.18], [0.64, 0.18], [0.58, 0.34], [0.42, 0.34]] });
      state.selectedHitbox = hbs.length - 1;
      setToolMode("hitbox");
      scheduleSave(); renderValidationDock(); renderInspector(); renderOverlay();
    };

    root.appendChild(makeAdvancedAccordion("hitboxes", (adv) => {
      adv.innerHTML = `<div class="row-3">
        <label class="field"><span>Threshold</span><input type="number" class="font-code" id="fOvTh" value="${inter.overpokeThreshold || 0}"/></label>
        <label class="field"><span>Window (s)</span><input type="number" class="font-code" id="fOvWin" value="${inter.overpokeWindowSec || 60}"/></label>
        <label class="field"><span>Action</span><input type="text" id="fOvAct" value="${esc(inter.overpokeAction || "")}" placeholder="peek_side"/></label>
      </div>`;
      adv.querySelector("#fOvTh").oninput = (e) => { inter.overpokeThreshold = Number(e.target.value) || 0; scheduleSave(); };
      adv.querySelector("#fOvWin").oninput = (e) => { inter.overpokeWindowSec = Number(e.target.value) || 60; scheduleSave(); };
      adv.querySelector("#fOvAct").oninput = (e) => { inter.overpokeAction = e.target.value.trim(); scheduleSave(); };
    }));
  }

  function renderAnchorsInspector(root) {
    const a = state.current.config.anchors;
    const isZh = state.lang === "zh-CN";
    a.sideOffsetPx = Math.trunc(Number(a.sideOffsetPx) || 0);
    a.windowTopOffsetPx = Math.trunc(Number(a.windowTopOffsetPx) || 0);
    a.taskbarOffsetPx = Math.trunc(Number(a.taskbarOffsetPx) || 0);

    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.anchors")}</h2>
      <p class="insp-desc">${isZh ? "拖动中间画布彩色虚线微调角色包基准贴边位置；运行时的本机像素偏移请直接在桌面右键 → 设置中调整。" : "Drag colored dashed lines on canvas for pack defaults; end-user machine pixel offsets live in Runtime Settings."}</p></div>`;

    const clampPx = (v) => Math.max(-200, Math.min(200, Math.trunc(Number(v) || 0)));
    const makePxNudge = (label, hint, initialVal, onChange) => {
      const box = document.createElement("div");
      box.className = "nudge-field";
      box.innerHTML = `
        <div class="nudge-head">
          <span class="nudge-title">${esc(label)}</span>
          <span class="nudge-hint">${esc(hint)}</span>
        </div>
        <div class="nudge-row">
          <button type="button" class="btn calm-ctl" data-delta="-5">-5</button>
          <button type="button" class="btn calm-ctl" data-delta="-1">-1</button>
          <input type="number" class="font-code" step="1" min="-200" max="200" value="${clampPx(initialVal)}"/>
          <button type="button" class="btn calm-ctl" data-delta="1">+1</button>
          <button type="button" class="btn calm-ctl" data-delta="5">+5</button>
        </div>`;
      const inp = box.querySelector("input");
      const applyVal = (next) => {
        const v = clampPx(next);
        inp.value = String(v);
        onChange(v);
      };
      inp.oninput = () => applyVal(inp.value);
      box.querySelectorAll("[data-delta]").forEach(btn => {
        btn.onclick = () => applyVal((Number(inp.value) || 0) + Number(btn.dataset.delta));
      });
      box.setVal = (v) => { inp.value = String(clampPx(v)); };
      return box;
    };

    const card = document.createElement("div");
    card.className = "card";
    card.innerHTML = `
      <div class="card-head"><span>${isZh ? "基准比例红线 (0.0 ~ 1.0)" : "Base Normalized Anchors"}</span></div>
      <label class="field"><span>window_top_ledge</span><input type="number" class="font-code" step="0.002" min="0.1" max="0.9" id="aLedge" value="${a.windowTopLedge}"/></label>
      <label class="field"><span>window_top_head</span><input type="number" class="font-code" step="0.002" min="0.05" max="0.8" id="aHead" value="${a.windowTopHead}"/></label>
      <label class="field"><span>taskbar_offset</span><input type="number" class="font-code" step="0.002" min="0.3" max="1.0" id="aTaskbar" value="${a.taskbarOffset}"/></label>
      <label class="field"><span>side_inset</span><input type="number" class="font-code" step="0.002" min="0.005" max="0.35" id="aSide" value="${a.sideInset}"/></label>`;
    root.appendChild(card);

    const bind = (id, key) => $(id).oninput = (e) => { a[key] = Number(e.target.value) || a[key]; renderOverlay(); scheduleSave(); };
    bind("#aLedge", "windowTopLedge");
    bind("#aHead", "windowTopHead");
    bind("#aTaskbar", "taskbarOffset");
    bind("#aSide", "sideInset");

    root.appendChild(makeAdvancedAccordion("anchors:packpx", (adv) => {
      const pkSideCtl = makePxNudge(
        "side_offset_px",
        isZh ? "正值贴边 · 自动镜像 ±" : "+ into edge · mirrored L/R",
        a.sideOffsetPx,
        (v) => { a.sideOffsetPx = v; scheduleSave(); }
      );
      const pkTopCtl = makePxNudge(
        "window_top_offset_px",
        isZh ? "+ 向下 · - 向上" : "+ down · - up",
        a.windowTopOffsetPx,
        (v) => { a.windowTopOffsetPx = v; scheduleSave(); }
      );
      const pkBarCtl = makePxNudge(
        "taskbar_offset_px",
        isZh ? "+ 向下 · - 向上" : "+ down · - up",
        a.taskbarOffsetPx,
        (v) => { a.taskbarOffsetPx = v; scheduleSave(); }
      );
      adv.append(pkSideCtl, pkTopCtl, pkBarCtl);
    }));
  }

  function renderDialoguesInspector(root) {
    const d = activeDialogueConfig() || state.current.dialogues;
    d.states = d.states || {};
    d.touch = d.touch || {};
    d.workingThoughts = d.workingThoughts || [];
    const isZh = state.lang === "zh-CN";
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.dialogues")}</h2>
      <p class="insp-desc">${isZh ? "支持默认 dialogues.toml 与多语言覆盖 (dialogues.<lang>.toml)；无需语音可留空。" : "Supports dialogues.toml plus per-locale overrides (dialogues.<lang>.toml)."}</p></div>`;

    const locs = state.current.localeDialogues || {};
    const langBar = document.createElement("div");
    langBar.className = "card";
    const locOpts = [{ value: "", label: isZh ? "默认 (dialogues.toml)" : "Default (dialogues.toml)" }];
    for (const tag of Object.keys(locs).sort()) {
      locOpts.push({ value: tag, label: `dialogues.${tag}.toml` });
    }
    langBar.innerHTML = `<div class="card-head">
      <span>${isZh ? "当前语言台词文件" : "Locale Manifest"}</span>
      <span style="display:inline-flex;gap:5px">
        <button type="button" class="btn calm-ctl" id="btnAddDlgLang" style="height:26px;padding:0 8px;font-size:11px">＋ ${isZh ? "新增语言" : "Add Locale"}</button>
        ${state.dlgLocale ? `<button type="button" class="btn btn-danger" id="btnDelDlgLang" style="height:26px;padding:0 8px;font-size:11px">✕</button>` : ""}
      </span>
    </div>
    <div id="ddDlgLocaleSlot"></div>`;
    root.appendChild(langBar);
    langBar.querySelector("#ddDlgLocaleSlot").appendChild(createDropdown(locOpts, state.dlgLocale || "", (v) => {
      state.dlgLocale = v;
      renderInspector();
    }));
    langBar.querySelector("#btnAddDlgLang").onclick = () => {
      const next = Object.keys(locs).includes("en") ? "ja" : "en";
      locs[next] = { lang: next, subProbability: 0.10, states: {}, touch: {}, workingThoughts: [] };
      state.current.localeDialogues = locs;
      state.dlgLocale = next;
      scheduleSave(true);
      renderInspector();
    };
    const delLoc = langBar.querySelector("#btnDelDlgLang");
    if (delLoc) {
      delLoc.onclick = () => {
        delete locs[state.dlgLocale];
        state.dlgLocale = "";
        scheduleSave(true);
        renderInspector();
      };
    }

    const addSection = (title, list, onCreate) => {
      const card = document.createElement("div");
      card.className = "card";
      card.innerHTML = `<div class="card-head"><span>${title} <span class="count-chip font-code">${list.length}</span></span><button type="button" class="mini-add calm-ctl">＋</button></div>`;
      card.querySelector(".mini-add").onclick = () => { onCreate(); scheduleSave(); renderInspector(); };

      list.forEach((entry, idx) => {
        const row = document.createElement("div");
        row.className = "dlg-row";
        row.innerHTML = `
          <div class="slot-row">
            <input type="text" class="compact-input d-text" value="${esc(entry.text || "")}" placeholder="${isZh ? "台词 (%Self% / %User%)" : "Text (%Self% / %User%)"}" style="flex:1"/>
            <button type="button" class="btn btn-danger d-del" style="height:29px;padding:0 9px">✕</button>
          </div>`;
        row.querySelector(".d-text").oninput = (e) => { entry.text = e.target.value; scheduleSave(); };
        row.querySelector(".d-del").onclick = () => { list.splice(idx, 1); scheduleSave(); renderInspector(); };
        row.appendChild(makeAssetPicker("audio", ["audio"], entry.audio || "", (v) => entry.audio = v));
        card.appendChild(row);
      });
      root.appendChild(card);
    };

    for (const stKey of ["done", "asking", "error"]) {
      d.states[stKey] = d.states[stKey] || [];
      addSection(`${stKey}`, d.states[stKey], () => d.states[stKey].push({ text: "" }));
    }

    root.appendChild(makeAdvancedAccordion("dialogues", (adv) => {
      adv.innerHTML = `<div class="row-2">
        <label class="field"><span>lang</span><input type="text" class="font-code" id="fDlgLang" value="${esc(d.lang || "zh-CN")}"/></label>
        <label class="field"><span>sub_probability</span><input type="number" class="font-code" step="0.05" min="0" max="1" id="fSubProb" value="${d.subProbability ?? 0.10}"/></label>
      </div>`;
      adv.querySelector("#fDlgLang").oninput = (e) => { d.lang = e.target.value.trim(); scheduleSave(); };
      adv.querySelector("#fSubProb").oninput = (e) => { d.subProbability = Number(e.target.value) || 0; scheduleSave(); };
      addSection("working_thoughts", d.workingThoughts, () => d.workingThoughts.push({ text: "" }));
      d.peek = d.peek || {};
      for (const pkKey of ["side", "window_top", "bottom"]) {
        d.peek[pkKey] = d.peek[pkKey] || [];
        addSection(`peek.${pkKey}`, d.peek[pkKey], () => d.peek[pkKey].push({ text: "" }));
      }
      const seenTouch = new Set();
      for (const hb of (state.current.config.hitboxes || [])) {
        if (!hb.id || seenTouch.has(hb.id)) continue;
        seenTouch.add(hb.id);
        d.touch[hb.id] = d.touch[hb.id] || [];
        addSection(`touch.${hb.id}`, d.touch[hb.id], () => d.touch[hb.id].push({ text: "" }));
      }
    }));
  }

  function renderAssetsInspector(root) {
    const isZh = state.lang === "zh-CN";
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.assets")} <span class="count-chip font-code">${state.current.assets.length}</span></h2>
      <p class="insp-desc">${isZh ? "拖拽或点击上传 MP4 / PNG / WAV，自动按类型归档。" : "Drop MP4 / PNG / WAV files; auto-sorted into video, anchors & audio."}</p></div>`;

    const dz = document.createElement("div");
    dz.className = "dropzone";
    dz.innerHTML = `<div style="font-weight:600">${isZh ? "点击或拖拽多个素材文件到这里" : "Drop or click to upload media"}</div><div style="font-size:11px;color:var(--text-secondary);margin-top:4px">MP4 · WebM · PNG · JPG · WAV · MP3</div><input type="file" multiple style="display:none"/>`;
    const fi = dz.querySelector("input");
    dz.onclick = () => fi.click();
    const handleFiles = async (files) => {
      for (const f of files) {
        try { await uploadAssetFile(f); } catch (err) { toast(`${f.name}: ${err.message}`, "err"); }
      }
      renderValidationDock();
      renderInspector();
    };
    fi.onchange = () => handleFiles(fi.files);
    dz.addEventListener("dragover", (e) => { e.preventDefault(); dz.classList.add("dragover"); });
    dz.addEventListener("dragleave", () => dz.classList.remove("dragover"));
    dz.addEventListener("drop", (e) => { e.preventDefault(); dz.classList.remove("dragover"); handleFiles(e.dataTransfer.files); });
    root.appendChild(dz);

    const seqCard = document.createElement("div");
    seqCard.className = "card";
    seqCard.innerHTML = `<div class="card-head"><span>${isZh ? "alpha_sequence 透明序列帧" : "PNG Frame Sequence"}</span>
      <button type="button" class="btn calm-ctl" id="btnUploadSeq" style="height:26px;padding:0 9px;font-size:11px">${isZh ? "选择多张 PNG" : "Upload PNGs"}</button></div>
      <input type="text" class="compact-input" id="seqNameInput" placeholder="${isZh ? "序列名 (如 idle_seq)" : "Sequence name (e.g. idle_seq)"}"/>
      <input type="file" id="seqFilesInput" multiple accept=".png,.jpg,.jpeg,.webp" style="display:none"/>`;
    root.appendChild(seqCard);
    const seqIn = seqCard.querySelector("#seqFilesInput");
    seqCard.querySelector("#btnUploadSeq").onclick = () => seqIn.click();
    seqIn.onchange = async () => {
      const files = [...(seqIn.files || [])];
      if (!files.length) return;
      const fd = new FormData();
      const seqName = seqCard.querySelector("#seqNameInput").value.trim() || `seq_${Date.now() % 10000}`;
      fd.append("name", seqName);
      for (const f of files) fd.append("frames", f);
      try {
        await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/assets/sequence`, { method: "POST", body: fd });
        await openProject(state.current.id);
        toast(isZh ? `已创建序列帧 ${seqName}` : `Uploaded sequence ${seqName}`);
      } catch (err) {
        toast(err.message, "err");
      }
    };

    const used = usedAssetPaths();
    const list = document.createElement("div");
    list.className = "asset-list";
    for (const a of state.current.assets) {
      const inUse = used.has(a.path);
      const row = document.createElement("div");
      row.className = "asset-row";
      row.innerHTML = `<span class="asset-name" title="${esc(a.path)}">${esc(a.name)}</span>
        <div class="asset-meta-right">
          <span class="asset-size">${formatBytes(a.sizeBytes)}</span>
          <span class="asset-use ${inUse ? "used" : "unused"}">${inUse ? (isZh ? "在用" : "Used") : (isZh ? "未用" : "Unused")}</span>
          <span class="asset-tag">${a.kind}</span>
          <button type="button" class="icon-btn calm-ctl act-pv">${a.kind === "audio" ? ICON_PLAY : ICON_EYE}</button>
          <button type="button" class="icon-btn calm-ctl act-del" title="${isZh ? "删除素材" : "Delete"}">${ICON_DEL}</button>
        </div>`;
      row.querySelector(".act-pv").onclick = () => {
        if (a.kind === "audio") { audioEl.src = mediaURL(a.path); audioEl.play().catch(() => {}); }
        else setPreviewMedia(a.path, { forceRestart: true });
      };
      row.querySelector(".act-del").onclick = async () => {
        try {
          const updated = await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/assets/delete`, {
            method: "POST", headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ path: a.path })
          });
          ensureDefaults(updated);
          state.current = updated;
          if (state.previewMediaPath === a.path) selectPreviewForCurrentTab();
          renderValidationDock();
          renderNavigation();
          renderInspector();
          toast(isZh ? `已移除 ${a.name}` : `Deleted ${a.name}`);
        } catch (err) {
          toast(err.message, "err");
        }
      };
      list.appendChild(row);
    }
    root.appendChild(list);
    maybeAppendChromaBanner(root);
  }

  function esc(s) {
    return String(s ?? "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
  }

  // --- Wire Global Events ---
  function wireEvents() {
    document.addEventListener("click", closeAllDropdowns);

    applyTheme(state.theme);
    applyLang(state.lang);

    const savedW = Number(localStorage.getItem("aaf-studio-insp-w"));
    if (savedW >= 300 && savedW <= 540) {
      document.documentElement.style.setProperty("--inspector-w", savedW + "px");
    }

    document.querySelectorAll("#themeSwitch .seg").forEach(b => { b.onclick = () => applyTheme(b.dataset.themeVal); });
    document.querySelectorAll("#langSwitch .seg").forEach(b => { b.onclick = () => applyLang(b.dataset.langVal); });

    const projTrig = $("#projectTrigger");
    const projMenu = $("#projectMenu");
    projTrig.onclick = (e) => {
      e.stopPropagation();
      const hidden = projMenu.classList.contains("hidden");
      closeAllDropdowns();
      if (hidden) projMenu.classList.remove("hidden");
    };

    document.querySelectorAll(".sidebar .nav-item[data-tab]").forEach(el => {
      el.onclick = () => switchTab(el.dataset.tab, el);
    });
    document.querySelectorAll("#toolModeGroup .seg").forEach(b => {
      b.onclick = () => setToolMode(b.dataset.mode);
    });
    document.querySelectorAll("#backdropGroup .seg").forEach(b => {
      b.onclick = () => {
        state.backdrop = b.dataset.bg;
        document.querySelectorAll("#backdropGroup .seg").forEach(x => x.classList.toggle("active", x === b));
        $("#canvasWrap").className = `canvas-wrap bg-${state.backdrop}`;
      };
    });

    const handle = $("#inspectorResize");
    let resizing = false;
    handle.addEventListener("pointerdown", (e) => {
      resizing = true;
      handle.setAttribute("data-dragging", "true");
      handle.setPointerCapture(e.pointerId);
    });
    handle.addEventListener("pointermove", (e) => {
      if (!resizing) return;
      const w = Math.max(300, Math.min(540, window.innerWidth - e.clientX));
      document.documentElement.style.setProperty("--inspector-w", w + "px");
    });
    handle.addEventListener("pointerup", () => {
      if (!resizing) return;
      resizing = false;
      handle.setAttribute("data-dragging", "false");
      const cur = parseInt(getComputedStyle(document.documentElement).getPropertyValue("--inspector-w"), 10);
      if (cur >= 300 && cur <= 540) localStorage.setItem("aaf-studio-insp-w", String(cur));
    });

    $("#btnVideoPlayPause").onclick = () => {
      if (state.previewKind !== "video") return;
      if (srcVideo.paused) srcVideo.play().catch(() => {});
      else srcVideo.pause();
      updateVideoHud();
    };

    const pointInPoly = (u, v, pts) => {
      if (!pts || pts.length < 3) return false;
      let inside = false;
      for (let i = 0, j = pts.length - 1; i < pts.length; j = i++) {
        const xi = pts[i][0], yi = pts[i][1], xj = pts[j][0], yj = pts[j][1];
        if (((yi > v) !== (yj > v)) && (u < (xj - xi) * (v - yi) / ((yj - yi) || 1e-9) + xi)) inside = !inside;
      }
      return inside;
    };

    $("#canvasFrame").addEventListener("click", (ev) => {
      if (!state.current || state.toolMode !== "preview") return;
      const hbs = state.current.config.hitboxes || [];
      if (!hbs.length) return;
      const rect = $("#canvasFrame").getBoundingClientRect();
      const H = rect.height;
      const canvasTop = H * 0.08;
      const canvasH = Math.max(1, H - canvasTop);
      const u = (ev.clientX - rect.left) / rect.width;
      const v = (ev.clientY - rect.top - canvasTop) / canvasH;
      const hit = hbs.find(h => h.shape === "polygon"
        ? pointInPoly(u, v, h.points)
        : (h.uv && u >= h.uv[0] && u <= h.uv[2] && v >= h.uv[1] && v <= h.uv[3]));
      if (hit) playHitboxTest(hit);
    });

    document.querySelectorAll(".sim-btn[data-sim]").forEach(btn => {
      btn.onclick = async () => {
        const st = btn.dataset.sim;
        const m = clipMetaForState(st);
        const fallback = clipMetaForState("idle");
        if (m.src) setPreviewMedia(m.src, { ...m, forceRestart: true });
        else if (fallback.src) setPreviewMedia(fallback.src, fallback);
        document.querySelectorAll(".sim-btn[data-sim]").forEach(b => b.classList.toggle("active", b === btn));

        const dlg = pickDialogueForState(st);
        const speaker = state.current.config.meta?.defaultNames?.self || state.current.config.meta?.name || "Avatar";
        const tone = st === "error" ? "error" : st === "asking" ? "asking" : "normal";
        if (dlg?.text) showSimBubble(speaker, dlg.text, tone);
        else showSimBubble(`${speaker} · ${st.toUpperCase()}`, state.lang === "zh-CN" ? `模拟进入 ${st} 状态` : `Simulated state: ${st}`, tone);
        if (dlg?.audio) {
          audioEl.src = mediaURL(dlg.audio);
          audioEl.play().catch(() => {});
        }
        try {
          await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/simulate`, {
            method: "POST", headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ state: st, title: `Studio · ${st}` })
          });
        } catch {}
      };
    });

    $("#btnSimMultiAgent").onclick = async () => {
      const m = clipMetaForState("working");
      if (m.src) setPreviewMedia(m.src, m);
      showSimBubble("Multi-Agent · 3 Active", "AG (Working) · Codex (Done) · DSH (Asking)", "asking");
      try {
        await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/simulate`, {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ multiAgent: true })
        });
      } catch {}
    };

    const submitCustomState = () => {
      const inp = $("#customStateKey");
      const key = (inp.value || "").trim().toLowerCase().replace(/[^a-z0-9_-]/g, "");
      if (!key) return toast(state.lang === "zh-CN" ? "请输入有效英文状态名" : "Enter a valid lowercase key", "err");
      state.current.config.states[key] = state.current.config.states[key] || {};
      inp.value = "";
      $("#modalCustomState").classList.add("hidden");
      scheduleSave();
      switchTab("state:" + key);
    };
    $("#btnAddCustomState").onclick = () => {
      $("#customStateKey").value = "";
      $("#modalCustomState").classList.remove("hidden");
      setTimeout(() => $("#customStateKey").focus(), 30);
    };
    $("#btnConfirmCustomState").onclick = submitCustomState;
    $("#customStateKey").onkeydown = (e) => { if (e.key === "Enter") submitCustomState(); };

    window.addEventListener("keydown", (e) => {
      const tag = document.activeElement?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || document.querySelector(".modal-mask:not(.hidden)")) return;
      if (e.code === "Space" && state.previewKind === "video") {
        e.preventDefault();
        $("#btnVideoPlayPause").click();
      } else if ((e.key === "Delete" || e.key === "Backspace") && state.toolMode === "hitbox" && state.selectedHitbox >= 0) {
        const hbs = state.current?.config?.hitboxes;
        if (hbs && hbs[state.selectedHitbox]) {
          e.preventDefault();
          hbs.splice(state.selectedHitbox, 1);
          state.selectedHitbox = Math.min(state.selectedHitbox, hbs.length - 1);
          scheduleSave(); renderValidationDock(); renderInspector(); renderOverlay();
        }
      } else if (e.key === "1") setToolMode("preview");
      else if (e.key === "2") setToolMode("hitbox");
      else if (e.key === "3") setToolMode("anchors");
    });

    $("#btnPushPreview").onclick = async () => {
      await scheduleSave(true);
      try {
        await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/preview`, {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ state: "idle" })
        });
        toast(state.lang === "zh-CN" ? "已热推到桌面 aaf-runtime" : "Preview pushed to runtime");
        refreshRuntimeStatus();
      } catch (err) {
        toast(err.message, "err");
      }
    };
    $("#btnClearPreview").onclick = async () => {
      try {
        await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/preview`, {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ clear: true })
        });
        toast(state.lang === "zh-CN" ? "已恢复正式角色包" : "Restored active pack");
        refreshRuntimeStatus();
      } catch (err) {
        toast(err.message, "err");
      }
    };

    const doExport = async (install, activate) => {
      await scheduleSave(true);
      try {
        const res = await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/export`, {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ install, activate })
        });
        const mb = (res.sizeBytes / (1024 * 1024)).toFixed(2);
        if (install && res.installed) {
          toast(`✓ ${res.name} v${res.version} (${mb} MB)`);
          refreshRuntimeStatus();
        } else if (install && res.installError) {
          toast(res.installError, "err");
        } else {
          toast(`✓ .aafpack (${mb} MB)`);
          window.open(res.downloadUrl, "_blank");
        }
      } catch (err) {
        toast(err.message, "err");
      }
    };
    $("#btnExport").onclick = () => doExport(false, false);
    $("#btnExportInstall").onclick = (e) => {
      fireSweep(e.currentTarget);
      doExport(true, true);
    };

    document.querySelectorAll("[data-close]").forEach(b => {
      b.onclick = () => $("#" + b.dataset.close).classList.add("hidden");
    });
    $("#btnNewProject").onclick = () => $("#modalNew").classList.remove("hidden");
    $("#btnConfirmNew").onclick = async () => {
      try {
        const res = await api("/studio/api/projects/new", {
          method: "POST", headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            id: $("#newProjId").value.trim(),
            name: $("#newProjName").value.trim(),
            author: $("#newProjAuthor").value.trim()
          })
        });
        $("#modalNew").classList.add("hidden");
        await loadProjectList(res.id);
      } catch (err) { toast(err.message, "err"); }
    };

    $("#btnImportModal").onclick = () => {
      const box = $("#installedImportList");
      box.innerHTML = "";
      if (!state.installed.length) {
        box.innerHTML = `<div style="font-size:12px;color:var(--text-secondary)">No installed .aafpack found.</div>`;
      } else {
        for (const item of state.installed) {
          const r = document.createElement("div");
          r.className = "import-row";
          r.innerHTML = `<div><b>${esc(item.name)}</b> <span class="font-code" style="font-size:11px;color:var(--text-secondary)">${esc(item.version || "")}</span></div>
            <button type="button" class="btn calm-ctl">${state.lang === "zh-CN" ? "克隆" : "Clone"}</button>`;
          r.querySelector("button").onclick = async () => {
            try {
              const det = await api("/studio/api/projects/import", {
                method: "POST", headers: { "Content-Type": "application/json" },
                body: JSON.stringify({ sourcePath: item.path })
              });
              $("#modalImport").classList.add("hidden");
              await loadProjectList(det.id);
            } catch (err) { toast(err.message, "err"); }
          };
          box.appendChild(r);
        }
      }
      $("#modalImport").classList.remove("hidden");
    };

    const idz = $("#importDropzone");
    const ifi = $("#importFileInput");
    idz.onclick = () => ifi.click();
    const uploadPackArchive = async (file) => {
      if (!file) return;
      const fd = new FormData();
      fd.append("file", file);
      try {
        const det = await api("/studio/api/projects/import", { method: "POST", body: fd });
        $("#modalImport").classList.add("hidden");
        await loadProjectList(det.id);
      } catch (err) { toast(err.message, "err"); }
    };
    ifi.onchange = () => uploadPackArchive(ifi.files?.[0]);
    idz.addEventListener("dragover", (e) => { e.preventDefault(); idz.classList.add("dragover"); });
    idz.addEventListener("dragleave", () => idz.classList.remove("dragover"));
    idz.addEventListener("drop", (e) => { e.preventDefault(); idz.classList.remove("dragover"); uploadPackArchive(e.dataTransfer?.files?.[0]); });

    $("#btnValidation").onclick = () => {
      const rep = state.current?.validation;
      const box = $("#validationBody");
      if (!rep) return;
      let html = `<div class="val-list">`;
      if (rep.valid) {
        html += `<div class="val-item val-ok">✓ ${t("val.ok", { ready: rep.backboneReady, total: rep.backboneTotal })}</div>`;
      }
      for (const e of (rep.errors || [])) {
        html += `<div class="val-item val-err"><b>${esc(e.field)}</b>: ${esc(e.message)}</div>`;
      }
      for (const w of (rep.warnings || [])) {
        html += `<div class="val-item val-warn"><b>${esc(w.field)}</b>: ${esc(w.message)}</div>`;
      }
      html += `</div>`;
      box.innerHTML = html;
      $("#modalValidation").classList.remove("hidden");
    };
  }

  wireEvents();
  refreshRuntimeStatus();
  setInterval(refreshRuntimeStatus, 8000);
  loadProjectList();
  requestAnimationFrame(renderFrameLoop);
})();
