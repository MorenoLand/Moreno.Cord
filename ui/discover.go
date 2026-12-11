package ui

import (
	"image"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type discover struct {
	appDirectory
	discoverOpen, discoverBusy bool
	discoverClick              widget.Clickable
	discoverSearch             widget.Editor
	discoverList               widget.List
	listings                   []client.Listing
	discoverQuery              string
}

func (a *App) openDiscover() {
	a.openChannel(0)
	a.favoritesOpen, a.discoverOpen = false, true
	a.guild, a.channels, a.guildName = 0, nil, "Discover"
	a.discoverSearch.SingleLine, a.discoverSearch.Submit, a.discoverList.Axis = true, true, layout.Vertical
	a.appsPage = true
	a.loadApps()
}

func (a *App) loadListings(query string) {
	a.discoverBusy, a.discoverQuery = true, query
	c, session := a.client, a.session
	go func() {
		list, err := c.Discover(query, 0)
		a.post(func() {
			if session != a.session || query != a.discoverQuery {
				return
			}
			a.discoverBusy, a.listings, a.discoverList.Position = false, list, layout.Position{}
			if err != nil {
				a.chatError = err.Error()
			}
		})
	}()
}

func (a *App) discoverColumn(gtx layout.Context) layout.Dimensions {
	return column(gtx, a.sideWidth(), railColor, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, dividerColor, image.Pt(1, gtx.Constraints.Max.Y), 0)
		fill(gtx, dividerColor, image.Pt(gtx.Constraints.Max.X, 1), 0)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, brightColor, font.Bold, 1, "Discover")
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.discoverTab(gtx, "Apps", "AppsIcon", a.appsPage, func() { a.appsPage = true; a.loadApps() })
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.discoverTab(gtx, "Servers", "ServerIcon", !a.appsPage, func() { a.appsPage = false; a.loadListings(a.discoverQuery) })
			}),
		)
	})
}

func (a *App) discoverTab(gtx layout.Context, label, name string, active bool, open func()) layout.Dimensions {
	click := a.part("discover/" + label)
	if click.Clicked(gtx) {
		a.post(open)
	}
	return a.row(gtx, click, active, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
				return glyph(gtx, name, 22, textColor)
			}),
			layout.Rigid(layout.Spacer{Width: 14}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Medium, 1, label) }),
		)
	})
}

func (a *App) discoverView(gtx layout.Context) layout.Dimensions {
	if a.appsPage {
		return a.appsView(gtx)
	}
	size := gtx.Constraints.Max
	for {
		e, ok := a.discoverSearch.Update(gtx)
		if !ok {
			break
		}
		if s, ok := e.(widget.SubmitEvent); ok {
			a.loadListings(s.Text)
		}
	}
	const wide = 3
	columns := max(1, min(wide, gtx.Constraints.Max.X/gtx.Dp(260)))
	rows := (len(a.listings) + columns - 1) / columns
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return background(gtx, inputColor, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						editor := material.Editor(a.theme, &a.discoverSearch, "Explore communities")
						editor.Color, editor.HintColor, editor.TextSize = textColor, mutedColor, 14
						return editor.Layout(gtx)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: 16}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if a.discoverBusy || len(a.listings) == 0 {
					message := "No communities found"
					if a.discoverBusy {
						message = "Loading…"
					}
					return a.label(gtx, 14, mutedColor, font.Normal, 1, message)
				}
				return material.List(a.theme, &a.discoverList).Layout(gtx, rows, func(gtx layout.Context, row int) layout.Dimensions {
					var cards []layout.FlexChild
					for i := row * columns; i < (row+1)*columns; i++ {
						cards = append(cards, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							if i >= len(a.listings) {
								return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
							}
							return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.listingCard(gtx, a.listings[i]) })
						}))
					}
					return layout.Flex{}.Layout(gtx, cards...)
				})
			}),
		)
	})
	return layout.Dimensions{Size: size}
}

func (a *App) listingCard(gtx layout.Context, l client.Listing) layout.Dimensions {
	click := a.part("listing/" + l.ID.String())
	if click.Clicked(gtx) {
		if _, err := a.client.Cabinet.Guild(l.ID); err == nil {
			a.post(func() { a.selectGuild(l.ID) })
		} else {
			c := a.client
			a.async(func() error { return c.JoinListing(l, a.solveCaptcha) })
		}
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, sideColor, 12, func(gtx layout.Context) layout.Dimensions {
			width, height := gtx.Constraints.Max.X, gtx.Dp(280)
			gtx.Constraints = layout.Exact(image.Pt(width, height))
			banner := image.Pt(width, gtx.Dp(120))
			fill(gtx, activeColor, banner, gtx.Dp(12))
			if url := l.CoverURL(); url != "" {
				if p := a.images.get(url); p.ready {
					a.cover(gtx, p, banner)
				}
			}
			layout.Inset{Left: 16, Right: 16, Top: 96, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, l.IconURL(), l.Name, 48, 12) }),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, brightColor, font.Bold, 1, l.Name) }),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, mutedColor, font.Normal, 3, l.Description)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 12, textColor, font.Normal, 1, strconv.Itoa(l.Online)+" Online  ·  "+strconv.Itoa(l.Members)+" Members")
					}),
				)
			})
			return layout.Dimensions{Size: image.Pt(width, height)}
		})
	})
}
