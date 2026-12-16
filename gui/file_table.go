package gui

import (
	"excelparser/core"
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/hovercard"
)

const (
	colCheckWidth  float32 = 44
	colStatusWidth float32 = 110
)

type chipKind uint8

const (
	chipIdle chipKind = iota
	chipReady
	chipExporting
	chipPending
	chipError
)

func (m *Model) renderFileTable() {
	ui.Column().FillWidth().Grow(1).Background(colorBg).Children(func() {
		// Fixed header row
		ui.Column().FillWidth().Background(colorTableHeaderBg).Children(func() {
			ui.Row().FillWidth().PadSides(8, 14, 8, 14).Items(ui.Center).Gap(8).Children(func() {
				ui.Row().Width(colCheckWidth).Shrink(0).Justify(ui.Center).Items(ui.Center)
				ui.Row().Grow(2).Basis(0).MinWidth(180).Items(ui.Center).Children(func() {
					ui.Text("文件名").FontSize(11).Bold().Color(colorTableHeaderText)
				})
				ui.Row().Width(colStatusWidth).Shrink(0).Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text("文件状态").FontSize(11).Bold().Color(colorTableHeaderText)
				})
				ui.Row().Width(colStatusWidth).Shrink(0).Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text("导出状态").FontSize(11).Bold().Color(colorTableHeaderText)
				})
				ui.Row().Grow(1).Basis(0).MinWidth(120).Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text("详情").FontSize(11).Bold().Color(colorTableHeaderText)
				})
			})
			ui.Row().FillWidth().Height(1).Background(colorTableHeaderLine)
		})

		// Body: virtualized list or empty placeholder
		if len(m.files) == 0 {
			ui.Column().FillWidth().Grow(1).Justify(ui.Center).Items(ui.Center).Children(func() {
				ui.Text("暂无配置表文件，请选择配置路径").FontSize(12).Color(colorText3)
			})
			return
		}

		ui.List(&m.list, len(m.files), m.renderFileRow).Label("配置表列表").FillWidth().Grow(1)
	})
}

func (m *Model) renderFileRow(r ui.ListRow) {
	if r.Index < 0 || r.Index >= len(m.files) {
		return
	}
	row := &m.files[r.Index]

	rowBg := colorSurface
	if r.Index%2 == 1 {
		rowBg = colorRowStripe.Over(colorSurface)
	}
	r.Element.
		FillWidth().
		Height(35).
		Background(rowBg).
		Hover(ui.Look{}.Background(colorRowHover.Over(rowBg)))

	ui.Column().FillWidth().Children(func() {
		ui.Row().FillWidth().Height(34).PadSides(0, 14, 0, 14).Items(ui.Center).Gap(8).Children(func() {
			// Column 1: selection checkbox
			ui.Row().Width(colCheckWidth).Shrink(0).Justify(ui.Center).Items(ui.Center).Children(func() {
				ui.Checkbox(&row.Selected, "").
					Label("选择 " + row.Filename).
					Disabled(m.isExporting)
			})

			// Column 2: filename (monospace blue, ellipsis with tooltip)
			ui.Row().Grow(2).Basis(0).MinWidth(180).Items(ui.Center).Clip().Children(func() {
				ui.Text(row.Filename).
					Mono().
					FontSize(11.5).
					Color(colorFilename).
					Ellipsis().
					EllipsisTooltip(true)
			})

			// Column 3: file status chip
			ui.Row().Width(colStatusWidth).Shrink(0).Justify(ui.Center).Items(ui.Center).Children(func() {
				if row.NeedParse {
					renderStatusChip("就绪", chipReady)
				} else {
					renderStatusChip("—", chipIdle)
				}
			})

			// Column 4: export status chip
			ui.Row().Width(colStatusWidth).Shrink(0).Justify(ui.Center).Items(ui.Center).Children(func() {
				switch row.ExportStage {
				case "start":
					renderStatusChip("导出中", chipExporting)
				case "finish":
					switch row.ExportResult {
					case core.ExportResultSuccess:
						renderStatusChip("成功", chipReady)
					case core.ExportResultSkipped:
						renderStatusChip("跳过", chipPending)
					default:
						renderStatusChip("失败", chipError)
					}
				default:
					renderStatusChip("—", chipIdle)
				}
			})

			// Column 5: detail chip / multi-error hover card
			ui.Row().Grow(1).Basis(0).MinWidth(120).Justify(ui.Center).Items(ui.Center).Clip().Children(func() {
				m.renderDetailCell(row)
			})
		})
		ui.Row().FillWidth().Height(1).Background(colorBorder)
	})

	// Row context menu (disabled while exporting)
	if !m.isExporting {
		filepath := row.Filepath
		ui.ContextMenu(r.Element, func(menu *ui.MenuItems) {
			if menu.Item("打开文件").Clicked() {
				m.OpenFile(filepath)
			}
			if menu.Item("打开文件所在目录").Clicked() {
				m.OpenFileDirectory(filepath)
			}
		})
	}
}

func (m *Model) renderDetailCell(row *FileRow) {
	if row.ExportStage != "finish" {
		renderStatusChip("—", chipIdle)
		return
	}
	errs := row.ExportErrors
	if len(errs) > 1 {
		label := fmt.Sprintf("%d 个错误", len(errs))
		anchor := ui.Row().
			PadSides(3, 9, 3, 9).
			Radius(gfx.RadiusFull).
			Background(colorChipErrorBg).
			Hover(ui.Look{}.Background(colorChipErrorHover)).
			Items(ui.Center).
			Hit(ui.ID(), label).
			Children(func() {
				ui.Text(label).FontSize(11).Weight(gfx.WeightMedium).Color(colorChipErrorFg)
			})
		errList := errs
		card := &hovercard.Card{
			Anchor: anchor,
			Title:  "错误详情：",
			Body: func() {
				ui.TextSelectionArea(&m.errSelState).Children(func() {
					ui.Column().FillWidth().Gap(4).Children(func() {
						for i, msg := range errList {
							ui.Wrap(fmt.Sprintf("%d. %s", i+1, msg)).FontSize(12).Color(colorErrorItemText)
						}
					})
				})
			},
		}
		card.Side(hovercard.Left).Align(hovercard.Center).Width(380)
		hovercard.View(fmt.Sprintf("errors-%d", row.ID), card)
		return
	}

	msg := ""
	if len(errs) == 1 {
		msg = errs[0]
	}
	if msg == "" {
		renderStatusChip("—", chipIdle)
		return
	}
	switch row.ExportResult {
	case core.ExportResultSuccess:
		renderStatusChip(msg, chipReady)
	case core.ExportResultSkipped:
		renderStatusChip(msg, chipPending)
	default:
		renderStatusChip(msg, chipError)
	}
}

func renderStatusChip(text string, kind chipKind) ui.Box {
	var bg, fg gfx.Color
	switch kind {
	case chipReady:
		bg, fg = colorChipReadyBg, colorChipReadyFg
	case chipExporting:
		bg, fg = colorChipExportingBg, colorChipExportingFg
	case chipPending:
		bg, fg = colorChipPendingBg, colorChipPendingFg
	case chipError:
		bg, fg = colorChipErrorBg, colorChipErrorFg
	default:
		fg = colorText3
	}

	box := ui.Row().
		PadSides(3, 9, 3, 9).
		Radius(gfx.RadiusFull).
		Items(ui.Center).
		Justify(ui.Center)
	if bg.Alpha > 0 {
		box = box.Background(bg)
	}
	return box.Children(func() {
		ui.Text(text).FontSize(11).Weight(gfx.WeightMedium).Color(fg).Ellipsis().EllipsisTooltip(true)
	})
}
