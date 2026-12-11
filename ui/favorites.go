package ui

import (
	"image"
	"image/color"
	"maps"
	"slices"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
)

type favorites struct {
	favoritesOpen, hideSuggested                   bool
	favoriteClick, favoriteAdd, favoritePlus, hide widget.Clickable
	suggested                                      []discord.ChannelID
	favoriteContext                                bool
	favoriteAt                                     image.Point
	favoriteShade                                  widget.Clickable
}

var iconStar = icon(icons.ToggleStar)

func (a *App) openFavorites() {
	a.openChannel(0)
	a.favoritesOpen, a.discoverOpen, a.hideSuggested = true, false, false
	a.guild, a.channels, a.guildName = 0, nil, "Favorites"
	visited := slices.SortedFunc(maps.Keys(a.prefs.Visits), func(x, y discord.ChannelID) int { return a.prefs.Visits[y] - a.prefs.Visits[x] })
	c := a.client
	go func() {
		direct, _ := c.DirectChannels()
		a.post(func() {
			for _, ch := range direct {
				visited = append(visited, ch.ID)
			}
			a.suggested = nil
			for _, id := range visited {
				if _, err := c.Cabinet.Channel(id); err == nil && !slices.Contains(a.suggested, id) && !slices.Contains(a.prefs.Favorites, id) && len(a.suggested) < 4 {
					a.suggested = append(a.suggested, id)
				}
			}
		})
	}()
}

func (a *App) favoritesMenu(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.favoriteShade.Clicked(gtx) {
		a.favoriteContext = false
		gtx.Execute(op.InvalidateCmd{})
	}
	if !a.favoriteContext {
		return layout.Dimensions{}
	}
	a.favoriteShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	hide, reset := a.part("favorites/hide"), a.part("favorites/reset")
	if hide.Clicked(gtx) {
		a.favoriteContext, a.prefs.HideFavorites = false, true
		a.prefs.save()
		if a.favoritesOpen {
			a.post(func() { a.selectGuild(0) })
		}
	}
	if reset.Clicked(gtx) {
		a.favoriteContext, a.prefs.Favorites = false, nil
		a.prefs.save()
	}
	row := func(c *widget.Clickable, name, label string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 18, alertColor) }),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, alertColor, font.Medium, 1, label) }),
					)
				})
			})
		})
	}
	defer op.Offset(image.Pt(a.favoriteAt.X, max(a.favoriteAt.Y-gtx.Dp(32), 0))).Push(gtx.Ops).Pop()
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(200), 0), Max: image.Pt(gtx.Dp(200), size.Y)}
	framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row(hide, "EyeSlashIcon", "Hide Favorites"), row(reset, "TrashIcon", "Reset Favorites"))
		})
	})
	return layout.Dimensions{Size: size}
}

func (a *App) openFavorite(id discord.ChannelID) {
	if ch, err := a.client.Cabinet.Channel(id); err == nil {
		a.openChannel(0)
		a.guild = ch.GuildID
		if ch.GuildID.IsValid() {
			a.client.MemberState.Subscribe(ch.GuildID)
		}
		a.openChannel(id)
	}
}

func (a *App) toggleFavorite(id discord.ChannelID) {
	if i := slices.Index(a.prefs.Favorites, id); i >= 0 {
		a.prefs.Favorites = slices.Delete(a.prefs.Favorites, i, i+1)
	} else {
		a.prefs.Favorites = append(a.prefs.Favorites, id)
	}
	a.suggested = slices.DeleteFunc(a.suggested, func(s discord.ChannelID) bool { return s == id })
	a.prefs.save()
}

func (a *App) channelInfo(id discord.ChannelID) (name, sub, image string, ok bool) {
	ch, err := a.client.Cabinet.Channel(id)
	if err != nil {
		return "", "", "", false
	}
	name = ch.Name
	if g, err := a.client.Cabinet.Guild(ch.GuildID); ch.GuildID.IsValid() && err == nil {
		return name, g.Name, g.IconURLWithType(discord.PNGImage) + "?size=80", true
	}
	if len(ch.DMRecipients) > 0 {
		u := ch.DMRecipients[0]
		if name == "" {
			name = a.client.Name(u)
		}
		return name, u.Username, client.AvatarURL(u), true
	}
	return name, "", "", true
}

func (a *App) favoriteColumn(gtx layout.Context) layout.Dimensions {
	if a.hide.Clicked(gtx) {
		a.hideSuggested = true
	}
	if a.favoritePlus.Clicked(gtx) || a.favoriteAdd.Clicked(gtx) {
		a.hideSuggested = false
		gtx.Execute(op.InvalidateCmd{})
	}
	entry := func(id discord.ChannelID, add bool) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			name, sub, img, ok := a.channelInfo(id)
			if !ok {
				return layout.Dimensions{}
			}
			open, toggle := a.part("favorite/"+id.String()), a.part("favorite+"+id.String())
			if open.Clicked(gtx) {
				a.post(func() { a.openFavorite(id) })
			}
			if toggle.Clicked(gtx) {
				a.post(func() { a.toggleFavorite(id) })
			}
			return a.row(gtx, open, a.channel == id, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, img, name, 32, 16) }),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, name) }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Normal, 1, sub) }),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if !add {
							return layout.Dimensions{}
						}
						return clickable(gtx, toggle, func(gtx layout.Context) layout.Dimensions {
							return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Left: 14, Right: 14, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return a.label(gtx, 13, brightColor, font.Medium, 1, "Add")
								})
							})
						})
					}),
				)
			})
		})
	}
	return column(gtx, a.sideWidth(), railColor, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, dividerColor, image.Pt(1, gtx.Constraints.Max.Y), 0)
		fill(gtx, dividerColor, image.Pt(gtx.Constraints.Max.X, 1), 0)
		parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 16, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 15, brightColor, font.Bold, 1, "Favorites")
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return iconButton(gtx, &a.favoritePlus, iconPlus, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, railColor, false)
						}),
					)
				})
			})
		}), layout.Rigid(layout.Spacer{Height: 8}.Layout)}
		if len(a.suggested) > 0 && !a.hideSuggested {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 16, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 12, mutedColor, font.Medium, 1, "Suggested Channels")
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return iconButton(gtx, &a.hide, iconClose, image.Pt(gtx.Dp(24), gtx.Dp(24)), 16, railColor, false)
						}),
					)
				})
			}))
			for _, id := range a.suggested {
				parts = append(parts, entry(id, true))
			}
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					fill(gtx, dividerColor, image.Pt(gtx.Constraints.Max.X, 1), 0)
					return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 1)}
				})
			}))
		}
		for _, id := range a.prefs.Favorites {
			parts = append(parts, entry(id, false))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	})
}

func (a *App) favoriteEmpty(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	centered := func(size unit.Sp, color color.NRGBA, weight font.Weight, s string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Label(a.theme, size, s)
			l.Alignment, l.Font.Weight, l.Color = text.Middle, weight, color
			return layout.Inset{Bottom: 12}.Layout(gtx, l.Layout)
		})
	}
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min, gtx.Constraints.Max.X = image.Pt(gtx.Dp(340), 0), gtx.Dp(340)
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(96), gtx.Dp(96)))
				return iconStar.Layout(gtx, rgb(0xe86fd0))
			}),
			layout.Rigid(layout.Spacer{Height: 20}.Layout),
			centered(20, brightColor, font.Bold, "Your favorite conversations, all in one place."),
			centered(14, textColor, font.Normal, "Bring your most-used channels and DMs together for quick access."),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, &a.favoriteAdd, func(gtx layout.Context) layout.Dimensions {
					return background(gtx, accentColor, 8, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 18, Right: 18, Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, brightColor, font.Medium, 1, "+  Add to Favorites")
						})
					})
				})
			}),
		)
	})
	return layout.Dimensions{Size: size}
}
