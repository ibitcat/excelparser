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
	if core.GFlags.Output != want.OutputPath || len(core.GFlags.Server) != 2 || len(core.GFlags.Client) != 1 || core.GFlags.Client[0] != "csharp" {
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
