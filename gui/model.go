package gui

import (
	"errors"
	"excelparser/core"
	"excelparser/service"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/autocomplete"
	"github.com/vivaui/viva/ui/multiselect"
)

// FormatOptions defines the supported export target formats.
var FormatOptions = []multiselect.Option{
	{Value: "lua", Label: "lua"},
	{Value: "json", Label: "json"},
	{Value: "csharp", Label: "csharp"},
}

// Backend abstracts service operations and native directory picking so headless tests
// can inject deterministic mocks without touching disk or native OS dialogs.
type Backend interface {
	LoadConfig() *service.AppConfig
	SaveConfig(config *service.AppConfig) error
	GetXlsxList(path string) ([]service.XlsxListItem, error)
	GetTranslationList(i18nPath string) ([]string, error)
	SetOutputPath(path string)
	SetI18nPath(path string)
	SetI18nLang(lang string)
	SetExportFlag(flagType service.ExportFlagType, val bool)
	SetExportFormat(target string, formats []string)
	OpenFile(path string) error
	OpenFileDirectory(path string) error
	StartExport(files []string, onProgress func(service.ExportProgressEvent)) error
	PickDirectory(title, initialDir string) (string, error)
}

type realBackend struct {
	svc *service.FileService
}

func NewRealBackend(svc *service.FileService) Backend {
	if svc == nil {
		svc = service.NewFileService("")
	}
	return &realBackend{svc: svc}
}

func (b *realBackend) LoadConfig() *service.AppConfig             { return b.svc.LoadConfig() }
func (b *realBackend) SaveConfig(config *service.AppConfig) error { return b.svc.SaveConfig(config) }
func (b *realBackend) GetXlsxList(path string) ([]service.XlsxListItem, error) {
	return b.svc.GetXlsxList(path)
}
func (b *realBackend) GetTranslationList(i18nPath string) ([]string, error) {
	return b.svc.GetTranslationList(i18nPath)
}
func (b *realBackend) SetOutputPath(path string) { b.svc.SetOutputPath(path) }
func (b *realBackend) SetI18nPath(path string)   { b.svc.SetI18nPath(path) }
func (b *realBackend) SetI18nLang(lang string)   { b.svc.SetI18nLang(lang) }
func (b *realBackend) SetExportFlag(flagType service.ExportFlagType, val bool) {
	b.svc.SetExportFlag(flagType, val)
}
func (b *realBackend) SetExportFormat(target string, formats []string) {
	b.svc.SetExportFormat(target, formats)
}
func (b *realBackend) OpenFile(path string) error          { return b.svc.OpenFile(path) }
func (b *realBackend) OpenFileDirectory(path string) error { return b.svc.OpenFileDirectory(path) }
func (b *realBackend) StartExport(files []string, onProgress func(service.ExportProgressEvent)) error {
	return b.svc.StartExport(files, onProgress)
}
func (b *realBackend) PickDirectory(title, initialDir string) (string, error) {
	resolved := ""
	if initialDir != "" {
		if abs, err := filepath.Abs(initialDir); err == nil {
			if stat, err := os.Stat(abs); err == nil && stat.IsDir() {
				resolved = abs
			}
		}
	}
	return app.OpenDirectory(app.OpenDirectoryOptions{
		Title:            title,
		InitialDirectory: resolved,
	})
}

// FileRow holds the presentation state of one .xlsx file in the file table.
type FileRow struct {
	ID           int
	Key          string
	Selected     bool
	Filename     string
	Filepath     string
	NeedParse    bool
	ExportStage  string // "", "start", "finish"
	ExportResult int
	ExportErrors []string
}

type fileEventPair struct {
	start  *service.ExportProgressEvent
	finish *service.ExportProgressEvent
}

// Model owns all window-thread UI state for ExcelParser.
type Model struct {
	backend  Backend
	delivery *app.Delivery
	theme    gfx.Theme
	tree     gfx.Tree

	// Paths
	configPath        string
	outputPath        string
	translatePath     string
	lastConfigPath    string
	lastOutputPath    string
	lastTranslatePath string

	// Multi-select formats
	serverState     multiselect.State
	serverPicker    *multiselect.Picker
	serverOptsScope gfx.Scope
	serverRemScope  gfx.Scope
	lastServerFmts  []string

	clientState     multiselect.State
	clientPicker    *multiselect.Picker
	clientOptsScope gfx.Scope
	clientRemScope  gfx.Scope
	lastClientFmts  []string

	// Target language autocomplete
	langField   ui.Field
	langAuto    *autocomplete.Autocomplete
	langOptions []string
	lastLang    string

	// Export options
	forceExport   bool
	compactOutput bool
	prettyOutput  bool

	// File table
	files        []FileRow
	list         ui.ListState
	errSelState  ui.TextSelectionState
	nextRowID    int
	pendingEvMap map[string]*fileEventPair

	// Status & notifications
	isExporting bool
	pickingDir  bool
	statusText  string
	loadingCfg  bool
	toaster     ui.Toaster

	// Debounced config persistence
	saveMu        sync.Mutex
	saveTimer     *time.Timer
	saveDelay     time.Duration
	pendingConfig *service.AppConfig
}

func NewModel(backend Backend, delivery *app.Delivery) *Model {
	if backend == nil {
		backend = NewRealBackend(nil)
	}
	m := &Model{
		backend:      backend,
		delivery:     delivery,
		theme:        AppTheme(),
		statusText:   "就绪",
		saveDelay:    300 * time.Millisecond,
		pendingEvMap: make(map[string]*fileEventPair),
		langAuto:     autocomplete.New(),
	}

	serverFeat := m.tree.Feature("server-formats")
	m.serverOptsScope = m.tree.Sub(serverFeat, m.tree.Name("options"))
	m.serverRemScope = m.tree.Sub(serverFeat, m.tree.Name("removes"))
	m.serverState.SetOptions(FormatOptions)
	m.serverPicker = multiselect.New(&m.serverState)

	clientFeat := m.tree.Feature("client-formats")
	m.clientOptsScope = m.tree.Sub(clientFeat, m.tree.Name("options"))
	m.clientRemScope = m.tree.Sub(clientFeat, m.tree.Name("removes"))
	m.clientState.SetOptions(FormatOptions)
	m.clientPicker = multiselect.New(&m.clientState)

	m.list.Key = func(i int) int {
		if i < 0 || i >= len(m.files) {
			return i
		}
		return m.files[i].ID
	}
	m.list.Label = func(i int) string {
		if i < 0 || i >= len(m.files) {
			return ""
		}
		return m.files[i].Filename
	}
	m.list.NoTypeahead = true

	return m
}

// LoadInitial restores persisted .excelparser.json settings and loads initial lists.
func (m *Model) LoadInitial() {
	m.loadingCfg = true
	defer func() { m.loadingCfg = false }()

	cfg := m.backend.LoadConfig()
	if cfg == nil {
		return
	}
	m.configPath = cfg.ConfigPath
	m.lastConfigPath = cfg.ConfigPath
	m.outputPath = cfg.OutputPath
	m.lastOutputPath = cfg.OutputPath
	m.translatePath = cfg.I18nPath
	m.lastTranslatePath = cfg.I18nPath

	m.serverState.SetValues(cfg.ServerFmts)
	m.lastServerFmts = slices.Clone(m.serverState.Values())
	m.clientState.SetValues(cfg.ClientFmts)
	m.lastClientFmts = slices.Clone(m.clientState.Values())

	m.langField.SetText(cfg.I18nLang)
	m.lastLang = cfg.I18nLang

	m.LoadLangOptions()
	m.LoadXlsxList(m.configPath, false)
}

func (m *Model) snapshotConfig() *service.AppConfig {
	return &service.AppConfig{
		ConfigPath: m.configPath,
		OutputPath: m.outputPath,
		I18nPath:   m.translatePath,
		I18nLang:   m.langField.Text(),
		ServerFmts: slices.Clone(m.serverState.Values()),
		ClientFmts: slices.Clone(m.clientState.Values()),
	}
}

func (m *Model) ScheduleSaveConfig() {
	if m.loadingCfg {
		return
	}
	cfg := m.snapshotConfig()
	m.saveMu.Lock()
	m.pendingConfig = cfg
	if m.saveTimer != nil {
		m.saveTimer.Stop()
	}
	delay := m.saveDelay
	if delay <= 0 {
		m.pendingConfig = nil
		m.saveMu.Unlock()
		_ = m.backend.SaveConfig(cfg)
		return
	}
	m.saveTimer = time.AfterFunc(delay, func() {
		m.saveMu.Lock()
		toSave := m.pendingConfig
		m.pendingConfig = nil
		m.saveTimer = nil
		m.saveMu.Unlock()
		if toSave != nil {
			_ = m.backend.SaveConfig(toSave)
		}
	})
	m.saveMu.Unlock()
}

// FlushConfig immediately writes any pending debounced config on window shutdown.
func (m *Model) FlushConfig() {
	m.saveMu.Lock()
	if m.saveTimer != nil {
		m.saveTimer.Stop()
		m.saveTimer = nil
	}
	toSave := m.pendingConfig
	m.pendingConfig = nil
	m.saveMu.Unlock()
	if toSave != nil {
		_ = m.backend.SaveConfig(toSave)
	}
}

func (m *Model) ensureLangOption(lang string) {
	if lang == "" {
		return
	}
	if !slices.Contains(m.langOptions, lang) {
		m.langOptions = append(m.langOptions, lang)
	}
}

func (m *Model) LoadLangOptions() {
	if m.translatePath == "" {
		m.langOptions = nil
		m.ensureLangOption(m.langField.Text())
		return
	}
	langs, err := m.backend.GetTranslationList(m.translatePath)
	if err != nil {
		m.langOptions = nil
		m.ensureLangOption(m.langField.Text())
		return
	}
	m.langOptions = slices.Clone(langs)
	m.ensureLangOption(m.langField.Text())
}

func (m *Model) LoadXlsxList(path string, preserveSelection bool) {
	if path == "" {
		m.files = nil
		return
	}
	oldSel := make(map[string]bool, len(m.files))
	if preserveSelection {
		for _, f := range m.files {
			oldSel[f.Key] = f.Selected
		}
	}
	items, err := m.backend.GetXlsxList(path)
	if err != nil {
		m.toaster.Show("加载配置表失败", err.Error(), ui.ToastError)
		return
	}
	rows := make([]FileRow, 0, len(items))
	for _, item := range items {
		selected := true
		if preserveSelection {
			if prev, ok := oldSel[item.Path]; ok {
				selected = prev
			}
		}
		m.nextRowID++
		rows = append(rows, FileRow{
			ID:        m.nextRowID,
			Key:       item.Path,
			Selected:  selected,
			Filename:  item.Name,
			Filepath:  item.Path,
			NeedParse: item.NeedParse,
		})
	}
	m.files = rows
}

func (m *Model) ReloadFiles() {
	if m.configPath == "" {
		m.toaster.Show("请先选择有效的配置路径", "", ui.ToastWarning)
		return
	}
	m.LoadXlsxList(m.configPath, true)
	m.toaster.Show("配置表列表已刷新", "", ui.ToastSuccess)
}

func (m *Model) BrowsePath(pathType int, title string) {
	if m.pickingDir || m.isExporting {
		return
	}
	m.pickingDir = true
	defer func() { m.pickingDir = false }()

	var initial string
	switch pathType {
	case 1:
		initial = m.configPath
	case 2:
		initial = m.outputPath
	case 3:
		initial = m.translatePath
	}

	dir, err := m.backend.PickDirectory(title, initial)
	if err != nil {
		if errors.Is(err, app.ErrCanceled) {
			return
		}
		m.toaster.Show("选择目录失败", err.Error(), ui.ToastError)
		return
	}
	if dir == "" {
		return
	}

	switch pathType {
	case 1:
		m.configPath = dir
		m.lastConfigPath = dir
		m.LoadXlsxList(dir, false)
	case 2:
		m.outputPath = dir
		m.lastOutputPath = dir
		m.backend.SetOutputPath(dir)
	case 3:
		m.translatePath = dir
		m.lastTranslatePath = dir
		m.backend.SetI18nPath(dir)
		m.LoadLangOptions()
	}
	m.ScheduleSaveConfig()
}

func (m *Model) OpenFile(filepath string) {
	if filepath == "" {
		m.toaster.Show("未找到文件路径", "", ui.ToastWarning)
		return
	}
	if err := m.backend.OpenFile(filepath); err != nil {
		m.toaster.Show("操作失败", err.Error(), ui.ToastError)
		return
	}
	m.toaster.Show("已打开文件", "", ui.ToastSuccess)
}

func (m *Model) OpenFileDirectory(filepath string) {
	if filepath == "" {
		m.toaster.Show("未找到文件路径", "", ui.ToastWarning)
		return
	}
	if err := m.backend.OpenFileDirectory(filepath); err != nil {
		m.toaster.Show("操作失败", err.Error(), ui.ToastError)
		return
	}
	m.toaster.Show("已打开所在目录", "", ui.ToastSuccess)
}

func (m *Model) TotalCount() int { return len(m.files) }

func (m *Model) ChangedCount() int {
	n := 0
	for i := range m.files {
		if m.files[i].NeedParse {
			n++
		}
	}
	return n
}

func (m *Model) SelectedCount() int {
	n := 0
	for i := range m.files {
		if m.files[i].Selected {
			n++
		}
	}
	return n
}

func (m *Model) SelectAllChecked() bool {
	if len(m.files) == 0 {
		return false
	}
	for i := range m.files {
		if !m.files[i].Selected {
			return false
		}
	}
	return true
}

func (m *Model) SelectAllIndeterminate() bool {
	if len(m.files) == 0 {
		return false
	}
	sel := m.SelectedCount()
	return sel > 0 && sel < len(m.files)
}

func (m *Model) SetSelectAll(checked bool) {
	for i := range m.files {
		m.files[i].Selected = checked
	}
}

func (m *Model) SetCompactOutput(val bool) {
	m.compactOutput = val
	if val && m.prettyOutput {
		m.prettyOutput = false
		m.backend.SetExportFlag(service.FlagPretty, false)
	}
	m.backend.SetExportFlag(service.FlagCompact, val)
}

func (m *Model) SetPrettyOutput(val bool) {
	m.prettyOutput = val
	if val && m.compactOutput {
		m.compactOutput = false
		m.backend.SetExportFlag(service.FlagCompact, false)
	}
	m.backend.SetExportFlag(service.FlagPretty, val)
}

func (m *Model) SetForceExport(val bool) {
	m.forceExport = val
	m.backend.SetExportFlag(service.FlagForce, val)
}

func (m *Model) validateExport() bool {
	if m.configPath == "" {
		m.toaster.Show("请先选择配置路径", "", ui.ToastWarning)
		return false
	}
	if m.outputPath == "" {
		m.toaster.Show("请先选择导出路径", "", ui.ToastWarning)
		return false
	}
	if len(m.serverState.Values()) == 0 && len(m.clientState.Values()) == 0 {
		m.toaster.Show("请至少勾选一种导出格式", "", ui.ToastWarning)
		return false
	}
	if m.SelectedCount() == 0 {
		m.toaster.Show("请至少勾选一个要导出的文件", "", ui.ToastWarning)
		return false
	}
	return true
}

func (m *Model) post(fn func()) {
	if m.delivery != nil {
		m.delivery.Post(fn)
		return
	}
	fn()
}

func (m *Model) StartGenerate() {
	if m.isExporting {
		m.toaster.Show("正在导出中，请稍后", "", ui.ToastWarning)
		return
	}
	if !m.validateExport() {
		return
	}

	// Ensure backend flags match current UI state before exporting.
	m.backend.SetOutputPath(m.outputPath)
	m.backend.SetI18nPath(m.translatePath)
	m.backend.SetI18nLang(m.langField.Text())
	m.backend.SetExportFormat("server", m.serverState.Values())
	m.backend.SetExportFormat("client", m.clientState.Values())

	m.isExporting = true
	m.statusText = "导出中..."
	selectedFiles := make([]string, 0, len(m.files))
	for i := range m.files {
		if m.files[i].Selected {
			selectedFiles = append(selectedFiles, m.files[i].Filepath)
			m.files[i].ExportStage = "start"
			m.files[i].ExportResult = 0
			m.files[i].ExportErrors = nil
		} else {
			m.files[i].ExportStage = ""
			m.files[i].ExportResult = 0
			m.files[i].ExportErrors = nil
		}
	}

	go func(files []string) {
		err := m.backend.StartExport(files, func(ev service.ExportProgressEvent) {
			evCopy := ev
			evCopy.Messages = slices.Clone(ev.Messages)
			m.post(func() {
				m.ApplyProgressEvent(evCopy)
			})
		})
		m.post(func() {
			if err != nil {
				m.toaster.Show("导出失败", err.Error(), ui.ToastError)
				m.statusText = "导出失败"
			} else {
				m.toaster.Show("导出已完成", "", ui.ToastSuccess)
				m.statusText = "导出完毕"
			}
			m.isExporting = false
		})
	}(selectedFiles)
}

// ApplyProgressEvent pairs start+finish events per filepath and updates row state in Seq order.
func (m *Model) ApplyProgressEvent(ev service.ExportProgressEvent) {
	if ev.Stage == "clear" {
		clear(m.pendingEvMap)
		return
	}
	if ev.Stage != "start" && ev.Stage != "finish" {
		return
	}
	pair := m.pendingEvMap[ev.Path]
	if pair == nil {
		pair = &fileEventPair{}
		m.pendingEvMap[ev.Path] = pair
	}
	evCopy := ev
	if ev.Stage == "start" {
		pair.start = &evCopy
	} else {
		pair.finish = &evCopy
	}
	if pair.start == nil || pair.finish == nil {
		return
	}

	ordered := [2]*service.ExportProgressEvent{pair.start, pair.finish}
	if ordered[0].Seq > ordered[1].Seq {
		ordered[0], ordered[1] = ordered[1], ordered[0]
	}
	for i := range m.files {
		if m.files[i].Filepath == ev.Path {
			for _, payload := range ordered {
				m.files[i].ExportStage = payload.Stage
				m.files[i].ExportResult = payload.Result
				if len(payload.Messages) > 0 {
					m.files[i].ExportErrors = slices.Clone(payload.Messages)
				}
			}
			if m.files[i].ExportStage == "finish" && m.files[i].ExportResult == core.ExportResultSuccess {
				m.files[i].NeedParse = false
			}
			break
		}
	}
	delete(m.pendingEvMap, ev.Path)
}

// page is the top-level declarative Viva page callback.
func (m *Model) page() {
	ui.Column().Fill().Background(colorBg).Children(func() {
		m.renderConfigSection()
		m.renderOptionsBar()
		m.renderFileTable()
		m.renderStatusBar()
	})
	ui.Toasts(&m.toaster)
}

// formatCount formats an integer without allocating via fmt in hot paths if small.
func formatCount(n int) string {
	return fmt.Sprintf("%d", n)
}
