# ExcelParser Viva 桌面端迁移设计文档

- **日期**：2026-12-16
- **目标分支**：`viva`（基于 `main` 切出）
- **核心目标**：使用纯 Go、GPU 原生桌面框架 `github.com/vivaui/viva`（`v0.7.1`）完全替换现有 Wails v3 + Vue 3 桌面端实现，高度还原现有 UI 样式与全部交互行为，同时完整保留 `core/` 核心解析逻辑与 `main_cli.go` CLI 模式。

---

## 1. 范围与分支清理策略

### 1.1 替换范围
在 `viva` 分支上完全移除 Wails + Vue 前端栈：
- 删除 `frontend/`（Vue 源码、Naive UI、Wails bindings、npm 产物）
- 删除 `Taskfile.yml` 以及 `build/` 下 Wails 专属脚手架与跨平台打包配置
- 将 `build/appicon.png` 移至 `assets/appicon.png`（由 Go `embed` 嵌入窗口图标）
- 清理 `go.mod` 中 `github.com/wailsapp/wails/v3` 及其独占传递依赖，Go 版本升级至 `1.26.0`，新增 `github.com/vivaui/viva v0.7.1`
- 更新 `build.cmd` 与 `CLAUDE.md` 中的构建命令说明为纯 Go / Viva 方式

### 1.2 保留范围
- `core/` 目录保持原样，不破坏现有解析、格式化、国际化与缓存行为
- `main_cli.go`（`//go:build cli`）保持原样可用
- `.excelparser.json` 配置文件结构与字段名保持 100% 向后兼容

---

## 2. 目录与架构分层

```text
excelparser/
├── main.go               # //go:build !cli  — Viva 桌面端极简入口，调用 gui.Run()
├── main_cli.go           # //go:build cli   — 原 CLI 入口，不变
├── assets/
│   ├── embed.go          # embed appicon.png 并解码为 app.WindowIcon
│   └── appicon.png       # 窗口图标资源
├── core/                 # Excel 解析与导出核心，保持不变
├── service/
│   ├── service.go        # 纯 Go 业务服务（无 Wails 依赖）
│   └── service_test.go   # service 单元测试
└── gui/
    ├── app.go            # 窗口配置、Delivery 装配、Run()
    ├── theme.go          # Apple 浅色风格 Theme 与状态胶囊颜色常量
    ├── model.go          # UI 状态模型、状态同步、防抖保存、后台导出调度
    ├── config_section.go # 顶部三栏配置区（路径组 + 格式多选/目标语言 + 操作按钮）
    ├── options_bar.go    # 全选（含半选态）+ 强制导出 / 紧凑输出 / JSON 美化
    ├── file_table.go     # 固定表头 + 虚拟化 ui.List、状态胶囊、多错误 HoverCard、右键菜单
    ├── status_bar.go     # 底部统计与状态文案栏
    └── gui_test.go       # 基于 Viva app.Driver 的无头 UI 测试
```

### 2.1 `service/` 层职责（去 Wails 化）
`service.FileService` 剥离全部 Wails 依赖，通过纯 Go 方法向 `gui` 提供业务能力：
- `LoadConfig() *AppConfig` / `SaveConfig(config *AppConfig) error`：读写工作目录 `.excelparser.json`，加载时同步回填 `core.GFlags`
- `GetXlsxList(path string) ([]XlsxListItem, error)`：重置 `core.Walked = false`，执行 `core.WalkPath()` 并返回排序后的列表及 `NeedParse` 状态
- `GetTranslationList(i18nPath string) ([]string, error)`：扫描翻译路径下的子目录名
- `SetExportFlag(flagType ExportFlagType, val bool)` / `SetExportFormat(target string, formats []string)` / `SetOutputPath(path string)` / `SetI18nPath(path string)` / `SetI18nLang(lang string)`：显式同步 `core.GFlags`
- `OpenFile(path string) error` / `OpenFileDirectory(path string) error`：跨平台打开文件或在文件管理器中选中文件（Windows 下继续使用 `HideWindow: true` 避免闪黑框）
- `StartExport(files []string, onProgress func(ExportProgressEvent)) error`：驱动 `core.Run` 并以递增 `Seq` 回调 `clear` / `start` / `finish` 进度事件

---

## 3. UI 视觉样式与组件映射

### 3.1 窗口与主题
- **窗口属性**：`app.WindowTitled`，标题 `"Excel 配置解析器"`，尺寸与最小尺寸均为 `1024 × 768`，清屏底色 `#F2F2F7`，设置 `Config.Icon` 为解码后的 `assets/appicon.png`。
- **配色与尺寸 Token**（基于 `gfx.LightTheme()` 定制，与原 `ExcelParserView.vue` 一致）：
  - 主色 Primary：`#007AFF`（Hover `#0066DD`，Pressed `#005EC5`，Focus Ring `rgba(0,122,255,0.18)`）
  - 背景与表面：窗口背景 `#F2F2F7`，主面板 `#FFFFFF`，次级栏 `#F8F8FA`，主边框 `#E5E5EA`，深边框 `#D1D1D6`
  - 文本：主文字 `#1C1C1E`，次文字 `#3C3C3E`，弱提示 `#6E6E73`，表格文件名 `#2558A0`（等宽字体）
  - 圆角：控件圆角 `8px`（`RadiusControl = 8`），状态胶囊全圆角（`gfx.RadiusFull`）
  - 状态胶囊样式：
    - `ready`（就绪 / 成功）：背景 `rgba(52,199,89,0.12)`，文字 `#1A7A32`
    - `exporting`（导出中）：背景 `rgba(0,122,255,0.10)`，文字 `#007AFF`
    - `pending`（跳过）：背景 `rgba(255,149,0,0.10)`，文字 `#8A5200`
    - `error`（失败 / N 个错误）：背景 `rgba(255,59,48,0.12)`，文字 `#B2261E`
    - `idle`（`—`）：透明背景，文字 `#6E6E73`

### 3.2 四段式纵向布局（`ui.Column().Fill()`）
1. **顶部配置区（`config_section.go`）**：
   - 白底 `#FFFFFF`，底部 1px `#E5E5EA` 边框，内边距 `12px 18px 11px`，三列以竖向 1px `#E5E5EA` 分隔线隔开。
   - **左栏（490px）**：3 组 `PathGroup`（`配置路径`、`输出路径`、`翻译路径`），每组为 `56px 右对齐标签 + Grow(1) 等宽 ui.TextField + 浏览 Outline 按钮`。点击「浏览」调用 `app.OpenDirectory`；选择或编辑配置路径触发加载文件列表，选择或编辑翻译路径触发加载语言列表。
   - **中栏（`Grow(1)`，min 320px）**：
     - `服务器格式`：`ui/multiselect`（选项：`lua`、`json`、`csharp`）
     - `客户端格式`：`ui/multiselect`（选项：`lua`、`json`、`csharp`）
     - `目标语言`：`ui/autocomplete` + `ui.TextField`（支持从翻译目录筛选选择、支持直接输入新语言标签、带一键清空按钮）
   - **右栏（操作列）**：纵向排列主按钮 `开始生成`（Primary `#007AFF`）与次按钮 `刷新列表`（Outline 白底灰框）。
   - 导出期间（`isExporting == true`），配置区全部输入、选择器与按钮统一置为禁用态。

2. **选项栏（`options_bar.go`）**：
   - 浅灰底 `#F8F8FA`，底部 1px `#E5E5EA` 边框，内边距 `6px 18px`。
   - 依次为：`全选` `ui.Checkbox`（支持 `.Mixed(indeterminate)` 半选态，空列表或导出中禁用）、竖向 13px `#D1D1D6` 分隔线、`强制导出`、`紧凑输出`、`JSON 美化`。
   - 保持原互斥行为：勾选 `紧凑输出` 时自动取消 `JSON 美化`，勾选 `JSON 美化` 时自动取消 `紧凑输出`，并立即同步 `core.GFlags`。

3. **文件列表（`file_table.go`）**：
   - 占满中间剩余高度（`Grow(1)`）。
   - 5 列统一宽度定义：选择框 `40px`、文件名 `Grow(2)`（min 180px）、文件状态 `110px` 居中、导出状态 `110px` 居中、详情 `Grow(1)` 居中（min 120px）。
   - **表头行**：固定在顶部，白底 `#FFFFFF`，底边框 `#E5E5EA`，加粗小字号 `#3C3C3E`。
   - **虚拟化数据区**：使用 `ui.List` 仅声明当前可见行，奇数行叠加淡灰底纹 `rgba(0,0,0,0.018)`：
     - 第 1 列：行级 `ui.Checkbox`（导出中禁用）
     - 第 2 列：等宽 `#2558A0` 文件名，开启 `.Ellipsis().EllipsisTooltip(true)`
     - 第 3 列：文件状态胶囊（`就绪` 绿胶囊 / `—`）
     - 第 4 列：导出状态胶囊（`导出中` 蓝 / `成功` 绿 / `跳过` 橙 / `失败` 红 / `—`）
     - 第 5 列：详情胶囊 —— 导出未完成显示 `—`；单条结果按状态显示对应颜色胶囊；若 `len(ExportErrors) > 1` 则显示红色 `N 个错误` 胶囊，并挂载 `ui/hovercard`（悬停展示「错误详情：」与编号列表，内容放在 `ui.TextSelectionArea` 内便于复制）。
   - **行右键菜单**：非导出状态为每行挂载 `ui.ContextMenu`，包含「打开文件」与「打开文件所在目录」，调用 `service` 对应方法并通过 Toast 反馈。

4. **底部状态栏（`status_bar.go`）**：
   - 白底 `#FFFFFF`，顶边框 `#E5E5EA`，内边距 `5px 18px`。
   - 依次展示：`文件数量 N` | `有变化 N` | `已勾选 N` | `状态文案`（导出中状态文案显示为 `#007AFF` 加粗）。

5. **全局轻提示**：
   - 模型持有 `ui.Toaster`，页面末尾调用 `ui.Toasts(&m.toaster)`，替代原 Naive UI `useMessage()`。

---

## 4. 数据流、线程模型与错误处理

### 4.1 线程安全与零空闲开销
- 遵循 Viva 窗口线程模型：页面状态（`Model` 全部字段、`[]FileRow`、控件状态、`ui.Toaster`）仅在窗口线程读写；窗口空闲时不启动任何轮询协程或常驻 ticker。
- **后台导出调度**：
  1. 点击「开始生成」执行 4 项校验（配置路径非空、输出路径非空、至少选择一种导出格式、至少勾选一个文件），不满足则弹 `ToastWarning`。
  2. 校验通过后在窗口线程将 `isExporting = true`、`statusText = "导出中..."`，初始化选中行状态为 `start`、未选中行重置为空，并复制选中文件路径切片快照。
  3. 启动单次 goroutine 执行 `service.StartExport(selectedFiles, onProgress)`；每个事件通过 `app.Delivery.Post` 投递到窗口线程，按文件路径合并 `start` + `finish` 并依 `Seq` 顺序更新对应行。
  4. 导出结束后通过 `app.Delivery.Post` 恢复 `isExporting = false`，更新 `statusText`（「导出完毕」或「导出失败」）并弹出结果 Toast。
- **配置防抖持久化**：路径、格式或语言发生变更时，通过一次性 `time.AfterFunc(300*time.Millisecond, ...)` 写入 `.excelparser.json`（传入当前配置值快照，避免后台协程读取 UI 状态；多次变更重置计时器；退出前若存在待保存配置则直接落盘）。

### 4.2 依赖注入（便于无头测试）
`gui.Model` 通过精简接口（`Backend`）访问 `service` 能力和原生目录选择器（默认绑定 `app.OpenDirectory` 与真实 `service.FileService`），使单元测试和 `app.Driver` 无头 UI 测试可以无缝注入内存 mock，无需依赖真实文件系统或弹出系统目录框。

### 4.3 错误处理
- `app.OpenDirectory` 返回 `app.ErrCanceled`：静默忽略，不弹出错误提示。
- 目录加载失败 / 导出名冲突：保留原界面可用，通过 `ui.Toaster` 提示 `ToastError`。
- 打开文件 / 打开目录失败：通过 `ui.Toaster` 提示 `ToastError`。
- 导出返回错误：恢复按钮可点态，状态栏置为「导出失败」并弹出 `ToastError`。

---

## 5. 测试与验证计划

1. **`service` 单元测试**（`go test ./service/... -count=1`）：
   - `.excelparser.json` 读写与 `core.GFlags` 同步
   - `GetXlsxList` 扫描与排序、`GetTranslationList` 目录扫描
   - `StartExport` 事件回调（`clear` / `start` / `finish`）与真实 `xlsx/` 样例导出验证
2. **`gui` 无头 UI 测试**（`go test ./gui/... -count=1`，基于 Viva `app.Driver`）：
   - 初始页面渲染与布局检查（验证控件可定位、状态栏初始计数正确）
   - 路径刷新与文件列表加载、勾选计数联动
   - 全选复选框三态切换（全选 / 半选 / 全不选）
   - `紧凑输出` 与 `JSON 美化` 互斥切换
   - 缺少必填项点击「开始生成」弹出对应警告 Toast
   - 模拟后台导出过程：导出中控件禁用、`start` → `finish`（成功 / 跳过 / 单错 / 多错）胶囊展示、多错误 `N 个错误` 悬浮卡片展示、导出完毕状态栏更新
   - 行右键菜单项展示与操作触发
3. **静态检查与双模式构建验证**：
   - `gofmt -l .`、`go vet ./...`、`go test ./... -count=1`
   - GUI 构建：`go build -ldflags "-w -s -H windowsgui" -o bin/excelparser.exe .`
   - CLI 构建：`go build -tags cli -o bin/excelparser_cli.exe .`
   - 输出实测产物体积，并如实说明已验证项（单测、无头 Driver、构建）与需用户实机确认项（实体窗口高 DPI/IME/D3D11 观感）。
