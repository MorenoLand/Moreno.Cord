package ui

import (
	"bytes"
	_ "embed"
	"image"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

//go:embed assets/icon.png
var logoData []byte

var logoImage = func() paint.ImageOp {
	img, _, _ := image.Decode(bytes.NewReader(logoData))
	return paint.NewImageOp(img)
}()

func logo(gtx layout.Context, size unit.Dp) layout.Dimensions {
	s := image.Pt(gtx.Dp(size), gtx.Dp(size))
	gtx.Constraints = layout.Exact(s)
	widget.Image{Src: logoImage, Fit: widget.Contain}.Layout(gtx)
	return layout.Dimensions{Size: s}
}
