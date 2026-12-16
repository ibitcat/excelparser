package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	_ "image/png"

	"github.com/vivaui/viva/app"
)

//go:embed appicon.png
var appIconPNG []byte

// WindowIcon decodes the embedded PNG into a square RGBA app.WindowIcon.
// Returns a zero WindowIcon if decoding fails or the image is non-square.
func WindowIcon() app.WindowIcon {
	img, _, err := image.Decode(bytes.NewReader(appIconPNG))
	if err != nil {
		return app.WindowIcon{}
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || w != h {
		return app.WindowIcon{}
	}
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return app.WindowIcon{
		Size: w,
		RGBA: rgba.Pix,
	}
}
