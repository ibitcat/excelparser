package gui

import (
	"excelparser/assets"
	"runtime"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

// NewAppConfig wires Model into a Viva app.Config suitable for both desktop.Run / app.RunCanvas
// and headless app.NewDriver tests.
func NewAppConfig(m *Model, delivery *app.Delivery) app.Config {
	page := ui.NewPage(ui.PageConfig{
		View:  m.page,
		Theme: &m.theme,
		Tree:  &m.tree,
	})
	return desktop.Configure(page, app.Config{
		Title:      "Excel 配置解析器",
		Class:      "excelparser",
		Icon:       assets.WindowIcon(),
		Width:      1024,
		Height:     768,
		MinWidth:   1024,
		MinHeight:  768,
		WindowMode: app.WindowTitled,
		ClearColor: appClearColor(),
		Delivery:   delivery,
	})
}

// Run starts the native Viva desktop window and blocks until it closes.
func Run() error {
	runtime.LockOSThread()

	var delivery app.Delivery
	var canvas gfx.Canvas

	model := NewModel(NewRealBackend(nil), &delivery)
	model.LoadInitial()
	defer model.FlushConfig()

	cfg := NewAppConfig(model, &delivery)
	return app.RunCanvas(cfg, &canvas)
}
