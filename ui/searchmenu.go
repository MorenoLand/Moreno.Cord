package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

type searchMenu struct {
	searching bool
	sort      int
}

var searchFilters = []struct{ icon, title, key, hint, insert string }{
	{"UserIcon", "From a specific user", "from:", " user", "from:"},
	{"TextIcon", "Sent in a specific channel", "in:", " channel", "in:"},
	{"AttachmentIcon", "Includes a specific type of data", "has:", " link, embed or file", "has:"},
	{"AtIcon", "Mentions a specific user", "mentions:", " user", "mentions:"},
	{"SettingsIcon", "More filters", "", "dates: before: or after: YYYY-MM-DD", "before:"},
}

func (a *App) runSearch(query string) {
	c, id := a.client, a.channel
	a.searching = false
	if query = strings.TrimSpace(query); query == "" {
		a.tab = panelMembers
		return
	}
	sortBy, sortOrder := "timestamp", "desc"
	switch a.sort {
	case 1:
		sortOrder = "asc"
	case 2:
		sortBy, sortOrder = "relevance", ""
	}
	a.tab = panelSearch
	a.loadResults(func() ([]discord.Message, error) { return c.Find(id, query, sortBy, sortOrder) })
}

func (a *App) searchView(gtx layout.Context) layout.Dimensions {
	if gtx.Source.Focused(&a.search) {
		a.searching = true
	}
	if !a.searching || !a.channel.IsValid() {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box := a.part("search/shade"), a.part("search/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.searching = false
		gtx.Execute(key.FocusCmd{})
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	var parts []layout.FlexChild
	row := func(name string, run func(), w layout.Widget) {
		click := a.part("search/" + name)
		if click.Clicked(gtx) {
			run()
			gtx.Execute(op.InvalidateCmd{})
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, w)
		}))
	}
	glyphed := func(name string, w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 18, mutedColor) }),
				layout.Rigid(layout.Spacer{Width: 12}.Layout),
				layout.Flexed(1, w),
			)
		}
	}
	if text := strings.TrimSpace(a.search.Text()); text != "" {
		row("run", func() { a.runSearch(text); gtx.Execute(key.FocusCmd{}) }, glyphed("MagnifyingGlassIcon", func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Medium, 1, "Search for "+text)
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Top: 8, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Medium, 1, "Sort By")
		})
	}))
	for i, label := range []string{"Newest", "Oldest", "Most Relevant"} {
		option := i
		click := a.part("search/sort/" + label)
		if click.Clicked(gtx) {
			a.sort = option
			if text := strings.TrimSpace(a.search.Text()); text != "" {
				a.runSearch(text)
				gtx.Execute(key.FocusCmd{})
			}
			gtx.Execute(op.InvalidateCmd{})
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, a.sort == option, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Medium, 1, label)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 16, accentColor, font.Normal, 1, radioMark(a.sort == option))
					}),
				)
			})
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Top: 8, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Medium, 1, "Filters")
		})
	}))
	for _, f := range searchFilters {
		row(f.title, func() {
			text := strings.TrimSpace(a.search.Text() + " " + f.insert)
			a.search.SetText(text)
			a.search.SetCaret(a.search.Len(), a.search.Len())
			gtx.Execute(key.FocusCmd{Tag: &a.search})
		}, glyphed(f.icon, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Medium, 1, f.title)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, mutedColor, font.Bold, 1, f.key) }),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, mutedColor, font.Normal, 1, f.hint)
						}),
					)
				}),
			)
		}))
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: image.Pt(size.X, 0)} })
	width := gtx.Dp(354)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt(size.X-width-gtx.Dp(10), gtx.Dp(48))).Push(gtx.Ops).Pop()
	box.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: dims.Size} })
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
