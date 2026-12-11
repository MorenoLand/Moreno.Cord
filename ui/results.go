package ui

import (
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

const pageSize = 25

type resultState struct {
	resultQuery             string
	resultTotal, resultPage int
	resultLoading, sorting  bool
}

func highlighted(spans []span, term *regexp.Regexp) []span {
	if term == nil {
		return spans
	}
	var out []span
	for _, s := range spans {
		if s.image != "" || s.block {
			out = append(out, s)
			continue
		}
		last := 0
		for _, m := range term.FindAllStringIndex(s.text, -1) {
			before, hit := s, s
			before.text, hit.text, hit.bg = s.text[last:m[0]], s.text[m[0]:m[1]], color.NRGBA{R: 240, G: 178, B: 50, A: 90}
			if before.text != "" {
				out = append(out, before)
			}
			out, last = append(out, hit), m[1]
		}
		if s.text = s.text[last:]; s.text != "" {
			out = append(out, s)
		}
	}
	return out
}

func searchTerm(query string) *regexp.Regexp {
	words := strings.Fields(filterToken.ReplaceAllString(query, ""))
	for i := range words {
		words[i] = regexp.QuoteMeta(words[i])
	}
	if len(words) == 0 {
		return nil
	}
	return regexp.MustCompile("(?i)" + strings.Join(words, "|"))
}

func (a *App) searchPage(page int) {
	c, id, channel, session, query := a.client, a.channel, a.channel, a.session, a.resultQuery
	sortBy, sortOrder := "timestamp", "desc"
	switch a.sort {
	case 1:
		sortOrder = "asc"
	case 2:
		sortBy, sortOrder = "relevance", ""
	}
	a.results, a.resultPage, a.resultTotal, a.resultLoading = nil, page, 0, true
	a.resultList.Position = layout.Position{}
	a.async(func() error {
		found, total, err := c.Find(id, query, sortBy, sortOrder, page*pageSize)
		a.post(func() {
			if session != a.session || channel != a.channel || query != a.resultQuery || page != a.resultPage {
				return
			}
			a.results, a.resultTotal, a.resultLoading = nil, total, false
			term := searchTerm(query)
			for _, m := range found {
				w := a.wrap(m)
				w.spans = highlighted(w.spans, term)
				a.results = append(a.results, w)
			}
		})
		return err
	})
}

func (a *App) resultPlace(id discord.ChannelID) string {
	ch, err := a.client.Cabinet.Channel(id)
	switch {
	case err != nil:
		return ""
	case ch.Type == discord.GroupDM || ch.Type == discord.DirectMessage:
		return "@ " + a.channelName
	}
	return "# " + ch.Name
}

func (a *App) chipButton(gtx layout.Context, c *widget.Clickable, icon, text string) layout.Dimensions {
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		return framed(gtx, borderColor, sideColor, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, icon, 15, textColor) }),
					layout.Rigid(layout.Spacer{Width: 6}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, font.Medium, 1, text) }),
				)
			})
		})
	})
}

func (a *App) resultsHeader(gtx layout.Context) layout.Dimensions {
	filters, sorting := a.part("results/filters"), a.part("results/sort")
	if filters.Clicked(gtx) {
		a.searching = true
		gtx.Execute(key.FocusCmd{Tag: &a.search})
	}
	if sorting.Clicked(gtx) {
		a.sorting = !a.sorting
		gtx.Execute(op.InvalidateCmd{})
	}
	count := strconv.Itoa(a.resultTotal) + " Results"
	switch {
	case a.resultLoading:
		count = "Searching…"
	case a.resultTotal == 1:
		count = "1 Result"
	}
	label := "Filters"
	if n := len(filterToken.FindAllString(a.resultQuery, -1)); n > 0 {
		label += " (" + strconv.Itoa(n) + ")"
	}
	parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 15, brightColor, font.SemiBold, 1, count)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.chipButton(gtx, filters, "FiltersHorizontalIcon", label)
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.chipButton(gtx, sorting, "ArrowsUpDownIcon", "Sort")
				}),
			)
		})
	})}
	if a.sorting {
		for i, name := range []string{"Newest", "Oldest", "Most Relevant"} {
			click := a.part("results/sort/" + strconv.Itoa(i))
			if click.Clicked(gtx) {
				a.sort, a.sorting = i, false
				a.post(func() { a.searchPage(0) })
			}
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return a.row(gtx, click, a.sort == i, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, name) })
			}))
		}
	}
	parts = append(parts, layout.Rigid(a.rule(1, dividerColor)))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}

func (a *App) resultCard(gtx layout.Context, i int) layout.Dimensions {
	m := a.results[i]
	card := a.part("results/card/" + m.ID.String())
	jump := a.part("results/jump/" + m.ID.String())
	if jumped, clicked := jump.Clicked(gtx), card.Clicked(gtx); jumped || clicked {
		channel, id := m.ChannelID, m.ID
		a.post(func() {
			if channel != a.channel {
				a.jump(client.Target{Guild: a.guild, Channel: channel})
			}
			a.seek(id)
		})
	}
	place := ""
	if i == 0 || a.results[i-1].ChannelID != m.ChannelID {
		place = a.resultPlace(m.ChannelID)
	}
	return layout.Inset{Left: 12, Right: 12, Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if place == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 4, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, brightColor, font.SemiBold, 1, place)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
				return card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					edge := borderColor
					if card.Hovered() {
						edge = menuEdge
					}
					dims := framed(gtx, edge, sideColor, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.face(gtx, m.Author.ID, client.AvatarURL(m.Author), client.UserName(m.Author), 40, "")
									})
								}),
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									picked := a.picked
									a.picked = false
									defer func() { a.picked = picked }()
									return a.messageBody(gtx, m, false)
								}),
							)
						})
					})
					if card.Hovered() || jump.Hovered() {
						record := op.Record(gtx.Ops)
						local := gtx
						local.Constraints.Min = image.Point{}
						size := jump.Layout(local, func(gtx layout.Context) layout.Dimensions {
							pointer.CursorPointer.Add(gtx.Ops)
							return background(gtx, activeColor, 6, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Left: 8, Right: 8, Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 12, brightColor, font.Medium, 1, "Jump")
								})
							})
						}).Size
						call := record.Stop()
						defer op.Offset(image.Pt(dims.Size.X-size.X-gtx.Dp(8), gtx.Dp(8))).Push(gtx.Ops).Pop()
						call.Add(gtx.Ops)
					}
					return dims
				})
			}),
		)
	})
}

func (a *App) resultPages(gtx layout.Context) layout.Dimensions {
	pages := min((a.resultTotal+pageSize-1)/pageSize, 9975/pageSize+1)
	if pages < 2 {
		return layout.Dimensions{}
	}
	var parts []layout.FlexChild
	button := func(name, text string, page int, active bool) {
		click := a.part("results/page/" + name)
		if click.Clicked(gtx) && page >= 0 && page < pages && page != a.resultPage {
			a.post(func() { a.searchPage(page) })
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					bg, fg := color.NRGBA{}, textColor
					if active {
						bg, fg = accentColor, brightColor
					}
					if page < 0 || page >= pages {
						fg = mutedColor
					}
					gtx.Constraints.Min = image.Point{}
					return background(gtx, bg, unit.Dp(14), func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 10, Right: 10, Top: 5, Bottom: 5}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, fg, font.SemiBold, 1, text) })
					})
				})
			})
		}))
	}
	button("previous", "‹ Previous", a.resultPage-1, false)
	first := max(min(a.resultPage-1, pages-3), 0)
	for i := first; i < min(first+3, pages); i++ {
		button(strconv.Itoa(i-first), strconv.Itoa(i+1), i, i == a.resultPage)
	}
	button("next", "Next ›", a.resultPage+1, false)
	return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Flex{Alignment: layout.Middle, Spacing: layout.SpaceSides}.Layout(gtx, parts...)
	})
}

func (a *App) resultsView(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.resultsHeader),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return a.resultList.Layout(gtx, len(a.results), a.resultCard)
		}),
		layout.Rigid(a.resultPages),
	)
}
