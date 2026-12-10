package ui

import (
	"fmt"
	"image"
	"path"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

func fileSize(n uint64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.2f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.2f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d bytes", n)
}

func (a *App) fileCard(gtx layout.Context, file discord.Attachment) layout.Dimensions {
	open, download := a.part("file/"+string(file.URL)), a.part("download/"+string(file.URL))
	if open.Clicked(gtx) || download.Clicked(gtx) {
		openURL(string(file.URL))
	}
	width := min(gtx.Constraints.Max.X, gtx.Dp(432))
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Constraints.Max.Y)}
	return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(30), gtx.Dp(40))
					fill(gtx, rgb(0xd3d6fd), size, gtx.Dp(4))
					defer op.Offset(image.Pt(0, gtx.Dp(22))).Push(gtx.Ops).Pop()
					gtx.Constraints = layout.Exact(image.Pt(size.X, gtx.Dp(16)))
					kind := strings.ToUpper(strings.TrimPrefix(path.Ext(file.Filename), "."))
					layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 9, accentColor, font.Bold, 1, kind[:min(len(kind), 4)])
					})
					return layout.Dimensions{Size: image.Pt(size.X, size.Y-gtx.Dp(22))}
				}),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, open, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 16, linkColor, font.Normal, 1, file.Filename)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 12, mutedColor, font.Normal, 1, fileSize(file.Size))
						}),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.glyphButton(gtx, download, "DownloadIcon", "Download", false)
				}),
			)
		})
	})
}
