# ExcelParser Viva 桌面端迁移实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 `viva` 分支上使用 `github.com/vivaui/viva v0.7.1` 完全替换原有 Wails v3 + Vue 3 桌面端，还原现有浅色 Apple 风格 UI 与全部交互功能，同时保留 `core/` 解析核心与 `main_cli.go` CLI 模式。

**Architecture:** 移除 Wails 依赖及 `frontend/`、`build/` 等 Wails 产物，将 `service/` 改造为纯 Go 业务层（保留 `.excelparser.json` 兼容），新增 `assets/` 嵌入窗口图标与 `gui/` 模块化 Viva 声明式界面（`theme`、`model`、`config_section`、`options_bar`、`file_table`、`status_bar`、`app`），通过 `app.Delivery` 将后台导出进度安全推送至窗口线程，并使用 `app.Driver` 编写全量无头 UI 测试。

**Tech Stack:** Go 1.26.2、`github.com/vivaui/viva v0.7.1`（`app`, `base`, `gfx`, `ui`, `ui/desktop`, `ui/multiselect`, `ui/autocomplete`, `ui/hovercard`）、`excelparser/core`。

---

## 文件变更清单

- **删除**：`frontend/`、`Taskfile.yml`、`build/`（先将 `build/appicon.png` 复制到 `assets/appicon.png`）、`service/fileservice.go`
- **新增**：
  - `assets/appicon.png`、`assets/embed.go`
  - `service/service.go`、`service/service_test.go`
  - `gui/theme.go`、`gui/model.go`、`gui/config_section.go`、`gui/options_bar.go`、`gui/file_table.go`、`gui/status_bar.go`、`gui/app.go`、`gui/gui_test.go`
- **修改**：
  - `go.mod`、`go.sum`
  - `main.go`
  - `build.cmd`
  - `CLAUDE.md`

---

### Task 1: 清理 Wails 产物、迁入应用图标并更新依赖

**Files:**
- Create: `assets/appicon.png`（复制自 `build/appicon.png`）
- Create: `assets/embed.go`
- Delete: `frontend/`、`Taskfile.yml`、`build/`
- Modify: `go.mod`、`main.go`（先改为占位以便 `go mod tidy` 顺利解析 `viva` 依赖）

- [ ] **Step 1: 创建 `assets/` 目录并复制图标，编写 `assets/embed.go`**

执行命令复制图标：
```powershell
New-Item -ItemType Directory -Force -Path assets
Copy-Item build/appicon.png assets/appicon.png
```

创建 `assets/embed.go`：
```go
package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	_ "image/png"

	"github.com/vivaui/viva/app"
)

//go:embed appicon.png
var appIconPNG []byte

// WindowIcon decodes the embedded PNG into a square RGBA app.WindowIcon.
// Returns a zero WindowIcon if decoding fails or the image is non-square.
func WindowIcon() app.WindowIcon {
	img, _, err := image.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		return app.WindowIcon{}
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || w != h {
		return app.WindowIcon{}
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return app.WindowIcon{
		Size: w,
		RGBA: rgba.Pix,
	}
}
```

- [ ] **Step 2: 删除 Wails 相关目录与文件**

```powershell
git rm -r -f frontend build Taskfile.yml
```

- [ ] **Step 3: 更新 `go.mod` 与 `service/fileservice.go` 暂清，拉取 `github.com/vivaui/viva@v0.7.1`**

更新 `go.mod` 将 `go 1.25` 改为 `go 1.26.0`，移除 `github.com/wailsapp/wails/v3`，添加 `github.com/vivaui/viva v0.7.1`。
暂将 `main.go` 改为占位（导入 `assets`）：
```go
//go:build !cli

package main

import (
	_ "excelparser/assets"
	"log"
)

func main() {
	log.Println("initializing viva gui")
}
```
删除 `service/fileservice.go`（将在 Task 2 替换为纯 Go 的 `service/service.go`）。

执行：
```powershell
go mod tidy
```
Expected: `go.mod` 和 `go.sum` 干净解析 `github.com/vivaui/viva v0.7.1`，不再包含 `wails`。

- [ ] **Step 4: 验证 CLI 构建与 `assets` 编译**

Run: `go build -tags cli -o bin/excelparser_cli.exe .` 和 `go test ./assets/... ./core/...`
Expected: PASS，无错误。

- [ ] **Step 5: 提交 Task 1**

```powershell
git add -A
git commit -m "chore: remove Wails/Vue frontend and switch dependency to vivaui/viva"
```

---

### Task 2: 实现纯 Go `service/` 业务层与单元测试

**Files:**
- Create: `service/service.go`
- Create: `service/service_test.go`

- [ ] **Step 1: 先编写 `service/service_test.go`（TDD）**

测试覆盖：
1. `LoadConfig` / `SaveConfig` 读写 `.excelparser.json` 且同步 `core.GFlags`
2. `GetXlsxList` 扫描 `../xlsx` 目录并返回排序结果与 `NeedParse`
3. `GetTranslationList` 扫描临时翻译目录子文件夹
4. `SetExportFlag` / `SetExportFormat` / `SetOutputPath` / `SetI18nPath` / `SetI18nLang` 同步 `core.GFlags`
5. `StartExport` 在真实 `xlsx` 样本上触发 `clear` → `start` → `finish` 回调且 `Seq` 严格递增

```go
package service

import (
	"excelparser/core"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadConfig(t *testing.T) {
	tmp := t.TempDir()
	svc := NewFileService(filepath.Join(tmp, ".excelparser.json"))

	want := &AppConfig{
		ConfigPath: filepath.Join(tmp, "xlsx"),
		OutputPath: filepath.Join(tmp, "out"),
		I18nPath:   filepath.Join(tmp, "i18n"),
		I18nLang:   "en_US",
		ServerFmts: []string{"lua", "json"},
		ClientFmts: []string{"csharp"},
	}
	if err := svc.SaveConfig(want); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	got := svc.LoadConfig()
	if got.ConfigPath != want.ConfigPath || got.OutputPath != want.OutputPath || got.I18nLang != want.I18nLang {
		t.Fatalf("LoadConfig mismatch: got %+v, want %+v", got, want)
	}
	if core.GFlags.Output != want.OutputPath || len(core.GFlags.Server) != 2 || core.GFlags.Client[0] != "csharp" {
		t.Fatalf("core.GFlags not synced: %+v", core.GFlags)
	}
}

func TestGetTranslationList(t *testing.T) {
	tmp := t.TempDir()
	if err := os.Mkdir(filepath.Join(tmp, "en_US"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(tmp, "zh_CN"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "readme.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewFileService(filepath.Join(tmp, ".excelparser.json"))
	langs, err := svc.GetTranslationList(tmp)
	if err != nil {
		t.Fatalf("GetTranslationList failed: %v", err)
	}
	if len(langs) != 2 || langs[0] != "en_US" || langs[1] != "zh_CN" {
		t.Fatalf("unexpected langs: %v", langs)
	}
}

func TestSetFlagsAndFormats(t *testing.T) {
	svc := NewFileService("")
	svc.SetExportFlag(FlagCompact, true)
	svc.SetExportFlag(FlagPretty, false)
	svc.SetExportFlag(FlagForce, true)
	svc.SetExportFormat("server", []string{"lua"})
	svc.SetExportFormat("client", []string{"json"})
	svc.SetI18nLang("ja_JP")

	if !core.GFlags.Compact || core.GFlags.Pretty || !core.GFlags.Force {
		t.Fatalf("unexpected flags: %+v", core.GFlags)
	}
	if len(core.GFlags.Server) != 1 || core.GFlags.Server[0] != "lua" {
		t.Fatalf("unexpected server formats: %v", core.GFlags.Server)
	}
	if len(core.GFlags.Client) != 1 || core.GFlags.Client[0] != "json" {
		t.Fatalf("unexpected client formats: %v", core.GFlags.Client)
	}
	if core.GFlags.I18nLang != "ja_JP" {
		t.Fatalf("unexpected lang: %q", core.GFlags.I18nLang)
	}
}

func TestGetXlsxListAndStartExport(t *testing.T) {
	xlsxDir, err := filepath.Abs("../xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(xlsxDir); err != nil {
		t.Skip("sample xlsx dir not present")
	}

	tmp := t.TempDir()
	origCache := core.ExportYaml
	core.ExportYaml = filepath.Join(tmp, ".excelparser.cache")
	t.Cleanup(func() { core.ExportYaml = origCache })

	svc := NewFileService(filepath.Join(tmp, ".excelparser.json"))
	items, err := svc.GetXlsxList(xlsxDir)
	if err != nil {
		t.Fatalf("GetXlsxList failed: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected sample xlsx items")
	}

	svc.SetOutputPath(filepath.Join(tmp, "out"))
	svc.SetExportFormat("server", []string{"lua"})
	svc.SetExportFormat("client", nil)
	svc.SetExportFlag(FlagForce, true)
	svc.SetI18nLang("")

	var events []ExportProgressEvent
	err = svc.StartExport([]string{items[0].Path}, func(ev ExportProgressEvent) {
		events = append(events, ev)
	})
	if err != nil {
		t.Fatalf("StartExport failed: %v", err)
	}
	if len(events) < 3 {
		t.Fatalf("expected at least 3 events (clear, start, finish), got %d", len(events))
	}
	if events[0].Stage != "clear" {
		t.Fatalf("first event should be clear, got %q", events[0].Stage)
	}
	var lastSeq int64
	for _, ev := range events {
		if ev.Seq <= lastSeq {
			t.Fatalf("event seq not strictly increasing: %+v", events)
		}
		lastSeq = ev.Seq
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./service/... -v`
Expected: FAIL（`service.go` 尚未实现）。

- [ ] **Step 3: 实现 `service/service.go`**

```go
package service

import (
	"encoding/json"
	"excelparser/core"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"syscall"
)

const DefaultConfigFileName = ".excelparser.json"

type ExportFlagType int32

const (
	FlagCompact ExportFlagType = 1
	FlagPretty  ExportFlagType = 2
	FlagForce   ExportFlagType = 3
)

// AppConfig mirrors the existing .excelparser.json schema for full compatibility.
type AppConfig struct {
	ConfigPath string   `json:"config_path"`
	OutputPath string   `json:"output_path"`
	I18nPath   string   `json:"i18n_path"`
	I18nLang   string   `json:"i18n_lang"`
	ServerFmts []string `json:"server_fmts"`
	ClientFmts []string `json:"client_fmts"`
}

type XlsxListItem struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	NeedParse bool   `json:"need_parse"`
}

type ExportProgressEvent struct {
	Stage    string   `json:"stage"`    // clear, start, finish
	Name     string   `json:"name"`
	Path     string   `json:"path"`
	Messages []string `json:"messages"`
	Result   int      `json:"result"`
	Seq      int64    `json:"seq"`
}

type FileService struct {
	configPath string
}

func NewFileService(configPath string) *FileService {
	if configPath == "" {
		configPath = DefaultConfigFileName
	}
	return &FileService{configPath: configPath}
}

func (f *FileService) LoadConfig() *AppConfig {
	config := &AppConfig{}
	if data, err := os.ReadFile(f.configPath); err == nil {
		_ = json.Unmarshal(data, config)
		core.GFlags.Path = config.ConfigPath
		core.GFlags.Output = config.OutputPath
		core.GFlags.I18nPath = config.I18nPath
		core.GFlags.I18nLang = config.I18nLang
		core.GFlags.Server = slices.Clone(config.ServerFmts)
		core.GFlags.Client = slices.Clone(config.ClientFmts)
	}
	return config
}

func (f *FileService) SaveConfig(config *AppConfig) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(f.configPath, data, 0o644)
}

func (f *FileService) GetXlsxList(path string) ([]XlsxListItem, error) {
	if len(path) > 0 {
		core.Walked = false
		core.GFlags.Path = path
		if err := core.WalkPath(); err != nil {
			return nil, err
		}
	}

	items := make([]XlsxListItem, 0, len(core.XlsxList))
	for _, x := range core.XlsxList {
		items = append(items, XlsxListItem{
			Name:      x.Name,
			Path:      x.PathName,
			NeedParse: len(x.GetNeedParse()) > 0,
		})
	}
	return items, nil
}

func (f *FileService) GetTranslationList(i18nPath string) ([]string, error) {
	if i18nPath == "" {
		i18nPath = core.GFlags.I18nPath
	}
	if i18nPath == "" {
		return nil, fmt.Errorf("i18n路径未设置")
	}
	entries, err := os.ReadDir(i18nPath)
	if err != nil {
		return nil, err
	}
	langs := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			langs = append(langs, entry.Name())
		}
	}
	slices.Sort(langs)
	return langs, nil
}

func (f *FileService) SetOutputPath(path string) { core.GFlags.Output = path }
func (f *FileService) SetI18nPath(path string)   { core.GFlags.I18nPath = path }
func (f *FileService) SetI18nLang(lang string)   { core.GFlags.I18nLang = lang }

func (f *FileService) SetExportFlag(flagType ExportFlagType, flagVal bool) {
	switch flagType {
	case FlagCompact:
		core.GFlags.Compact = flagVal
	case FlagPretty:
		core.GFlags.Pretty = flagVal
	case FlagForce:
		core.GFlags.Force = flagVal
	}
}

func (f *FileService) SetExportFormat(target string, formats []string) {
	cloned := slices.Clone(formats)
	switch target {
	case "server":
		core.GFlags.Server = cloned
	case "client":
		core.GFlags.Client = cloned
	}
}

func (f *FileService) OpenFile(path string) error {
	absPath, stat, err := validatePath(path)
	if err != nil {
		return err
	}
	if stat.IsDir() {
		return fmt.Errorf("目标不是文件: %s", absPath)
	}
	cmd, err := buildOpenFileCmd(absPath)
	if err != nil {
		return err
	}
	return cmd.Start()
}

func (f *FileService) OpenFileDirectory(path string) error {
	absPath, stat, err := validatePath(path)
	if err != nil {
		return err
	}
	cmd, err := buildOpenDirectoryCmd(absPath, stat.IsDir())
	if err != nil {
		return err
	}
	return cmd.Start()
}

func (f *FileService) StartExport(files []string, onProgress func(ExportProgressEvent)) error {
	core.GFlags.Files = slices.Clone(files)

	var eventSeq atomic.Int64
	emit := func(payload ExportProgressEvent) {
		if onProgress == nil {
			return
		}
		payload.Seq = eventSeq.Add(1)
		onProgress(payload)
	}

	emit(ExportProgressEvent{Stage: "clear"})
	return core.Run(&core.ParseHandler{
		OnEvent: func(event *core.ParseEvent) {
			if event == nil || event.Xlsx == nil {
				return
			}
			switch event.Status {
			case "start":
				emit(ExportProgressEvent{
					Stage:    "start",
					Name:     event.Xlsx.Name,
					Path:     event.Xlsx.PathName,
					Result:   -1,
					Messages: []string{""},
				})
			case "finish":
				emit(ExportProgressEvent{
					Stage:    "finish",
					Name:     event.Xlsx.Name,
					Path:     event.Xlsx.PathName,
					Result:   event.Xlsx.Result,
					Messages: slices.Clone(event.Xlsx.Errors),
				})
			}
		},
	})
}

func validatePath(path string) (string, os.FileInfo, error) {
	if len(path) == 0 {
		return "", nil, fmt.Errorf("路径不能为空")
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", nil, err
	}
	stat, err := os.Stat(absPath)
	if err != nil {
		return "", nil, err
	}
	return absPath, stat, nil
}

func buildOpenFileCmd(path string) (*exec.Cmd, error) {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/C", "start", "", path)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd, nil
	case "darwin":
		return exec.Command("open", path), nil
	default:
		return exec.Command("xdg-open", path), nil
	}
}

func buildOpenDirectoryCmd(path string, isDir bool) (*exec.Cmd, error) {
	dirPath := path
	if !isDir {
		dirPath = filepath.Dir(path)
	}
	switch runtime.GOOS {
	case "windows":
		if isDir {
			return exec.Command("explorer", dirPath), nil
		}
		return exec.Command("explorer", "/select,"+path), nil
	case "darwin":
		if isDir {
			return exec.Command("open", dirPath), nil
		}
		return exec.Command("open", "-R", path), nil
	default:
		return exec.Command("xdg-open", dirPath), nil
	}
}
```

注意：`buildOpenFileCmd` 中 Windows 的 `syscall.SysProcAttr{HideWindow: true}` 在非 Windows 平台需要独立 build tag 文件（如 `service/open_windows.go` 与 `service/open_other.go`）才能保持跨平台编译干净！实现时拆出 `open_windows.go` 和 `open_other.go` 两个极简文件。

- [ ] **Step 4: 运行测试确认全部通过**

Run: `go test ./service/... -v -count=1`
Expected: PASS。

- [ ] **Step 5: 提交 Task 2**

```powershell
git add service/
git commit -m "refactor(service): decouple FileService from Wails and add unit tests"
```

---

### Task 3: 实现 `gui/theme.go` 与 `gui/model.go`（核心状态与异步调度）

**Files:**
- Create: `gui/theme.go`
- Create: `gui/model.go`

- [ ] **Step 1: 创建 `gui/theme.go`**

定义还原原 Vue/Naive-UI 浅色风格的 `AppTheme()`、状态胶囊配色常量（`chipReadyBg`/`chipReadyFg`、`chipExportingBg`/`chipExportingFg`、`chipPendingBg`/`chipPendingFg`、`chipErrorBg`/`chipErrorFg`、`chipIdleFg`）、表面/边框/文字颜色常量以及 `iconClear` 矢量图标。

- [ ] **Step 2: 创建 `gui/model.go`**

包含：
- `Backend` 接口（封装 `LoadConfig`、`SaveConfig`、`GetXlsxList`、`GetTranslationList`、`SetExportFlag`、`SetExportFormat`、`SetOutputPath`、`SetI18nPath`、`SetI18nLang`、`OpenFile`、`OpenFileDirectory`、`StartExport`、`PickDirectory`）与默认真实实现 `realBackend`
- `FileRow` 结构体：`Key`, `Selected`, `Filename`, `Filepath`, `NeedParse`, `ExportStage`, `ExportResult`, `ExportErrors`
- `Model` 结构体：
  - 路径字符串与对应变更追踪（检测输入变化后触发重扫与防抖保存）
  - `serverState` / `serverPicker`、`clientState` / `clientPicker`（`ui/multiselect`）+ `gfx.Tree` 作用域
  - `langField`（`ui.Field`）+ `langAuto`（`*autocomplete.Autocomplete`）+ `langOptions`
  - 选项开关：`forceExport`, `compactOutput`, `prettyOutput`
  - 文件列表：`files []FileRow`、`list ui.ListState`、`pendingEvents map[string]fileEventPair`
  - 状态与提示：`isExporting`, `statusText`, `toaster ui.Toaster`, `delivery *app.Delivery`
  - 防抖保存：`saveMu sync.Mutex`、`saveTimer *time.Timer`、`saveDelay time.Duration`（默认 300ms）
- 方法：
  - `NewModel(backend Backend, delivery *app.Delivery) *Model`
  - `LoadInitial()`
  - `LoadXlsxList(path string, preserveSelection bool)`
  - `LoadLangOptions()`
  - `ReloadFiles()`
  - `BrowsePath(pathType int, title string)`（若返回 `app.ErrCanceled` 静默忽略）
  - `StartGenerate()`（4 项校验 + 后台 goroutine + `delivery.Post` 进度投递与结束收尾）
  - `ApplyProgressEvent(ev service.ExportProgressEvent)`（按路径缓存 `start` + `finish` 并按 `Seq` 顺序刷新）
  - `ScheduleSaveConfig()` & `FlushConfig()`
  - 统计方法：`TotalCount()`, `ChangedCount()`, `SelectedCount()`, `SelectAllChecked()`, `SelectAllIndeterminate()`, `SetSelectAll(bool)`

- [ ] **Step 3: 检查编译**

Run: `go vet ./gui/...`（或在 Task 4 补齐页面视图后统一编译）

---

### Task 4: 实现 Viva 页面组件与入口（`config_section`, `options_bar`, `file_table`, `status_bar`, `app`, `main.go`）

**Files:**
- Create: `gui/config_section.go`
- Create: `gui/options_bar.go`
- Create: `gui/file_table.go`
- Create: `gui/status_bar.go`
- Create: `gui/app.go`
- Modify: `main.go`

- [ ] **Step 1: 创建 `gui/config_section.go`**

实现三栏配置区：
- 左栏 `Width(490)`：3 组 `renderPathGroup`（56px 右对齐标签 + `ui.TextField` 等宽 `Grow(1)` + `浏览` Outline 按钮），文本编辑后自动同步 `core.GFlags` 与防抖保存（配置路径变化自动重扫列表，翻译路径变化自动重扫语言列表）。
- 竖向 1px `#E5E5EA` 分隔条。
- 中栏 `Grow(1)` `MinWidth(320)`：
  - `服务器格式`：`m.serverPicker.View(...)`（选项 `lua`, `json`, `csharp`），检测已选切片变化同步 `SetExportFormat("server", ...)` 与防抖保存。
  - `客户端格式`：`m.clientPicker.View(...)`，同理同步 `client`。
  - `目标语言`：`m.langAuto.View(&m.langField, "目标语言", "选择或输入语言", autocomplete.Spec{Options: m.langOptions})` + 当非空时附带 `.Action(iconClear, "清除目标语言")` 一键清空；检测文本变化后 `ensureLangOption` 并同步 `SetI18nLang` 与防抖保存。
- 竖向分隔条。
- 右栏操作区：`开始生成`（Primary）+ `刷新列表`（Outline），导出期间统一 `.Disabled(disabled)`。

- [ ] **Step 2: 创建 `gui/options_bar.go`**

实现选项栏（背景 `#F8F8FA`，底部 1px 边框）：
- `全选` `ui.Checkbox(&selectAll, "全选").Mixed(indeterminate).Disabled(disabled || len(m.files) == 0)`，变化时调用 `m.SetSelectAll(selectAll)`
- 竖向 13px `#D1D1D6` 分隔条
- `强制导出`、`紧凑输出`、`JSON 美化` 三个 `ui.Checkbox`（导出期间禁用），处理 `紧凑输出` 与 `JSON 美化` 的互斥逻辑并同步 `service.SetExportFlag`。

- [ ] **Step 3: 创建 `gui/file_table.go`**

实现固定表头 + 虚拟化 `ui.List` 表格：
- 统一列宽常量：选择列 `40`、文件状态 `110`、导出状态 `110`、文件名 `Grow(2).MinWidth(180)`、详情 `Grow(1).MinWidth(120)`。
- 表头行：白底 `#FFFFFF`，底边框 `#E5E5EA`，10.5px 加粗 `#3C3C3E`。
- 每一行：
  - 奇数行底色 `rgba(0,0,0,0.018)`，底边框 1px `#E5E5EA`，鼠标悬停微高亮
  - 第 1 列：`ui.Checkbox(&row.Selected, "选择 "+row.Filename).Disabled(m.isExporting)`（注意在 `ui.List` 行内保持 key 稳定）
  - 第 2 列：`ui.Text(row.Filename).Mono().FontSize(11.5).Color(colorFilename).Ellipsis().EllipsisTooltip(true)`
  - 第 3 列：状态胶囊 `就绪`（`chipReady`）或 `—`（`chipIdle`）
  - 第 4 列：状态胶囊 `导出中` / `成功` / `跳过` / `失败` / `—`
  - 第 5 列：详情胶囊；若 `len(row.ExportErrors) > 1` 渲染红色 `N 个错误` 胶囊并绑定 `hovercard.View`，悬停展示编号错误列表（包裹在 `ui.TextSelectionArea` 中支持选中复制）
  - 非导出态挂载 `ui.ContextMenu(r.Element, ...)`：「打开文件」/「打开文件所在目录」，调用 `m.openFile` / `m.openFileDir`。

- [ ] **Step 4: 创建 `gui/status_bar.go`**

实现底部状态栏（白底 `#FFFFFF`，顶部 1px `#E5E5EA` 边框）：
- 依次展示 `文件数量 N` | `有变化 N` | `已勾选 N` | `m.statusText`（`m.isExporting` 时蓝色加粗）。

- [ ] **Step 5: 创建 `gui/app.go` 与更新 `main.go`**

`gui/app.go`：
- `NewAppConfig(m *Model, delivery *app.Delivery) app.Config`（复用在真实桌面运行与 `app.Driver` 无头测试）
- `Run() error`：锁定主线程 `runtime.LockOSThread()`，创建 `app.Delivery`、真实 `service.FileService`、`Model`，加载初始配置并运行 `app.RunCanvas(..., &canvas)`，退出前 `FlushConfig()`。

`main.go`：
```go
//go:build !cli

package main

import (
	"excelparser/gui"
	"log"
)

func main() {
	if err := gui.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 6: 验证编译通过并提交 Task 3 & Task 4**

Run: `go vet ./...` 和 `go build -o bin/excelparser.exe .`
Expected: PASS，无编译/静态检查错误。

```powershell
git add gui/ main.go
git commit -m "feat(gui): implement Viva desktop GUI matching existing ExcelParser style"
```

---

### Task 5: 编写基于 Viva `app.Driver` 的全面无头 UI 测试

**Files:**
- Create: `gui/gui_test.go`

- [ ] **Step 1: 编写 `gui/gui_test.go` 覆盖全部核心交互**

构造内存 `mockBackend`（支持自定义文件列表、翻译列表、可控导出事件序列与目录选择返回值），通过 `app.NewDriver(NewAppConfig(m, &delivery), nil)` 验证：
1. `TestInitialRenderAndStats`：启动加载配置后，状态栏正确显示文件数量、有变化数、已勾选数与「就绪」状态，且核心控件均可定位。
2. `TestSelectAllThreeStates`：全选 ↔ 取消单行变半选 ↔ 全不选 ↔ 再次全选联动正确。
3. `TestCompactAndPrettyMutualExclusion`：勾选「紧凑输出」后勾选「JSON 美化」自动取消前者，反之亦然，且同步 `SetExportFlag`。
4. `TestValidateExportShowsWarningToast`：缺少路径/格式/勾选文件时点击「开始生成」弹出相应警告 Toast 且不启动导出。
5. `TestExportProgressAndMultiErrorStatus`：模拟导出推送 `clear` / `start` / `finish`（成功、跳过、单错误、多错误），验证导出中控件禁用、完成后状态胶囊文字（「成功」「跳过」「失败」「2 个错误」）与状态栏「导出完毕」。
6. `TestBrowseDirectoryCanceledIsSilent`：目录选择器返回 `app.ErrCanceled` 时不产生错误提示且不覆盖原路径。
7. `TestReloadPreservesSelection`：取消勾选某行后点击「刷新列表」，刷新后仍保留该行的未勾选状态并弹出成功提示。

- [ ] **Step 2: 运行全量测试与格式化检查**

Run: `gofmt -w .`；`go vet ./...`；`go test ./... -v -count=1`
Expected: 全部测试 PASS。

- [ ] **Step 3: 提交 Task 5**

```powershell
git add gui/gui_test.go
git commit -m "test(gui): add headless Viva Driver UI tests"
```

---

### Task 6: 更新构建脚本、文档并执行最终双模式构建验证

**Files:**
- Modify: `build.cmd`
- Modify: `CLAUDE.md`

- [ ] **Step 1: 更新 `build.cmd`**

移除 `wails3` 检查与调用，改为纯 Go 编译：
- GUI：`go build -trimpath -ldflags "-w -s -H windowsgui" -o %OUTPUT_DIR%\%OUTPUT_EXE% .`
- CLI：`go build -tags cli -trimpath -ldflags "-w -s" -o %OUTPUT_DIR%\%OUTPUT_CLI% .`
- 保留可选 UPX 压缩和产物大小展示。

- [ ] **Step 2: 更新 `CLAUDE.md` 中过时的 Wails 章节为 Viva 架构说明**

同步更新依赖工具、常用命令、核心架构、目录说明（`gui/`、`service/`、`assets/`）。

- [ ] **Step 3: 运行全量验证**

```powershell
gofmt -l .
go vet ./...
go test ./... -count=1
go build -trimpath -ldflags "-w -s -H windowsgui" -o bin/excelparser.exe .
go build -tags cli -trimpath -ldflags "-w -s" -o bin/excelparser_cli.exe .
Get-Item bin/excelparser.exe, bin/excelparser_cli.exe | Select-Object Name, Length
```
Expected:
- `gofmt -l .` 无输出
- `go vet ./...` 退出码 0
- `go test ./... -count=1` 全部 PASS
- 两个二进制文件均成功生成，记录并汇报实测体积。

- [ ] **Step 4: 提交 Task 6**

```powershell
git add build.cmd CLAUDE.md
git commit -m "docs: update build script and CLAUDE.md for Viva desktop GUI"
```
