package gui

import (
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
)

// Palette tokens matching the original Vue/Naive-UI Apple-inspired light style.
var (
	colorBlue            = gfx.RGB(0x00, 0x7A, 0xFF)
	colorBlueHover       = gfx.RGB(0x00, 0x66, 0xDD)
	colorBg              = gfx.RGB(0xF2, 0xF2, 0xF7)
	colorSurface         = gfx.RGB(0xFF, 0xFF, 0xFF)
	colorSurface2        = gfx.RGB(0xF8, 0xF8, 0xFA)
	colorBorder          = gfx.RGB(0xE5, 0xE5, 0xEA)
	colorBorderDark      = gfx.RGB(0xD1, 0xD1, 0xD6)
	colorText            = gfx.RGB(0x1C, 0x1C, 0x1E)
	colorText2           = gfx.RGB(0x3C, 0x3C, 0x3E)
	colorText3           = gfx.RGB(0x6E, 0x6E, 0x73)
	colorTableHeaderBg   = gfx.RGB(0xEE, 0xF2, 0xF7)
	colorTableHeaderText = gfx.RGB(0x3A, 0x4A, 0x5E)
	colorTableHeaderLine = gfx.RGB(0xD8, 0xE0, 0xEA)
	colorFilename        = gfx.RGB(0x25, 0x58, 0xA0)
	colorRowStripe       = gfx.RGBA(0x00, 0x00, 0x00, 0.018)
	colorRowHover        = gfx.RGBA(0x00, 0x7A, 0xFF, 0.04)

	// Status chip colors
	colorChipReadyBg     = gfx.RGBA(0x34, 0xC7, 0x59, 0.12)
	colorChipReadyFg     = gfx.RGB(0x1A, 0x7A, 0x32)
	colorChipExportingBg = gfx.RGBA(0x00, 0x7A, 0xFF, 0.10)
	colorChipExportingFg = gfx.RGB(0x00, 0x7A, 0xFF)
	colorChipPendingBg   = gfx.RGBA(0xFF, 0x95, 0x00, 0.10)
	colorChipPendingFg   = gfx.RGB(0x8A, 0x52, 0x00)
	colorChipErrorBg     = gfx.RGBA(0xFF, 0x3B, 0x30, 0.12)
	colorChipErrorHover  = gfx.RGBA(0xFF, 0x3B, 0x30, 0.20)
	colorChipErrorFg     = gfx.RGB(0xB2, 0x26, 0x1E)
	colorErrorItemText   = gfx.RGB(0x33, 0x33, 0x33)

	// Vector clear (X) icon for TextField action button.
	iconClear = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(7, 7),
			gfx.LineTo(17, 17),
			gfx.MoveTo(17, 7),
			gfx.LineTo(7, 17),
		},
	}
)

// AppTheme builds the customized light Viva theme matching the original UI tokens.
// Background stays white so TextField, MultiSelect, and Outline buttons render with crisp
// white surfaces while the page root container explicitly paints colorBg (#F2F2F7).
func AppTheme() gfx.Theme {
	t := gfx.LightTheme()
	t.Background = colorSurface
	t.Foreground = colorText
	t.Card = colorSurface
	t.CardForeground = colorText
	t.CardElevated = colorSurface
	t.Popover = colorSurface
	t.PopoverForeground = colorText
	t.Muted = colorSurface2
	t.MutedForeground = colorText3
	t.Border = colorBorder
	t.Input = colorBorderDark
	t.Hover = gfx.RGB(0xF5, 0xF5, 0xF7)
	t.Secondary = colorSurface
	t.SecondaryForeground = colorText
	t.Primary = colorBlue
	t.PrimaryForeground = colorSurface
	t.Selection = colorBlue
	t.SelectionForeground = colorSurface
	t.Accent = gfx.RGBA(0x00, 0x7A, 0xFF, 0.12)
	t.AccentForeground = colorBlue
	t.Ring = gfx.RGBA(0x00, 0x7A, 0xFF, 0.28)
	t.Success = gfx.RGB(0x34, 0xC7, 0x59)
	t.Warning = gfx.RGB(0xFF, 0x95, 0x00)
	t.Danger = gfx.RGB(0xFF, 0x3B, 0x30)
	t.Info = colorBlue

	t.Metrics.RadiusControl = 8
	t.Metrics.RadiusSurface = 8
	t.Metrics.ControlHeight = 28
	t.Metrics.FontSizeM = 12
	t.Metrics.FontSizeS = 11.5
	return t
}

func appClearColor() app.Color {
	return app.Color{
		Red:   float64(0xF2) / 255.0,
		Green: float64(0xF2) / 255.0,
		Blue:  float64(0xF7) / 255.0,
		Alpha: 1.0,
	}
}
