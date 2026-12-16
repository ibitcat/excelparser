package gui

import (
	"excelparser/core"
	"excelparser/service"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

type mockBackend struct {
	mu           sync.Mutex
	config       *service.AppConfig
	savedConfigs []*service.AppConfig
	xlsxItems    []service.XlsxListItem
	langs        []string
	flags        map[service.ExportFlagType]bool
	formats      map[string][]string
	outputPath   string
	i18nPath     string
	i18nLang     string
	openedFiles  []string
	openedDirs   []string
	pickDirFn    func(title, initial string) (string, error)
	exportFn     func(files []string, onProgress func(service.ExportProgressEvent)) error
}

func newMockBackend() *mockBackend {
	return &mockBackend{
		config: &service.AppConfig{
			ConfigPath: "E:/proj/xlsx",
			OutputPath: "E:/proj/out",
			I18nPath:   "E:/proj/i18n",
			I18nLang:   "en_US",
			ServerFmts: []string{"lua"},
			ClientFmts: []string{"json"},
		},
		xlsxItems: []service.XlsxListItem{
			{Name: "道具@item.xlsx", Path: "E:/proj/xlsx/道具@item.xlsx", NeedParse: true},
			{Name: "技能@skill.xlsx", Path: "E:/proj/xlsx/技能@skill.xlsx", NeedParse: false},
			{Name: "卡牌@card.xlsx", Path: "E:/proj/xlsx/卡牌@card.xlsx", NeedParse: true},
			{Name: "常量@constant.xlsx", Path: "E:/proj/xlsx/常量@constant.xlsx", NeedParse: true},
		},
		langs:   []string{"en_US", "ja_JP", "zh_CN"},
		flags:   make(map[service.ExportFlagType]bool),
		formats: make(map[string][]string),
	}
}

func (b *mockBackend) LoadConfig() *service.AppConfig {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.config == nil {
		return &service.AppConfig{}
	}
	cp := *b.config
	cp.ServerFmts = slices.Clone(b.config.ServerFmts)
	cp.ClientFmts = slices.Clone(b.config.ClientFmts)
	return &cp
}

func (b *mockBackend) SaveConfig(config *service.AppConfig) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	cp := *config
	cp.ServerFmts = slices.Clone(config.ServerFmts)
	cp.ClientFmts = slices.Clone(config.ClientFmts)
	b.savedConfigs = append(b.savedConfigs, &cp)
	return nil
}

func (b *mockBackend) GetXlsxList(path string) ([]service.XlsxListItem, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.xlsxItems), nil
}

func (b *mockBackend) GetTranslationList(i18nPath string) ([]string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.langs), nil
}

func (b *mockBackend) SetOutputPath(path string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.outputPath = path
}

func (b *mockBackend) SetI18nPath(path string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.i18nPath = path
}

func (b *mockBackend) SetI18nLang(lang string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.i18nLang = lang
}

func (b *mockBackend) SetExportFlag(flagType service.ExportFlagType, val bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.flags[flagType] = val
}

func (b *mockBackend) SetExportFormat(target string, formats []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.formats[target] = slices.Clone(formats)
}

func (b *mockBackend) OpenFile(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.openedFiles = append(b.openedFiles, path)
	return nil
}

func (b *mockBackend) OpenFileDirectory(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.openedDirs = append(b.openedDirs, path)
	return nil
}

func (b *mockBackend) StartExport(files []string, onProgress func(service.ExportProgressEvent)) error {
	if b.exportFn != nil {
		return b.exportFn(files, onProgress)
	}
	return nil
}

func (b *mockBackend) PickDirectory(title, initialDir string) (string, error) {
	if b.pickDirFn != nil {
		return b.pickDirFn(title, initialDir)
	}
	return "", app.ErrCanceled
}

type testHarness struct {
	t        *testing.T
	backend  *mockBackend
	model    *Model
	delivery app.Delivery
	canvas   gfx.Canvas
	driver   *app.Driver
}

func openTestApp(t *testing.T, backend *mockBackend) *testHarness {
	t.Helper()
	h := &testHarness{t: t, backend: backend}
	h.model = NewModel(backend, &h.delivery)
	h.model.saveDelay = 0
	h.model.LoadInitial()
	driver, err := app.NewDriver(NewAppConfig(h.model, &h.delivery), &h.canvas)
	if err != nil {
		t.Fatalf("NewDriver failed: %v", err)
	}
	h.driver = driver
	t.Cleanup(func() {
		h.model.FlushConfig()
		driver.Close()
	})
	return h
}

func (h *testHarness) findHit(label string) (gfx.Rect, bool) {
	for _, hit := range h.driver.Snapshot().Hits {
		if hit.Label == label {
			return hit.Bounds, true
		}
	}
	return gfx.Rect{}, false
}

func (h *testHarness) clickLabel(label string) {
	h.t.Helper()
	b, ok := h.findHit(label)
	if !ok {
		h.t.Fatalf("control %q not found on screen", label)
	}
	if err := h.driver.Click(b.X+b.Width/2, b.Y+b.Height/2); err != nil {
		h.t.Fatalf("Click(%q) failed: %v", label, err)
	}
}

func (h *testHarness) hasText(substr string) bool {
	for _, label := range h.driver.Snapshot().Labels {
		if strings.Contains(label.Value, substr) {
			return true
		}
	}
	return false
}

func TestInitialRenderAndStats(t *testing.T) {
	h := openTestApp(t, newMockBackend())

	for _, want := range []string{"配置路径", "输出路径", "翻译路径", "服务器格式", "客户端格式", "目标语言", "开始生成", "刷新列表", "全选", "强制导出", "紧凑输出", "JSON 美化", "文件名", "文件状态", "导出状态", "详情", "文件数量", "有变化", "已勾选", "就绪"} {
		if !h.hasText(want) {
			t.Errorf("expected text %q on initial screen", want)
		}
	}
	if h.model.TotalCount() != 4 || h.model.ChangedCount() != 3 || h.model.SelectedCount() != 4 {
		t.Fatalf("unexpected counts: total=%d changed=%d selected=%d", h.model.TotalCount(), h.model.ChangedCount(), h.model.SelectedCount())
	}
}

func TestSelectAllThreeStates(t *testing.T) {
	h := openTestApp(t, newMockBackend())

	if !h.model.SelectAllChecked() || h.model.SelectAllIndeterminate() {
		t.Fatalf("expected all selected initially")
	}

	// Uncheck the first row -> SelectAll becomes indeterminate
	h.clickLabel("选择 道具@item.xlsx")
	if h.model.SelectedCount() != 3 {
		t.Fatalf("expected 3 selected after unchecking row 0, got %d", h.model.SelectedCount())
	}
	if h.model.SelectAllChecked() || !h.model.SelectAllIndeterminate() {
		t.Fatalf("expected indeterminate state: checked=%v mixed=%v", h.model.SelectAllChecked(), h.model.SelectAllIndeterminate())
	}

	// Click Select All from indeterminate -> checks all 4 rows
	h.clickLabel("全选")
	if h.model.SelectedCount() != 4 || !h.model.SelectAllChecked() {
		t.Fatalf("expected 4 selected after clicking 全选, got %d", h.model.SelectedCount())
	}

	// Click Select All again -> unchecks all rows
	h.clickLabel("全选")
	if h.model.SelectedCount() != 0 || h.model.SelectAllChecked() || h.model.SelectAllIndeterminate() {
		t.Fatalf("expected 0 selected after second 全选 click, got %d", h.model.SelectedCount())
	}
}

func TestCompactAndPrettyMutualExclusion(t *testing.T) {
	b := newMockBackend()
	h := openTestApp(t, b)

	h.clickLabel("紧凑输出")
	if !h.model.compactOutput || h.model.prettyOutput {
		t.Fatalf("expected compact=true pretty=false, got compact=%v pretty=%v", h.model.compactOutput, h.model.prettyOutput)
	}
	if !b.flags[service.FlagCompact] {
		t.Fatalf("expected backend FlagCompact=true")
	}

	h.clickLabel("JSON 美化")
	if h.model.compactOutput || !h.model.prettyOutput {
		t.Fatalf("expected compact=false pretty=true, got compact=%v pretty=%v", h.model.compactOutput, h.model.prettyOutput)
	}
	if b.flags[service.FlagCompact] || !b.flags[service.FlagPretty] {
		t.Fatalf("expected backend FlagCompact=false FlagPretty=true, got %+v", b.flags)
	}
}

func TestValidateExportShowsWarningToast(t *testing.T) {
	b := newMockBackend()
	b.config.OutputPath = ""
	exportCalled := false
	b.exportFn = func(files []string, onProgress func(service.ExportProgressEvent)) error {
		exportCalled = true
		return nil
	}
	h := openTestApp(t, b)

	h.clickLabel("开始生成")
	if exportCalled {
		t.Fatal("StartExport should not be called when OutputPath is empty")
	}
	if !h.hasText("请先选择导出路径") {
		t.Fatal("expected warning toast for missing output path")
	}
}

func TestExportProgressAndMultiErrorStatus(t *testing.T) {
	b := newMockBackend()
	b.exportFn = func(files []string, onProgress func(service.ExportProgressEvent)) error {
		onProgress(service.ExportProgressEvent{Stage: "clear", Seq: 1})
		seq := int64(1)
		emit := func(ev service.ExportProgressEvent) {
			seq++
			ev.Seq = seq
			onProgress(ev)
		}

		// File 0: success
		emit(service.ExportProgressEvent{Stage: "start", Path: b.xlsxItems[0].Path, Result: -1})
		emit(service.ExportProgressEvent{Stage: "finish", Path: b.xlsxItems[0].Path, Result: core.ExportResultSuccess, Messages: []string{"耗时 12ms"}})

		// File 1: skipped
		emit(service.ExportProgressEvent{Stage: "start", Path: b.xlsxItems[1].Path, Result: -1})
		emit(service.ExportProgressEvent{Stage: "finish", Path: b.xlsxItems[1].Path, Result: core.ExportResultSkipped, Messages: []string{"文件未变化"}})

		// File 2: single error
		emit(service.ExportProgressEvent{Stage: "start", Path: b.xlsxItems[2].Path, Result: -1})
		emit(service.ExportProgressEvent{Stage: "finish", Path: b.xlsxItems[2].Path, Result: core.ExportResultFailed, Messages: []string{"第 5 行字段类型错误"}})

		// File 3: multiple errors
		emit(service.ExportProgressEvent{Stage: "start", Path: b.xlsxItems[3].Path, Result: -1})
		emit(service.ExportProgressEvent{Stage: "finish", Path: b.xlsxItems[3].Path, Result: core.ExportResultFailed, Messages: []string{"错误一", "错误二"}})
		return nil
	}

	h := openTestApp(t, b)
	h.clickLabel("开始生成")

	// Pump delivery wakes until export completes
	deadline := time.After(3 * time.Second)
	for h.model.isExporting {
		select {
		case <-h.driver.Wakes():
			if err := h.driver.Pump(); err != nil {
				t.Fatalf("Pump failed: %v", err)
			}
		case <-deadline:
			t.Fatal("timed out waiting for background export completion")
		}
	}
	if err := h.driver.Pump(); err != nil {
		t.Fatalf("final Pump failed: %v", err)
	}

	for _, want := range []string{"导出完毕", "成功", "耗时 12ms", "跳过", "文件未变化", "失败", "第 5 行字段类型错误", "2 个错误"} {
		if !h.hasText(want) {
			t.Errorf("expected text %q after export finish", want)
		}
	}

	// Hover on "2 个错误" chip and advance past hovercard delay to verify multi-error card
	bounds, ok := h.findHit("2 个错误")
	if !ok {
		t.Fatal("expected hit target for '2 个错误' chip")
	}
	if err := h.driver.Move(bounds.X+bounds.Width/2, bounds.Y+bounds.Height/2); err != nil {
		t.Fatalf("Move to error chip failed: %v", err)
	}
	if err := h.driver.Advance(time.Second); err != nil {
		t.Fatalf("Advance for hovercard failed: %v", err)
	}
	if !h.hasText("错误详情：") || !h.hasText("1. 错误一") || !h.hasText("2. 错误二") {
		t.Fatal("expected multi-error hovercard details to appear on hover")
	}
}

func TestBrowseDirectoryCanceledIsSilent(t *testing.T) {
	b := newMockBackend()
	b.pickDirFn = func(title, initial string) (string, error) {
		return "", app.ErrCanceled
	}
	h := openTestApp(t, b)

	origPath := h.model.configPath
	h.clickLabel("浏览配置路径")
	if h.model.configPath != origPath {
		t.Fatalf("configPath changed on cancel: got %q, want %q", h.model.configPath, origPath)
	}
	if h.hasText("选择目录失败") {
		t.Fatal("canceled directory picker should not show error toast")
	}
}

func TestReloadPreservesSelection(t *testing.T) {
	h := openTestApp(t, newMockBackend())

	h.clickLabel("选择 技能@skill.xlsx")
	if h.model.files[1].Selected {
		t.Fatal("expected row 1 to be unchecked")
	}

	h.clickLabel("刷新列表")
	if h.model.files[1].Selected {
		t.Fatal("expected row 1 unchecked state to be preserved after reload")
	}
	if !h.model.files[0].Selected {
		t.Fatal("expected row 0 checked state to be preserved after reload")
	}
	if !h.hasText("配置表列表已刷新") {
		t.Fatal("expected success toast after reload")
	}
}

func TestLayoutClean(t *testing.T) {
	b := newMockBackend()
	var delivery app.Delivery
	var canvas gfx.Canvas
	m := NewModel(b, &delivery)
	m.saveDelay = 0
	m.LoadInitial()
	session, err := headless.Open(NewAppConfig(m, &delivery), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open failed: %v", err)
	}
	defer session.Close()

	problems := headless.CheckLayout(session.Snapshot())
	if len(problems) > 0 {
		for _, p := range problems {
			t.Errorf("layout problem: %+v", p)
		}
	}
}

func TestRowContextMenuOpensFileAndDirectory(t *testing.T) {
	b := newMockBackend()
	var delivery app.Delivery
	var canvas gfx.Canvas
	m := NewModel(b, &delivery)
	m.saveDelay = 0
	m.LoadInitial()
	session, err := headless.Open(NewAppConfig(m, &delivery), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open failed: %v", err)
	}
	defer session.Close()

	if err := session.RightClickLabel("道具@item.xlsx"); err != nil {
		t.Fatalf("RightClickLabel failed: %v", err)
	}
	if err := session.ClickLabel("打开文件"); err != nil {
		t.Fatalf("ClickLabel(打开文件) failed: %v", err)
	}
	if len(b.openedFiles) != 1 || b.openedFiles[0] != b.xlsxItems[0].Path {
		t.Fatalf("unexpected openedFiles: %v", b.openedFiles)
	}

	if err := session.RightClickLabel("道具@item.xlsx"); err != nil {
		t.Fatalf("second RightClickLabel failed: %v", err)
	}
	if err := session.ClickLabel("打开文件所在目录"); err != nil {
		t.Fatalf("ClickLabel(打开文件所在目录) failed: %v", err)
	}
	if len(b.openedDirs) != 1 || b.openedDirs[0] != b.xlsxItems[0].Path {
		t.Fatalf("unexpected openedDirs: %v", b.openedDirs)
	}
}

func TestBrowseDirectoryUpdatesAndSavesConfig(t *testing.T) {
	b := newMockBackend()
	b.pickDirFn = func(title, initial string) (string, error) {
		return "D:/new_output", nil
	}
	h := openTestApp(t, b)

	h.clickLabel("浏览输出路径")
	if h.model.outputPath != "D:/new_output" {
		t.Fatalf("expected outputPath D:/new_output, got %q", h.model.outputPath)
	}
	if b.outputPath != "D:/new_output" {
		t.Fatalf("expected backend outputPath D:/new_output, got %q", b.outputPath)
	}
	if len(b.savedConfigs) == 0 || b.savedConfigs[len(b.savedConfigs)-1].OutputPath != "D:/new_output" {
		t.Fatalf("expected persisted config with new OutputPath, got %+v", b.savedConfigs)
	}
}

func TestClearTargetLanguageButton(t *testing.T) {
	b := newMockBackend()
	h := openTestApp(t, b)

	if h.model.langField.Text() != "en_US" {
		t.Fatalf("expected initial lang en_US, got %q", h.model.langField.Text())
	}
	h.clickLabel("清除目标语言")
	if h.model.langField.Text() != "" {
		t.Fatalf("expected cleared lang, got %q", h.model.langField.Text())
	}
	if b.i18nLang != "" {
		t.Fatalf("expected backend i18nLang cleared, got %q", b.i18nLang)
	}
}

// Regression test: opening a native modal directory picker on Windows pumps WM_PAINT
// while IFileOpenDialog::Show is on the stack. If PickDirectory runs during the click
// event pass (before EndEventPass), a nested paint sees Clicked()==true again and
// recursively stacks dialogs that cannot be dismissed.
func TestBrowseDirectoryRunsAfterEventPassWithoutReentry(t *testing.T) {
	b := newMockBackend()
	var h *testHarness
	pickCalls := 0
	deliveringDuringPick := false

	b.pickDirFn = func(title, initial string) (string, error) {
		pickCalls++
		deliveringDuringPick = h.canvas.Delivering()
		// Simulate Windows modal dialog pumping a repaint while open
		if pickCalls == 1 {
			_ = h.driver.Resize(1024, 768)
		}
		return "D:/picked_once", nil
	}

	h = openTestApp(t, b)
	h.clickLabel("浏览输出路径")

	if deliveringDuringPick {
		t.Fatal("PickDirectory ran inside click event pass (canvas.Delivering() == true); modal WM_PAINT will re-trigger Clicked()")
	}
	if pickCalls != 1 {
		t.Fatalf("PickDirectory called %d times, want 1", pickCalls)
	}
	if h.model.outputPath != "D:/picked_once" {
		t.Fatalf("outputPath = %q, want D:/picked_once", h.model.outputPath)
	}
}

func TestThreeFormatsFitWithoutOverflowAtMinWidth(t *testing.T) {
	b := newMockBackend()
	b.config.ServerFmts = []string{"lua", "json", "csharp"}
	b.config.ClientFmts = []string{"lua", "json", "csharp"}
	h := openTestApp(t, b)

	for _, want := range []string{"lua", "json", "csharp"} {
		if !h.hasText(want) {
			t.Errorf("expected format chip %q to be visible without collapsing", want)
		}
	}
	if h.hasText("+1") || h.hasText("+2") {
		t.Fatal("format multiselect unexpectedly collapsed chips into +N badge at 1024px width")
	}
}
