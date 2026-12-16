package service

import (
	"encoding/json"
	"excelparser/core"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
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
	Stage    string   `json:"stage"` // clear, start, finish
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
