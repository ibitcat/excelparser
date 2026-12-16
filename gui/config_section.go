package gui

import (
	"slices"

	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/autocomplete"
	"github.com/vivaui/viva/ui/multiselect"
)

func (m *Model) renderConfigSection() {
	disabled := m.isExporting

	ui.Column().FillWidth().Background(colorSurface).Children(func() {
		ui.Row().FillWidth().PadSides(12, 18, 11, 18).Items(ui.Stretch).Children(func() {
			// Left panel: 3 path groups (435px, leaving enough width for 3 format chips without +1 folding)
			ui.Column().Width(435).Shrink(0).Gap(7).Justify(ui.Center).Children(func() {
				m.renderPathGroup("配置路径", &m.configPath, "请选择配置路径", 1, disabled)
				m.renderPathGroup("输出路径", &m.outputPath, "请选择导出路径", 2, disabled)
				m.renderPathGroup("翻译路径", &m.translatePath, "请选择翻译路径", 3, disabled)
			})

			// Vertical divider
			ui.Row().Width(1).Shrink(0).MarginSides(2, 14, 2, 14).Background(colorBorder)

			// Middle panel: server/client formats + target language
			ui.Column().Grow(1).MinWidth(350).Gap(7).Justify(ui.Center).Children(func() {
				// Server formats
				ui.Row().FillWidth().Items(ui.Center).Gap(7).Children(func() {
					renderRightLabel("服务器格式")
					m.serverPicker.View(multiselect.Spec{
						Label:       "服务器格式",
						Placeholder: "选择服务器格式",
						EmptyLabel:  "无匹配格式",
						Options:     m.serverOptsScope,
						Removes:     m.serverRemScope,
					}).Grow(1).MinWidth(280).MaxWidth(420).Disabled(disabled)
				})

				// Client formats
				ui.Row().FillWidth().Items(ui.Center).Gap(7).Children(func() {
					renderRightLabel("客户端格式")
					m.clientPicker.View(multiselect.Spec{
						Label:       "客户端格式",
						Placeholder: "选择客户端格式",
						EmptyLabel:  "无匹配格式",
						Options:     m.clientOptsScope,
						Removes:     m.clientRemScope,
					}).Grow(1).MinWidth(280).MaxWidth(420).Disabled(disabled)
				})

				// Target language (filterable, taggable, clearable)
				ui.Row().FillWidth().Items(ui.Center).Gap(7).Children(func() {
					renderRightLabel("目标语言")
					langBox := m.langAuto.View(&m.langField, "目标语言", "选择或输入目标语言", autocomplete.Spec{
						Options: m.langOptions,
						MaxRows: 6,
					}).Grow(1).MinWidth(280).MaxWidth(420).Disabled(disabled)
					if m.langField.Text() != "" && !disabled {
						langBox = langBox.Action(iconClear, "清除目标语言")
						if langBox.ActionClicked() {
							m.langField.SetText("")
						}
					}
				})
			})

			// Vertical divider
			ui.Row().Width(1).Shrink(0).MarginSides(2, 14, 2, 14).Background(colorBorder)

			// Right panel: action buttons
			ui.Column().Shrink(0).Gap(8).Justify(ui.Center).Children(func() {
				if ui.Button("开始生成").Primary().Width(84).Disabled(disabled).Clicked() {
					m.StartGenerate()
				}
				if ui.Button("刷新列表").Outline().Width(84).Disabled(disabled).Clicked() {
					m.ReloadFiles()
				}
			})
		})

		// Bottom border line
		ui.Row().FillWidth().Height(1).Background(colorBorder)
	})

	m.syncConfigChanges()
}

func renderRightLabel(text string) {
	ui.Row().Width(60).Shrink(0).Justify(ui.End).Items(ui.Center).Children(func() {
		ui.Text(text).FontSize(12).Color(colorText2)
	})
}

func (m *Model) renderPathGroup(label string, value *string, placeholder string, pathType int, disabled bool) {
	ui.Row().FillWidth().Items(ui.Center).Gap(7).Children(func() {
		renderRightLabel(label)
		ui.TextField(value, label, placeholder).Mono().FontSize(12).Grow(1).MinWidth(0).Disabled(disabled)
		btn := ui.Button("浏览" + label).Outline().Width(52).Shrink(0).Disabled(disabled).Children(func() {
			ui.Text("浏览").FontSize(12).Color(colorText)
		})
		if btn.Clicked() {
			pt, t := pathType, "选择"+label
			ui.After(func() {
				m.BrowsePath(pt, t)
			})
		}
	})
}

// syncConfigChanges detects edits to text paths, format pickers, or target language
// and syncs them to Backend + debounced config persistence.
func (m *Model) syncConfigChanges() {
	changed := false

	if m.configPath != m.lastConfigPath {
		m.lastConfigPath = m.configPath
		m.LoadXlsxList(m.configPath, false)
		changed = true
	}
	if m.outputPath != m.lastOutputPath {
		m.lastOutputPath = m.outputPath
		m.backend.SetOutputPath(m.outputPath)
		changed = true
	}
	if m.translatePath != m.lastTranslatePath {
		m.lastTranslatePath = m.translatePath
		m.backend.SetI18nPath(m.translatePath)
		m.LoadLangOptions()
		changed = true
	}

	serverVals := m.serverState.Values()
	if !slices.Equal(serverVals, m.lastServerFmts) {
		m.lastServerFmts = slices.Clone(serverVals)
		m.backend.SetExportFormat("server", m.lastServerFmts)
		changed = true
	}

	clientVals := m.clientState.Values()
	if !slices.Equal(clientVals, m.lastClientFmts) {
		m.lastClientFmts = slices.Clone(clientVals)
		m.backend.SetExportFormat("client", m.lastClientFmts)
		changed = true
	}

	lang := m.langField.Text()
	if lang != m.lastLang {
		m.lastLang = lang
		m.ensureLangOption(lang)
		m.backend.SetI18nLang(lang)
		changed = true
	}

	if changed {
		m.ScheduleSaveConfig()
	}
}
