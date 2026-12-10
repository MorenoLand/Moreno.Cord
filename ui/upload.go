package ui

import (
	"errors"
	"image"
	"io"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type upload struct {
	channel    discord.ChannelID
	name, text string
	size       int64
	sent       atomic.Int64
	cancelled  atomic.Bool
}

type counted struct {
	io.ReadCloser
	to *upload
}

var errCancelled = errors.New("upload cancelled")

func (c counted) Read(p []byte) (int, error) {
	if c.to.cancelled.Load() {
		return 0, errCancelled
	}
	n, err := c.ReadCloser.Read(p)
	c.to.sent.Add(int64(n))
	return n, err
}

func newUpload(channel discord.ChannelID, text string, files []client.File) (*upload, []client.File) {
	u := &upload{channel: channel, text: text, name: files[0].Name}
	if len(files) > 1 {
		u.name = strconv.Itoa(len(files)) + " files"
	}
	wrapped := make([]client.File, len(files))
	for i, f := range files {
		if s, ok := f.Reader.(io.Seeker); ok {
			end, _ := s.Seek(0, io.SeekEnd)
			s.Seek(0, io.SeekStart)
			u.size += end
		}
		wrapped[i] = client.File{Name: f.Name, Reader: counted{f.Reader, u}}
	}
	return u, wrapped
}

func (a *App) uploadRows(gtx layout.Context) layout.Dimensions {
	var rows []layout.FlexChild
	for i, u := range a.uploads {
		if u.channel != a.channel {
			continue
		}
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.uploadRow(gtx, i, u) }))
	}
	if len(rows) > 0 {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(100 * time.Millisecond)})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) uploadRow(gtx layout.Context, i int, u *upload) layout.Dimensions {
	cancel := a.part("upload/" + strconv.Itoa(i))
	if cancel.Clicked(gtx) {
		u.cancelled.Store(true)
		a.post(func() { a.uploads = slices.DeleteFunc(a.uploads, func(o *upload) bool { return o == u }) })
	}
	return layout.Inset{Left: 16, Right: 16, Top: 8, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.avatar(gtx, a.selfAvatar, a.selfName, 40, 20)
			}),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, brightColor, font.Medium, 1, a.selfName)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if u.text == "" {
							return layout.Dimensions{}
						}
						return a.label(gtx, 15, mutedColor, font.Normal, 3, u.text)
					}),
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(430))
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return framed(gtx, borderColor, sideColor, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										size, fold := image.Pt(gtx.Dp(30), gtx.Dp(38)), gtx.Dp(10)
										fill(gtx, rgb(0xd3d6fd), size, gtx.Dp(4))
										defer op.Offset(image.Pt(size.X-fold, 0)).Push(gtx.Ops).Pop()
										fill(gtx, rgb(0x949cf7), image.Pt(fold, fold), gtx.Dp(2))
										return layout.Dimensions{Size: size}
									}),
									layout.Rigid(layout.Spacer{Width: 8}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 15, textColor, font.Normal, 1, u.name+" — "+fileSize(uint64(u.size)))
											}),
											layout.Rigid(layout.Spacer{Height: 6}.Layout),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												bar := image.Pt(gtx.Constraints.Max.X, gtx.Dp(8))
												fill(gtx, activeColor, bar, bar.Y/2)
												if u.size > 0 {
													fill(gtx, accentColor, image.Pt(int(int64(bar.X)*min(u.sent.Load(), u.size)/u.size), bar.Y), bar.Y/2)
												}
												return layout.Dimensions{Size: bar}
											}),
										)
									}),
									layout.Rigid(layout.Spacer{Width: 12}.Layout),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return clickable(gtx, cancel, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
									}),
								)
							})
						})
					}),
				)
			}),
		)
	})
}
