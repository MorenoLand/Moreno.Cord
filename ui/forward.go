package ui

import (
	"image"
	"slices"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const forwardLimit = 5

type forwarding struct {
	forwardFrom *discord.Message
	forwardTo   []discord.ChannelID
	forwardFind widget.Editor
	forwardNote widget.Editor
	forwardList widget.List
}

func (a *App) forwardDialog(m *message) {
	from := m.Message
	a.message = nil
	a.forwardFrom, a.forwardTo = &from, nil
	a.forwardFind.SingleLine, a.forwardNote.SingleLine, a.forwardList.Axis = true, true, layout.Vertical
	a.forwardFind.SetText("")
	a.forwardNote.SetText("")
}

func (a *App) forwardSummary(m discord.Message) string {
	if e := a.client.Extra(m.ID); e.Forwarded != nil {
		m = *e.Forwarded
	}
	count := func(n int, one, many string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + many
	}
	images, videos := 0, 0
	for _, f := range m.Attachments {
		switch {
		case strings.HasPrefix(f.ContentType, "image/"):
			images++
		case strings.HasPrefix(f.ContentType, "video/"):
			videos++
		}
	}
	switch {
	case len(m.Attachments) == 0:
		return ""
	case images > 0 && videos > 0:
		return count(images, "image", "images") + ", " + count(videos, "video", "videos")
	case videos == len(m.Attachments):
		return count(videos, "video", "videos")
	case images == len(m.Attachments):
		return count(images, "image", "images")
	}
	return count(len(m.Attachments), "file", "files")
}

func (a *App) forwardView(gtx layout.Context) layout.Dimensions {
	if a.forwardFrom == nil {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	closer, send, shade, box := a.part("forward/close"), a.part("forward/send"), a.part("forward/shade"), a.part("forward/box")
	box.Clicked(gtx)
	close := func() { a.forwardFrom = nil; gtx.Execute(op.InvalidateCmd{}) }
	if closer.Clicked(gtx) || shade.Clicked(gtx) {
		close()
		return layout.Dimensions{}
	}
	from, c := *a.forwardFrom, a.client
	if send.Clicked(gtx) && len(a.forwardTo) > 0 {
		to, note := slices.Clone(a.forwardTo), a.forwardNote.Text()
		close()
		a.async(func() error { return c.ForwardTo(from, to, note) })
		return layout.Dimensions{}
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	list := c.Destinations(a.forwardFind.Text())
	slices.SortStableFunc(list, func(x, y client.Destination) int {
		return b2i(slices.Contains(a.forwardTo, y.ID)) - b2i(slices.Contains(a.forwardTo, x.ID))
	})
	subtitle := "Select where you want to share this message."
	if len(a.forwardTo) >= forwardLimit {
		subtitle = "Maximum " + strconv.Itoa(forwardLimit) + " places at once."
	}
	label := "Send"
	if n := len(a.forwardTo); n > 1 {
		label = "Send (" + strconv.Itoa(n) + ")"
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Exact(image.Pt(min(gtx.Dp(480), size.X), min(gtx.Dp(740), size.Y-gtx.Dp(48))))
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 24, Left: 24, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{}.Layout(gtx, layout.Flexed(1, a.text(20, true, "Forward To")), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 24, mutedColor) })
									}))
								}),
								layout.Rigid(layout.Spacer{Height: 8}.Layout),
								layout.Rigid(a.text(15, false, subtitle)),
								layout.Rigid(layout.Spacer{Height: 20}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.field(gtx, material.Editor(a.theme, &a.forwardFind, "Search"))
								}),
								layout.Rigid(layout.Spacer{Height: 12}.Layout),
							)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if len(list) == 0 {
							return layout.Center.Layout(gtx, a.text(14, false, "We searched far and wide. Unfortunately, no results were found."))
						}
						l := material.List(a.theme, &a.forwardList)
						l.AnchorStrategy = material.Overlay
						return layout.Inset{Left: 16, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return l.Layout(gtx, len(list), func(gtx layout.Context, i int) layout.Dimensions { return a.forwardRow(gtx, list[i]) })
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						fill(gtx, dividerColor, image.Pt(gtx.Constraints.Max.X, 1), 0)
						return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 1)}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.forwardPreview(gtx, from) }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									var slow []string
									for _, d := range c.Destinations("") {
										if d.Slowmode && slices.Contains(a.forwardTo, d.ID) {
											slow = append(slow, d.Name)
										}
									}
									if len(slow) == 0 || strings.TrimSpace(a.forwardNote.Text()) == "" {
										return layout.Dimensions{}
									}
									word := "channel"
									if len(slow) > 1 {
										word += "s"
									}
									return layout.Inset{Top: 8}.Layout(gtx, a.text(13, false, "The message you added will not be sent to slowmode "+word+": "+strings.Join(slow, ", ")))
								}),
								layout.Rigid(layout.Spacer{Height: 12}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return a.field(gtx, material.Editor(a.theme, &a.forwardNote, "Add an optional message..."))
										}),
										layout.Rigid(layout.Spacer{Width: 8}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if len(a.forwardTo) == 0 {
												gtx = gtx.Disabled()
											}
											return clickable(gtx, send, func(gtx layout.Context) layout.Dimensions {
												bg := accentColor
												if len(a.forwardTo) == 0 {
													bg.A = 120
												}
												return background(gtx, bg, 6, func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
														return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
															layout.Rigid(func(gtx layout.Context) layout.Dimensions {
																return a.label(gtx, 14, brightColor, font.Medium, 1, label)
															}),
															layout.Rigid(layout.Spacer{Width: 6}.Layout),
															layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "SendMessageIcon", 16, brightColor) }),
														)
													})
												})
											})
										}),
									)
								}),
							)
						})
					}),
				)
			})
		})
	})
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (a *App) forwardPreview(gtx layout.Context, m discord.Message) layout.Dimensions {
	source := m
	if e := a.client.Extra(m.ID); e.Forwarded != nil {
		source = *e.Forwarded
	}
	text := strings.TrimSpace(source.Content)
	extra := a.forwardSummary(m)
	record := op.Record(gtx.Ops)
	dims := layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if text == "" {
					return layout.Dimensions{}
				}
				return a.label(gtx, 15, textColor, font.Normal, 3, text)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if extra == "" {
					return layout.Dimensions{}
				}
				return a.label(gtx, 14, mutedColor, font.Medium, 1, extra)
			}),
		)
	})
	call := record.Stop()
	fill(gtx, dividerColor, image.Pt(gtx.Dp(4), dims.Size.Y), gtx.Dp(2))
	call.Add(gtx.Ops)
	return dims
}

func (a *App) forwardRow(gtx layout.Context, d client.Destination) layout.Dimensions {
	click, on := a.part("forward/"+d.ID.String()), slices.Contains(a.forwardTo, d.ID)
	if click.Clicked(gtx) {
		if on {
			a.forwardTo = slices.DeleteFunc(a.forwardTo, func(id discord.ChannelID) bool { return id == d.ID })
		} else if len(a.forwardTo) < forwardLimit {
			a.forwardTo = append(a.forwardTo, d.ID)
			a.forwardFind.SetText("")
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if d.Server {
					dims := a.avatar(gtx, d.Icon, d.Sub, 32, 16)
					defer op.Offset(image.Pt(gtx.Dp(20), gtx.Dp(20))).Push(gtx.Ops).Pop()
					fill(gtx, sideColor, image.Pt(gtx.Dp(14), gtx.Dp(14)), gtx.Dp(7))
					layout.UniformInset(2).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "TextIcon", 10, mutedColor) })
					return dims
				}
				if d.Group {
					return a.avatar(gtx, d.Icon, d.Name, 32, 16)
				}
				return a.face(gtx, d.User, d.Icon, d.Name, 32, d.Status)
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if d.Server {
					return a.twoLines(gtx, "# "+d.Name, d.Sub, brightColor)
				}
				return a.twoLines(gtx, d.Name, d.Sub, brightColor)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.checkbox(gtx, on) }),
		)
	})
}
