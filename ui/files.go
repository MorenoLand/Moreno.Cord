package ui

import (
	"fmt"
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/widget"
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
	if lang, ok := previewKind(file); ok {
		return a.previewCard(gtx, file, lang)
	}
	open, download := a.part("file/"+string(file.URL)), a.part("download/"+string(file.URL))
	if open.Clicked(gtx) || download.Clicked(gtx) {
		openURL(string(file.URL))
	}
	width := min(gtx.Constraints.Max.X, gtx.Dp(432))
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Constraints.Max.Y)}
	surface := a.part("filecard/" + string(file.URL))
	surface.Clicked(gtx)
	return surface.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(30), gtx.Dp(40))
						if p := a.images.get(fileIcon(file.Filename, file.ContentType)); p.ready {
							local := gtx
							local.Constraints = layout.Exact(size)
							widget.Image{Src: p.frame(local), Fit: widget.Contain, Position: layout.Center}.Layout(local)
						}
						return layout.Dimensions{Size: size}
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
						if !surface.Hovered() && !download.Hovered() {
							return layout.Dimensions{Size: image.Pt(gtx.Dp(36), gtx.Dp(32))}
						}
						return a.glyphButton(gtx, download, "DownloadIcon", "Download", false)
					}),
				)
			})
		})
	})
}
