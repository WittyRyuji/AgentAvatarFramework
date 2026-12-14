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
  const ICON_PLAY = `<svg viewBox="0 0 24 24" width="12" height="12" fill="currentColor"><polygon points="6 4 20 12 6 20 6 4"/></svg>`;
  const ICON_EYE = `<svg viewBox="0 0 24 24" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>`;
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
      item.innerHTML = `<span class="dd-label">${esc(p.name || p.id)}</span><span class="dd-item-sub">v${esc(p.version || "1.0.0")}</span>`;
      item.onclick = (e) => {
        e.stopPropagation();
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
  }

  function scheduleSave(immediate = false) {
    if (!state.current) return;
    if (state.saveTimer) clearTimeout(state.saveTimer);
    const run = async () => {
      try {
        const updated = await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/config`, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ config: state.current.config, dialogues: state.current.dialogues })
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

  function syncCanvasSize() {
    if (!state.current) return;
    const w = Math.max(160, Math.min(480, Number(state.current.config.canvas.width) || 240));
    const h = Math.max(220, Math.min(760, Number(state.current.config.canvas.height) || 430));
    canvas.width = w;
    canvas.height = h;
    offCanvas.width = w;
    offCanvas.height = h;
    overlaySvg.setAttribute("viewBox", `0 0 ${w} ${h}`);
    const stage = $("#canvasStage");
    const scale = Math.min(330 / w, 520 / h);
    stage.style.width = Math.round(w * scale) + "px";
    stage.style.height = Math.round(h * scale) + "px";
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

  function setPreviewMedia(rel) {
    const sil = $("#irisSilhouetteBg");
    if (!rel) {
      state.previewMediaPath = "";
      state.previewKind = "";
      srcVideo.pause();
      srcVideo.removeAttribute("src");
      sil.classList.remove("has-media");
      $("#canvasEmpty").classList.remove("hidden");
      ctx.clearRect(0, 0, canvas.width, canvas.height);
      return;
    }
    if (state.previewMediaPath === rel) return;
    state.previewMediaPath = rel;
    sil.classList.add("has-media");
    $("#canvasEmpty").classList.add("hidden");
    const lower = rel.toLowerCase();
    const url = mediaURL(rel);
    if (lower.endsWith(".mp4") || lower.endsWith(".webm") || lower.endsWith(".mov")) {
      state.previewKind = "video";
      srcVideo.src = url;
      srcVideo.play().catch(() => {});
    } else {
      state.previewKind = "image";
      srcVideo.pause();
      srcImg.src = url;
    }
  }

  function firstMediaOfState(stKey) {
    const slot = state.current?.config?.states?.[stKey];
    if (!slot) return "";
    if (slot.loop?.src) return slot.loop.src;
    if (slot.once?.src) return slot.once.src;
    if (slot.variants?.length && slot.variants[0].src) return slot.variants[0].src;
    return slot.fallbackImage || "";
  }

  function selectPreviewForCurrentTab() {
    if (!state.current) return;
    if (state.activeTab.startsWith("state:")) {
      const k = state.activeTab.slice(6);
      setPreviewMedia(firstMediaOfState(k) || firstMediaOfState("idle"));
      return;
    }
    if (state.activeTab === "anchors") {
      const pk = state.current.config.behaviors?.peek;
      setPreviewMedia(pk?.windowTop?.src || pk?.bottom?.src || firstMediaOfState("idle"));
      return;
    }
    if (state.activeTab === "hitboxes") {
      const hb = state.current.config.hitboxes?.[state.selectedHitbox];
      setPreviewMedia(hb?.clip?.src || firstMediaOfState("idle"));
      return;
    }
    setPreviewMedia(firstMediaOfState("idle"));
  }

  function smoothstep(e0, e1, x) {
    const t = Math.max(0, Math.min(1, (x - e0) / (e1 - e0)));
    return t * t * (3 - 2 * t);
  }

  function renderFrameLoop() {
    requestAnimationFrame(renderFrameLoop);
    if (!state.current || !state.previewMediaPath) return;

    const w = canvas.width;
    const h = canvas.height;
    const canvasTop = Math.round(h * 0.08);
    const canvasH = Math.max(1, h - canvasTop);

    let ready = false;
    if (state.previewKind === "video" && srcVideo.readyState >= 2) {
      offCtx.clearRect(0, 0, w, h);
      offCtx.drawImage(srcVideo, 0, canvasTop, w, canvasH);
      ready = true;
    } else if (state.previewKind === "image" && srcImg.complete && srcImg.naturalWidth > 0) {
      offCtx.clearRect(0, 0, w, h);
      offCtx.drawImage(srcImg, 0, canvasTop, w, canvasH);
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
        if (!hb.uv || hb.uv.length !== 4) return;
        const [u0, v0, u1, v1] = hb.uv;
        const x = u0 * W;
        const y = canvasTop + v0 * canvasH;
        const rw = Math.max(4, (u1 - u0) * W);
        const rh = Math.max(4, (v1 - v0) * canvasH);
        const sel = idx === state.selectedHitbox;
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
      const target = ev.target.closest("[data-hb]");
      if (target) {
        const idx = Number(target.dataset.hb);
        state.selectedHitbox = idx;
        const uv = state.current.config.hitboxes[idx].uv;
        state.dragging = { kind: "move_hb", idx, startPt: pt, origUV: [...uv] };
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
    state.dragging = null;
    scheduleSave();
    renderInspector();
  });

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
      pv.onclick = () => setPreviewMedia(currentVal);
      row.appendChild(pv);
    }

    wrap.appendChild(row);
    wrap.addEventListener("dragover", (e) => { e.preventDefault(); wrap.classList.add("dragover"); });
    wrap.addEventListener("dragleave", () => wrap.classList.remove("dragover"));
    wrap.addEventListener("drop", async (e) => {
      e.preventDefault();
      wrap.classList.remove("dragover");
      const file = e.dataTransfer?.files?.[0];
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
    });
    return wrap;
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
        <label class="field"><span>${isZh ? "画布宽度 (px)" : "Canvas Width"}</span><input type="number" class="font-code" id="fCanW" value="${c.canvas.width || 240}"/></label>
        <label class="field"><span>${isZh ? "画布高度 (px)" : "Canvas Height"}</span><input type="number" class="font-code" id="fCanH" value="${c.canvas.height || 430}"/></label>
      </div>`;
    root.appendChild(card1);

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
      { value: "static_image", label: isZh ? "static_image (透明 PNG)" : "static_image (Alpha PNG)" }
    ], c.renderer.type === "static_image" ? "static_image" : "chroma_video", (v) => {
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
    bind("#fCanW", v => { c.canvas.width = Number(v) || 240; syncCanvasSize(); renderOverlay(); });
    bind("#fCanH", v => { c.canvas.height = Number(v) || 430; syncCanvasSize(); renderOverlay(); });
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
      primaryCard.appendChild(makeAssetPicker(isZh ? "完工动画 (once)" : "One-shot Clip (once)", ["video"], slot.once?.src || "",
        (v) => setClip("once", v)));
    }
    primaryCard.appendChild(makeAssetPicker(isZh ? "主循环视频 (loop)" : "Loop Video (loop)", ["video"], slot.loop?.src || "",
      (v) => setClip("loop", v)));
    primaryCard.appendChild(makeAssetPicker(isZh ? "兜底静图 / 透明 PNG" : "Fallback Image (PNG/JPG)", ["image"], slot.fallbackImage || "",
      (v) => { slot.fallbackImage = v; }));
    root.appendChild(primaryCard);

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
        adv.appendChild(makeAssetPicker("enter_from_idle", ["video"], slot.enterFromIdle?.src || "",
          (v) => setClip("enterFromIdle", v), true, slot.enterFromIdle?.speed || 1.25, (sp) => { if (slot.enterFromIdle) slot.enterFromIdle.speed = sp; }));
        adv.appendChild(makeAssetPicker("exit_to_idle", ["video"], slot.exitToIdle?.src || "",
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
    stCard.appendChild(makeAssetPicker("walk", ["video"], b.stroll.walk?.src || "",
      (v) => b.stroll.walk = v ? { ...(b.stroll.walk || {}), src: v, speed: b.stroll.walk?.speed || 1.0 } : null));
    stCard.appendChild(makeAssetPicker("stop", ["video"], b.stroll.stop?.src || "",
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
    pkCard.appendChild(makeAssetPicker("window_top", ["video"], b.peek.windowTop?.src || "",
      (v) => b.peek.windowTop = v ? { src: v, speed: 1.0 } : null));
    pkCard.appendChild(makeAssetPicker("bottom", ["video"], b.peek.bottom?.src || "",
      (v) => b.peek.bottom = v ? { src: v, speed: 1.0 } : null));
    b.peek.sideMoods.forEach((m, idx) => {
      pkCard.appendChild(makeAssetPicker(`side_moods #${idx + 1}`, ["video"], m.src || "",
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
      </div>`;
      adv.querySelector("#stSp").oninput = (e) => { if (b.stroll.walk) { b.stroll.walk.speed = Number(e.target.value) || 1.0; scheduleSave(); } };
      adv.querySelector("#stLE").oninput = (e) => { if (b.stroll.walk) { b.stroll.walk.loopEndMs = Number(e.target.value) || 0; scheduleSave(); } };
      adv.querySelector("#stStopSp").oninput = (e) => { if (b.stroll.stop) { b.stroll.stop.speed = Number(e.target.value) || 1.0; scheduleSave(); } };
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
    listCard.innerHTML = `<div class="card-head"><span>${isZh ? "热区列表" : "Zones"}</span><button type="button" class="btn calm-ctl" id="btnAddHB">＋</button></div>`;

    hbs.forEach((hb, idx) => {
      const el = document.createElement("div");
      el.className = `hitbox-item ${idx === state.selectedHitbox ? "selected" : ""}`;
      const uv = hb.uv || [0.3, 0.2, 0.7, 0.4];
      el.innerHTML = `<div class="card-head">
          <input type="text" class="compact-input hb-id" value="${esc(hb.id)}" style="width:124px"/>
          <span class="font-code" style="font-size:10.5px;color:var(--text-secondary)">[${uv.map(n => Number(n).toFixed(2)).join(", ")}]</span>
          <button type="button" class="btn btn-danger hb-del" style="height:26px;padding:0 8px">✕</button>
        </div>`;
      el.onclick = (e) => {
        if (e.target.closest("input,button,.studio-dropdown")) return;
        state.selectedHitbox = idx;
        if (hb.clip?.src) setPreviewMedia(hb.clip.src);
        renderInspector();
        renderOverlay();
      };
      el.querySelector(".hb-id").oninput = (e) => { hb.id = e.target.value.trim(); scheduleSave(); renderOverlay(); };
      el.querySelector(".hb-del").onclick = () => {
        hbs.splice(idx, 1);
        state.selectedHitbox = Math.min(state.selectedHitbox, hbs.length - 1);
        scheduleSave(); renderValidationDock(); renderInspector(); renderOverlay();
      };
      el.appendChild(makeAssetPicker("clip", ["video"], hb.clip?.src || "",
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
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.anchors")}</h2>
      <p class="insp-desc">${isZh ? "拖动中间画布彩色虚线微调贴边位置；桌面热推预览实时生效。" : "Drag colored dashed lines on canvas to align window-top, taskbar & edge peeks."}</p></div>`;

    const card = document.createElement("div");
    card.className = "card";
    card.innerHTML = `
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
  }

  function renderDialoguesInspector(root) {
    const d = state.current.dialogues;
    const isZh = state.lang === "zh-CN";
    root.innerHTML = `<div class="insp-header"><h2 class="insp-title">${t("tab.dialogues")}</h2>
      <p class="insp-desc">${isZh ? "可配 0 条或任意多条台词与语音；无需语音可留空。" : "Author 0..N state dialogues & audio lines; audio is optional."}</p></div>`;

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
      for (const hb of (state.current.config.hitboxes || [])) {
        if (!hb.id) continue;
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

    const list = document.createElement("div");
    list.className = "asset-list";
    for (const a of state.current.assets) {
      const row = document.createElement("div");
      row.className = "asset-row";
      row.innerHTML = `<span class="asset-name" title="${esc(a.path)}">${esc(a.name)}</span>
        <div style="display:flex;align-items:center;gap:6px">
          <span class="asset-tag">${a.kind}</span>
          <button type="button" class="icon-btn calm-ctl">${a.kind === "audio" ? ICON_PLAY : ICON_EYE}</button>
        </div>`;
      row.querySelector("button").onclick = () => {
        if (a.kind === "audio") { audioEl.src = mediaURL(a.path); audioEl.play().catch(() => {}); }
        else setPreviewMedia(a.path);
      };
      list.appendChild(row);
    }
    root.appendChild(list);
  }

  function esc(s) {
    return String(s ?? "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
  }

  // --- Wire Global Events ---
  function wireEvents() {
    document.addEventListener("click", closeAllDropdowns);

    applyTheme(state.theme);
    applyLang(state.lang);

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
    });

    document.querySelectorAll(".sim-btn[data-sim]").forEach(btn => {
      btn.onclick = async () => {
        const st = btn.dataset.sim;
        const m = firstMediaOfState(st);
        if (m) setPreviewMedia(m);
        document.querySelectorAll(".sim-btn[data-sim]").forEach(b => b.classList.toggle("active", b === btn));
        try {
          await api(`/studio/api/projects/${encodeURIComponent(state.current.id)}/simulate`, {
            method: "POST", headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ state: st, title: `Studio · ${st}` })
          });
        } catch {}
      };
    });

    $("#btnAddCustomState").onclick = () => {
      const name = prompt(state.lang === "zh-CN" ? "输入自定义扩展状态名（英文小写）：" : "Custom state key (lowercase):");
      if (!name) return;
      const key = name.trim().toLowerCase().replace(/[^a-z0-9_-]/g, "");
      if (!key) return;
      state.current.config.states[key] = state.current.config.states[key] || {};
      scheduleSave();
      switchTab("state:" + key);
    };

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
