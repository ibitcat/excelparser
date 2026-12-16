package gui

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func (m *Model) renderStatusBar() {
	ui.Column().FillWidth().Background(colorSurface).Children(func() {
		// Top border line
		ui.Row().FillWidth().Height(1).Background(colorBorder)

		ui.Row().FillWidth().PadSides(6, 18, 6, 18).Items(ui.Center).Children(func() {
			renderStatusMetric("文件数量", formatCount(m.TotalCount()), true)
			renderStatusSep()
			renderStatusMetric("有变化", formatCount(m.ChangedCount()), false)
			renderStatusSep()
			renderStatusMetric("已勾选", formatCount(m.SelectedCount()), false)
			renderStatusSep()

			ui.Row().PadSides(0, 12, 0, 12).Items(ui.Center).Children(func() {
				txt := ui.Text(m.statusText).FontSize(11.5)
				if m.isExporting {
					txt.Color(colorBlue).Weight(gfx.WeightMedium)
				} else {
					txt.Color(colorText2)
				}
			})
		})
	})
}

func renderStatusMetric(label, count string, first bool) {
	padLeft := float32(12)
	if first {
		padLeft = 0
	}
	ui.Row().PadSides(0, 12, 0, padLeft).Items(ui.Center).Gap(5).Children(func() {
		ui.Text(label).FontSize(11.5).Color(colorText3)
		ui.Text(count).FontSize(11.5).Bold().Color(colorText)
	})
}

func renderStatusSep() {
	ui.Row().Width(1).Height(12).Shrink(0).Background(colorBorderDark)
}
