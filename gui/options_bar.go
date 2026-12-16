package gui

import "github.com/vivaui/viva/ui"

func (m *Model) renderOptionsBar() {
	disabled := m.isExporting

	ui.Column().FillWidth().Background(colorSurface2).Children(func() {
		ui.Row().FillWidth().PadSides(6, 18, 6, 18).Items(ui.Center).Gap(10).Children(func() {
			// Select All checkbox with indeterminate (Mixed) state
			selectAll := m.SelectAllChecked()
			indeterminate := m.SelectAllIndeterminate()
			allBox := ui.Checkbox(&selectAll, "全选").
				Mixed(indeterminate).
				Disabled(disabled || len(m.files) == 0)
			if allBox.Changed() {
				m.SetSelectAll(selectAll)
			}

			// Vertical separator
			ui.Row().Width(1).Height(13).Shrink(0).MarginSides(0, 4, 0, 4).Background(colorBorderDark)

			// Force export
			force := m.forceExport
			if ui.Checkbox(&force, "强制导出").Disabled(disabled).Changed() {
				m.SetForceExport(force)
			}

			// Compact output (mutually exclusive with Pretty output)
			compact := m.compactOutput
			if ui.Checkbox(&compact, "紧凑输出").Disabled(disabled).Changed() {
				m.SetCompactOutput(compact)
			}

			// Pretty JSON output (mutually exclusive with Compact output)
			pretty := m.prettyOutput
			if ui.Checkbox(&pretty, "JSON 美化").Disabled(disabled).Changed() {
				m.SetPrettyOutput(pretty)
			}
		})

		// Bottom border line
		ui.Row().FillWidth().Height(1).Background(colorBorder)
	})
}
