# AAF (Agent Avatar Framework) — Architecture & Engineering Spec v0.4

> **定位**：面向任意 AI Agent / ADE（Agent Development Environment）的开源、超轻量级桌面原生伴随角色框架。  
> **目标仓库**：`D:\Development\AgentAvatarFramework`（简称 `AAF`）  
> **核心哲学**：**单进程低噪常驻（`< 80 MB` RAM） · 极简 TOML 角色包（`.aafpack`） · 轻量 FastAPI 风格自文档化本地 API · 厂商彻底隔离的 `adapters/` 兼容层 · 零 CGO 纯 Go AAF Studio 工作台**。

---

## 1. 总体架构与已锁定原则

1. **单进程内嵌 `eventflow` + `api`**：`aaf-runtime` 自身内嵌轻量事件流引擎与本地 HTTP/SSE 服务，写入统一发现文件 `%LOCALAPPDATA%\AAF\runtime.json`。免除多进程底噪（比双进程净省 `~12 MB`）并根治多端端口裂脑。
2. **单主角色 + 多 Agent 魔法精灵星光（与头顶总览徽章并存）**：
   - 主角色头顶保留**总览徽章**（最高优先级状态 + 未读总数，点击展开完整会话清单）；
   - 并发运行的多个 Agent / 子代理在主角色周围化作**无轨迹线的魔法精灵光点（Fairy Glow）**：低频呼吸明暗起伏 + 像烛火般细腻的轻盈微闪 + 沿运动路径短短消散的星尘小拖尾（支持悬停查看来源/标题、点击直跳）。
3. **不可变核心骨架 + 高度自由可定制（TOML 角色包）**：
   - **唯一硬性骨架（Immutable Backbone）**：任何角色包仅必须提供 4 个基础状态——**`idle` / `working` / `asking` / `error`**（每个状态可为视频或静图）；
   - **其余全自由增删开关**：`done` 过渡、随机漫游、趴窗/趴任务栏/趴屏边、L2D 热区数量、台词条数、语音条数（甚至完全无语音）全部为**可选项与任意数量数组**，零硬编码数量约束，支持角色包或用户自由开关与扩展自定义状态。
4. **小而美的 FastAPI 风格本地 API**：基于 Go 1.22+ 原生 `http.ServeMux` + 极薄泛型声明层 `core/api`（`< 250` 行，零重型第三方框架），自动校验请求体、统一错误响应并实时导出 **OpenAPI 3.1 (`/v1/openapi.json`)** 与按需交互文档 `/v1/docs`。
5. **清晰分层与独立仓库**：`core/` 零厂商知识、零平台依赖；外部 ADE 适配统一归口顶层 `adapters/`；最终交付物统一置于 `apps/`；新建 `AgentAvatarFramework` 仓库，`GeminiIris` 演进为官方 1 号标杆角色包。

---

## 2. 仓库与代码整体分拆（严格单向 DAG）

```text
AgentAvatarFramework/
├── docs/                           # 正式架构文档、.aafpack 规范、OpenAPI 说明
│
├── core/                           # 平台无关、厂商无关的纯净框架内核（纯 Go 零 CGO）
│   ├── schema/                     # [Layer 0] AAF 内部标准数据契约（Event / Session / JumpAction / Discovery）
│   ├── avatar/                     # [Layer 0] .aafpack 角色资产领域模型、TOML 解析、解压缓存、校验与强降级
│   ├── eventflow/                  # [Layer 1] 多会话事件流引擎（合并、优先级仲裁、防抖、TTL 回收、SSE 扇出）
│   ├── api/                        # [Layer 1] 轻量 FastAPI 风格泛型路由、请求校验、自动 OpenAPI 3.1 导出
│   ├── multiagent/                 # [Layer 2] 多并发 Agent 视觉表现策略（默认灵动星火，可扩展符文/萤火等形态）
│   └── stage/                      # [Layer 2] 舞台引擎（AnimGraph、漫游/停靠、L2D 热区交互、台词与语音调度）
│
├── platform/                       # [Layer 3] 操作系统原生实现层（仅实现 core 定义的 4 个小接口）
│   ├── windows/                    # Win32 透明分层窗、Media Foundation 硬解、GDI+、PrintWindow 叠化切窗、Explorer 脱壳
│   └── stub/                       # macOS / Linux 跨平台编译桩
│
├── adapters/                       # [兼容层] 外部 ADE 翻译器与自动接入器（彻底独立于 core/）
│   ├── common/                     # Shared HTTP client, hook runner & lightweight MCP stdio server
│   ├── antigravity/                # Antigravity 2.0 hooks & window/palette focus jump
│   ├── codex/                      # Codex CLI / Desktop hooks & notify integration
│   ├── dsh/                        # DSH hook/MCP integration
│   └── workbuddy/                  # WorkBuddy hook/MCP integration
│
├── apps/                           # [Layer 4] 独立可执行交付物
│   ├── runtime/                    # aaf-runtime.exe（常驻原生桌宠运行时）
│   ├── cli/                        # aaf.exe（status / emit / hook / mcp / pack / install）
│   └── studio/                     # aaf-studio.exe（纯 Go 零 CGO 内嵌 Web 工作台，Figma 校准 / 实时抠像 / 序列帧 / 多边形热区）
│
├── examples/
│   └── minimal-avatar/             # 1 张静图 + 1 份 avatar.toml 的 5 分钟最简示例包
└── scripts/                        # build_all.ps1、install.ps1、uninstall.ps1、build_iris_pack.ps1
```

### 依赖边界铁律
1. **`core/schema` 与 `core/avatar`**：零内部依赖，任何工具（包括 `apps/studio` 和 `adapters/*`）均可直接复用。
2. **`core/schema` vs `adapters/*` 职责绝不混淆**：
   - `core/schema` 只定义 AAF 自己的通用事件模型，**绝不出现** Antigravity / Codex / Claude 等厂商字段；
   - `adapters/<vendor>` 负责把该 ADE 的原生 Hook stdin、环境变量或 RPC 负载翻译成 `core/schema.Event`，并提供 `Integrate()` / `Uninstall()` 自动配置注入。
3. **`core/*` 严禁 import `platform/*` 或 `adapters/*`**，确保全套核心状态机、角色包解析与 API 路由可在任意 OS 上毫秒级纯单测。

---

## 3. `.aafpack` v1 角色包结构（TOML 极简双文件方案）

`.aafpack` 是由 `AAF Studio` 校验打包生成的标准 ZIP 归档。导入运行时自动解压至 `%LOCALAPPDATA%\AAF\packs\<id>\<version>\`，运行期直接流式读取磁盘媒体，绝不在内存中整包驻留大视频。

```text
iris-official-1.0.0.aafpack
├── avatar.toml              # [必需] 角色元数据、画幅、抠像、状态动画图、停靠锚点、热区、多 Agent 视觉风格
├── dialogues.toml           # [可选] 默认语言台词与语音映射（可扩展 dialogues.en.toml / dialogues.ja.toml）
├── preview.png              # [必需] 缩略预览图（Studio 与切换菜单展示）
└── assets/
    ├── video/               # H.264 MP4 绿幕片段
    ├── seq/                 # alpha_sequence 透明 PNG 序列帧子目录（如 assets/seq/idle/0001.png）
    ├── anchors/             # 静态锚点图 / 透明 PNG 兜底静图（亦兼容 assets/images/）
    └── audio/               # 16-bit PCM WAV / OGG / MP3
```

### 3.1 `avatar.toml` 示例（单文件覆盖全部技术参数）

```toml
schema_version = "1.0"

[meta]
id = "official.iris"
name = "Iris"
version = "1.0.0"
author = "WittyRyuji"
license = "MIT"
min_runtime = "0.1.0"

[meta.default_names]
self = "Iris"
user = "Ryuji"

[canvas]
width = 240
height = 430
presets = { s = [190, 340], m = [240, 430], l = [300, 535] }

[renderer]
type = "chroma_video"        # chroma_video | static_image | alpha_sequence | (v2) live2d
chroma_color = "#00FF00"
similarity = 0.32
smoothness = 0.14
spill_suppress = 0.85

[states.idle]
loop = "assets/video/green_idle_loop.mp4"
fallback_image = "assets/images/idle.png"

[states.working]
enter_from_idle = { src = "assets/video/green_idle_to_working.mp4", speed = 1.45 }
loop = "assets/video/green_working_baroque_loop.mp4"

[states.done]
once = { src = "assets/video/green_working_to_done_idle.mp4", speed = 1.25 }
settle_to = "idle"

[states.asking]
loop = "assets/video/green_asking_loop.mp4"

[states.error]
loop = "assets/video/green_error_loop.mp4"

[behaviors.stroll]
walk = { src = "assets/video/green_walk_side.mp4", speed = 1.45 }
stop = { src = "assets/video/green_walk_to_idle.mp4", speed = 1.65 }

[behaviors.peek]
side_moods = [
  "assets/video/green_peek_curious.mp4",
  "assets/video/green_peek_impatient.mp4",
  "assets/video/green_peek_bored.mp4",
]
window_top = "assets/video/green_peek_window_top.mp4"
bottom = "assets/video/green_peek_bottom.mp4"

[anchors]                    # 全部由 AAF Studio 拖动红线自动校准写入
window_top_ledge = 0.404
window_top_head = 0.288
taskbar_offset = 0.945
side_inset = 0.065

[multiagent]                 # 多 Agent 伴随表现策略（完全可选，可设 style = "none" 关闭）
style = "fairy_glow"         # fairy_glow（护眼清晰精灵光点） | rune_halo | none
max_wisps = 8
breath_period_sec = [4.5, 6.5]
rim_light_strength = 0.14    # 精灵掠过时对主角色发梢/轮廓投射的极轻柔边缘光（0 可关）
trail_length = 6             # 短星尘小拖尾长度
colors = { working = "#22B8FF", done = "#1ED492", asking = "#9D6BFF", error = "#FF5A78" }

[interaction]
overpoke_window_sec = 60
overpoke_threshold = 15
overpoke_action = "flee_to_edge"

[[hitboxes]]
id = "ears_flower"
shape = "rect"               # 支持 rect / polygon，归一化 UV 坐标
uv = [0.30, 0.07, 0.405, 0.195]
clip = "assets/video/green_touch_ears.mp4"

[[hitboxes]]
id = "chest"
shape = "rect"
uv = [0.37, 0.285, 0.60, 0.44]
clip = "assets/video/green_touch_chest.mp4"
post_action = "flee_to_edge"
post_delay_ms = 4350
```

### 3.2 `dialogues.toml` 示例（天然支持多语言扩展与音声配对）

```toml
lang = "zh-CN"
sub_probability = 0.10       # 副字幕（如德语彩蛋）与副语音统一触发概率

[[states.done]]
text = "做好啦~"
audio = "assets/audio/zh_v2_done.wav"
sub = "…lob mich doch ein bisschen."
sub_audio = "assets/audio/de_done.wav"

[[states.done]]
text = "嗯，这一步处理完了。"
audio = "assets/audio/zh_v2_done_2.wav"

[[working_thoughts]]
text = "好麻烦……算了，还是老老实实拆开看。"
sub = "…so umständlich."

[[touch.ears_flower]]
text = "耳朵和发饰别突然碰，很让%Self%分心。"
sub = "…nicht einfach an die Ohren fassen."
```

> [!IMPORTANT]
> **核心骨架 vs 自由定制契约（Backbone & Optionality Contract）**
>
> | 能力模块 | 是否必选 | 数量与定制自由度 | 缺省 / 关闭时的运行时行为 |
> | :--- | :---: | :--- | :--- |
> | **4 基础骨架态**（`idle` / `working` / `asking` / `error`） | **必选** | 每态可配循环视频或单张静图；过渡片段可选 | 校验器（`aaf validate` / Studio）强制检查此 4 态完备 |
> | **`done` 完工动作** | 可选 | 0 条或 1+ 条（可随机选播） | 未配或关闭时直接平滑回 `idle`，照常展示气泡与 `✓` 徽章 |
> | **自定义扩展态**（如 `sleeping` / `celebrating`） | 可选 | 任意数量自定义键名 | 若角色包未声明该扩展态，按事件 `fallback_state` 自动落回 4 骨架态 |
> | **自主行为**（遛弯、趴窗、趴任务栏、趴屏边） | 可选 | 全部可单独开关（`enabled = false`），表情数量任意 | 未配某行为则菜单自动隐藏该项，绝不报错或强行漫游 |
> | **L2D 触摸热区**（`[[hitboxes]]`） | 可选 | 0 个或任意 N 个（自由命名与自定义规则） | 0 热区时退化为纯点击/拖拽交互，无硬编码部位假定 |
> | **台词与语音池**（`dialogues.toml` + `audio/`） | 可选 | 0 条、1 条或任意 N 条；可纯文字无语音、可无副字幕 | 无语音时自动静音显示气泡；多条时动态无连重随机轮播 |

---

## 4. `aaf-runtime` 运行时与 `core/multiagent` 灵动星火设计

### 4.1 单进程运行模型
- **单实例保护**：Windows Named Mutex `Local\AAFRuntimeSingleInstance` + 进程启动由 Windows Explorer 桌面壳托管，彻底不受任何 IDE/MCP 进程组重启影响。
- **用户级配置**：`%LOCALAPPDATA%\AAF\config.toml`（记忆工位、音量、随机活动频率、称谓、当前激活角色包、是否开启 `debug_no_auth`）。
- **发现文件**：`%LOCALAPPDATA%\AAF\runtime.json`（仅约 150 字节，供 CLI、WittyWorkGo、Python/Node/PowerShell 脚本零依赖读取 `addr` 与 `token`）。

### 4.2 `core/multiagent`：无轨迹线魔法精灵光点（Fairy Glow）
`core/multiagent` 定义统一的 `AgentPresence` 数据模型（每个并发 Agent / 子代理一条记录：来源、状态、标题、`jumpAction`），视觉渲染采用可插拔 `PresenceStyle`，默认风格为 **`fairy_glow`**：

- **零轨迹线，非周期自由回荡**：绝不画任何几何椭圆线；每颗精灵光点在主角色周围叠加多组不可通约低频正弦（`0.29Hz + 0.63Hz + 1.09Hz` 平滑高低回荡 + 缓慢半径游弋与角速度微变），在发梢、肩侧与裙摆间自由起伏、永不机械重复，按伪 3D 深度 $z < 0$ / $z \ge 0$ 自然穿插在主角色**身后与身前**；
- **清晰不发虚 + 护眼慢呼吸 + 柔光短拖尾**：
  - **高清晰精灵内核**：提高主体不透明度与核心饱和度，无论浅色还是深色桌面都能一眼看清，不发虚；
  - **护眼慢呼吸**：移除会令眼睛疲劳的高频快闪，改用周期 `4.5–6.5s` 的柔和慢呼吸亮度变化 + 极缓慢温和的微幅律动（`~0.6Hz`），长时间挂在屏幕余光里完全不刺眼；
  - **短小拖尾**：仅贴着运动路径留下一小段短短 5–6 节纤细柔光丝带自然消散；
- **对主角色的实时动态边缘照亮（Dynamic Rim Lighting）**：
  - 当精灵光点公转经过主角色身侧或前方时，渲染管线按光点到角色边缘的距离与当前呼吸亮度，**仅在主角色非透明像素（`alpha > 0`）上叠加柔和的同色边缘受光与漫反射光晕**（例如青蓝 `Working` 光点掠过左侧发梢时，左肩与发梢自然泛起柔和星蓝受光；可在 `avatar.toml` 中通过 `rim_light_strength` 调强弱或设为 `0` 关闭），纯 Go 合成额外耗时 `< 0.25ms/帧`、零额外内存；
- **与头顶总览徽章并存分工**：
  - **主角色周围精灵光点**：实时反映“现在有哪些 Agent 正在干活 / 完工 / 待审批 / 报错”；悬停单颗光点弹出简短来源+标题，点击直跳该会话；
  - **头顶总览徽章**：汇总最高优先级图标（`!` > `?` > `✓`）与未读总数，点击展开完整清单与「全部已读」。

---

## 5. 轻量 FastAPI 风格本地 API（`core/api`）

不引入任何重型 Web 框架，在 Go 1.22+ 标准库 `net/http` 上封装 `< 250` 行的声明式微框架 **`core/api`**：

```go
// 声明即文档、声明即校验（FastAPI 风格开发体验，零外部重依赖）
api.Post(r, "/v1/events", "上报 Agent 会话状态事件", h.IngestEvent)
api.Post(r, "/v1/sessions/read", "标记单条或全部会话已读", h.MarkRead)
api.Get(r,  "/v1/sessions", "查询活跃会话与多 Agent 星火快照", h.ListSessions)
api.Get(r,  "/v1/packs", "列出已安装的 .aafpack 角色包", h.ListPacks)
api.Post(r, "/v1/packs/activate", "运行时热切换角色包", h.ActivatePack)
api.Post(r, "/v1/packs/preview", "AAF Studio 草稿实时预览通道", h.PreviewPack)
```

### 内置能力（小而美）
1. **强类型自动编解码与校验**：泛型 Handler `func(ctx, Req) (Resp, error)` 自动完成 JSON 解码、字段校验（必填/枚举/loopback 安全校验），失败统一返回 FastAPI 风格的 `422` 结构化 `detail` 列表；
2. **自动 OpenAPI 3.1 (`GET /v1/openapi.json`)**：启动时根据注册的路由与 Go 结构体 tag 自动生成标准 OpenAPI 3.1 Schema，社区写任何语言（Python / TS / Rust / Lua）的 Adapter 或插件都能一键对照或生成客户端；
3. **按需交互文档 (`GET /v1/docs`)**：极简内嵌单页测试台（仅在浏览器访问时吐出，平时 0 内存）；
4. **SSE 实时流 (`GET /v1/stream`)**：向 Studio 或外部仪表盘推送实时状态与星火变更；
5. **鉴权**：默认所有写端点校验 `Authorization: Bearer <token>`（来自 `runtime.json`），支持 `config.toml` 中 `debug_no_auth = true` 方便本机开发直调。

---

## 6. 跨 ADE 兼容层（`adapters/`）

`adapters/` 与 `core/schema` 彻底解耦，每家 ADE 实现同一个极简 `Adapter` 接口：

```go
type Adapter interface {
    ID() string                                          // e.g. "antigravity", "codex", "claude", "wittywork"
    DisplayName() string
    TranslateHook(event string, stdin []byte, env Env) ([]schema.Event, error)
    DetectInstalled() (InstalledInfo, bool)              // 供 aaf integrate 自动扫描
    Install(aafBinPath string) error                     // 幂等非破坏式写入（先备份）
    Uninstall() error                                    // 一键干净还原
}
```

### 4 级声明式 `jumpAction`（全部在 `core/schema` 中定义）
| 优先级 | `type` | 典型 ADE | 机制 |
| :---: | :--- | :--- | :--- |
| **1** | `http_callback` | **WittyWorkGo** / 自研本地宿主 | POST 本机回环 URL，0ms 原生直切会话 |
| **2** | `uri` | VS Code / Cursor / Zed / 未来深链 ADE | 系统协议深链直跳 |
| **3** | `window_focus` | **Antigravity 2.0** / **Codex** / **GoLand ACP** / 终端 **Claude Code** | 置前目标窗口；附带 `palette` 策略时启用 `< 350ms` 叠化直切 + 截断标题防误切 |
| **4** | `none` | 无头 CI / Cron 后台任务 | 仅标已读 |

---

## 7. 演进里程碑

| 阶段 | 核心交付物 | 验收门槛 |
| :--- | :--- | :--- |
| **Phase 1：骨架与契约** | 初始化 `D:\Development\AgentAvatarFramework`，落地 `core/schema`、`core/avatar`（TOML 解析/校验/降级）、`core/eventflow`、`core/api`（泛型路由 + `/v1/openapi.json`）、`core/multiagent` | 纯 Go 跨平台单测全绿；`curl` + `/v1/docs` 可直接驱动多会话状态流与 OpenAPI 输出 |
| **Phase 2：原生运行时迁移** | 将已验证的 Windows 原生引擎去硬编码迁入 `platform/windows` + `core/stage` + `apps/runtime`，落地无轨迹线灵动星火渲染 | `iris.aafpack` 在 `aaf-runtime` 完整复刻当前全部能力，常驻 `< 80 MB`，多 Agent 星火灵动流畅 |
| **Phase 3：兼容层与多端联调** | 实现 `apps/cli`（`aaf hook / mcp / pack / install / status / emit`）及 Antigravity / Codex / DSH / WorkBuddy 适配器 | 同机并发跑 4 端 ADE 零裂脑，多会话优先级与星火/徽章跳转稳定 |
| **Phase 4：AAF Studio 与安装包** | `apps/studio`（纯 Go 零 CGO 可视化工作台：素材/序列帧上传、实时绿幕抠像、矩形/多边形热区、Figma 外置校准红线、`中｜EN` 与双主题、多语言 `dialogues.<lang>.toml`、一键导出热推）+ `install.ps1` / CI Release | 零代码生成完整角色包并热激活至 `aaf-runtime`，跨平台 CI 通过 |
