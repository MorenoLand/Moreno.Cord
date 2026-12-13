package ui

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type tagState struct {
	tagServer, tagDraft client.GuildTag
	tagOnServer, tagOn  bool
	tagLoaded, tagAll   bool
	tagCustom, tagUsing bool
	tagName, tagPrimary, tagSecondary widget.Editor
	tagBar              layout.Widget
}

var badgeDefaults = []int{6, 0, 7, 8, 1, 2, 4, 5, 9, 3}

var badgePacks = []struct {
	feature string
	ids     []int
}{{"GUILD_TAGS_BADGE_PACK_PETS", []int{21, 22, 23, 24, 25}}, {"GUILD_TAGS_BADGE_PACK_FLEX", []int{26, 27, 28, 29, 30}}, {"GUILD_TAGS_BADGE_PACK_PLANT", []int{31, 32, 33, 34, 35}}, {"GUILD_TAGS_BADGE_PACK_CREEPY_CRAWLIES", []int{36, 37, 38, 39, 40}}}

var tagPalette = [][2]string{{"#ff1c90", "#ff7fc0"}, {"#ff8f1c", "#ffae77"}, {"#eebe1a", "#fffc7f"}, {"#32a070", "#57b59e"}, {"#32839a", "#71c2d9"}, {"#8a43ff", "#bd95ff"}, {"#9b3fe5", "#cc8dff"}, {"#942e8f", "#d46cb5"}, {"#d14242", "#ff8989"}, {"#814300", "#a88a6c"}, {"#717224", "#c3c3c3"}, {"#5d1d47", "#c58fbb"}, {"#222222", "#cccccc"}}

func (a *App) loadTag() {
	c, guild := a.client, a.settingsGuild
	a.tagLoaded, a.tagCustom = false, false
	a.tagBar = nil
	a.tagName.SingleLine, a.tagName.MaxLen, a.tagName.Filter = true, 4, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	a.tagPrimary.SingleLine, a.tagSecondary.SingleLine = true, true
	a.async(func() error {
		t, err := c.GuildTag(guild)
		using := c.TagAdopted(guild)
		a.post(func() {
			if guild != a.settingsGuild || a.serverTab != "Server Tag" {
				return
			}
			a.tagServer, a.tagDraft, a.tagOnServer, a.tagOn, a.tagUsing, a.tagLoaded = t, t, t.Tag != "", t.Tag != "", using, true
			a.tagName.SetText(t.Tag)
			a.tagPrimary.SetText(t.Primary)
			a.tagSecondary.SetText(t.Secondary)
		})
		return err
	})
}

func (a *App) tagUnlocked(g *discord.Guild, id int) bool {
	for _, p := range badgePacks {
		if slices.Contains(p.ids, id) {
			return slices.Contains(g.Features, discord.GuildFeature(p.feature))
		}
	}
	return true
}

func (a *App) tagPage(gtx layout.Context, guild discord.GuildID, g *discord.Guild, add func(layout.Widget), gap func(int)) {
	a.tagBar = nil
	if !a.tagLoaded {
		return
	}
	a.tagDraft.Tag = a.tagName.Text()
	if t := strings.TrimSpace(a.tagPrimary.Text()); a.tagCustom && t != a.tagDraft.Primary {
		a.tagDraft.Primary = t
	}
	if t := strings.TrimSpace(a.tagSecondary.Text()); a.tagCustom && t != a.tagDraft.Secondary {
		a.tagDraft.Secondary = t
	}
	d := &a.tagDraft
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, mutedColor, font.Normal, 6, "Create a tag that your server members can display next to their name! Anyone outside your server can view your Server Profile through the Server Tag and, if applications are enabled, they can apply to join.")
	})
	gap(16)
	add(a.switchRow(gtx, "tag/enable", "Enable Server Tag", "", a.tagOn, func() {
		a.tagOn = !a.tagOn
		if a.tagOn && d.Tag == "" && a.tagServer.Tag != "" {
			a.tagName.SetText(a.tagServer.Tag)
		}
	}))
	if !a.tagOn {
		a.tagFooter(guild)
		return
	}
	section := func(title string) {
		gap(24)
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Bold, 1, strings.ToUpper(title))
		})
		gap(8)
	}
	section("Choose Name")
	add(func(gtx layout.Context) layout.Dimensions {
		return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return badge(gtx, d.Badge, d.Primary, d.Secondary, 40) }),
					layout.Rigid(layout.Spacer{Width: 12}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						e := material.Editor(a.theme, &a.tagName, "WUMP")
						e.TextSize, e.Color, e.HintColor = 18, brightColor, mutedColor
						return e.Layout(gtx)
					}),
				)
			})
		})
	})
	gap(6)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 12, mutedColor, font.Medium, 2, "You may use max. 4 characters, alphabet (A–Z) and numbers (0–9).")
	})
	if a.tagOnServer && d.Tag != a.tagServer.Tag {
		gap(8)
		add(func(gtx layout.Context) layout.Dimensions {
			return background(gtx, rgb(0x2b2b30), 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, textColor, font.Medium, 4, "Updating your Server Tag will require all your members to manually reapply the tag to their profile. We do this to prevent abuse.")
				})
			})
		})
	}
	section("Choose Badge")
	ids := slices.Clone(badgeDefaults)
	locked := false
	for _, p := range badgePacks {
		for _, id := range p.ids {
			if a.tagUnlocked(g, id) {
				ids = append(ids, id)
			} else {
				locked = true
				if a.tagAll {
					ids = append(ids, id)
				}
			}
		}
	}
	cell := func(key string, selected, dim bool, click *widget.Clickable, w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
				size := image.Pt(gtx.Dp(48), gtx.Dp(48))
				edge, bg := color.NRGBA{}, railColor
				if selected {
					edge, bg = accentColor, activeColor
				} else if click.Hovered() {
					bg = hoverColor
				}
				gtx.Constraints = layout.Exact(size)
				return framed(gtx, edge, bg, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = size
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						if dim {
							defer paint.PushOpacity(gtx.Ops, 0.35).Pop()
						}
						return w(gtx)
					})
				})
			})
		}
	}
	for start := 0; start < len(ids); start += 8 {
		row := ids[start:min(start+8, len(ids))]
		add(func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, 0, len(row)*2)
			for _, id := range row {
				id := id
				click := a.part("tag/badge/" + string(rune('A'+id)))
				ok := a.tagUnlocked(g, id)
				if click.Clicked(gtx) && ok {
					d.Badge = id
					if badgeSides[id] < 2 {
						d.Secondary = ""
						a.tagSecondary.SetText("")
					}
				}
				children = append(children, layout.Rigid(cell("b", d.Badge == id, !ok, click, func(gtx layout.Context) layout.Dimensions { return badge(gtx, id, d.Primary, d.Secondary, 32) })), layout.Rigid(layout.Spacer{Width: 8}.Layout))
			}
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, children...) })
		})
	}
	if locked {
		toggle := a.part("tag/showall")
		if toggle.Clicked(gtx) {
			a.tagAll = !a.tagAll
		}
		add(func(gtx layout.Context) layout.Dimensions {
			label := "Show all badges"
			if a.tagAll {
				label = "Hide locked badges"
			}
			return clickable(gtx, toggle, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 13, linkColor, font.Medium, 1, label)
			})
		})
		gap(12)
		boost := a.part("tag/boost")
		if boost.Clicked(gtx) {
			a.openBoosts()
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, brightColor, font.Medium, 3, "Get access to more exclusive badges")
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.button(gtx, boost, "Unlock with Boosting")
						}),
					)
				})
			})
		})
	}
	section("Choose Colour")
	reset, custom := a.part("tag/reset"), a.part("tag/custom")
	if reset.Clicked(gtx) {
		d.Primary, d.Secondary = "", ""
		a.tagPrimary.SetText("")
		a.tagSecondary.SetText("")
	}
	if custom.Clicked(gtx) {
		a.tagCustom = !a.tagCustom
		if a.tagCustom && d.Primary == "" {
			d.Primary, d.Secondary = tagPalette[0][0], tagPalette[0][1]
			a.tagPrimary.SetText(d.Primary)
			a.tagSecondary.SetText(d.Secondary)
		}
	}
	add(func(gtx layout.Context) layout.Dimensions {
		var cells []layout.Widget
		for i, p := range tagPalette {
			i, p := i, p
			click := a.part("tag/pal/" + string(rune('A'+i)))
			if click.Clicked(gtx) {
				d.Primary, d.Secondary = p[0], p[1]
				a.tagPrimary.SetText(p[0])
				a.tagSecondary.SetText(p[1])
			}
			cells = append(cells, cell("p", d.Primary == p[0] && d.Secondary == p[1], false, click, func(gtx layout.Context) layout.Dimensions { return badge(gtx, d.Badge, p[0], p[1], 32) }))
		}
		cells = append(cells, cell("r", d.Primary == "" && d.Secondary == "", false, reset, func(gtx layout.Context) layout.Dimensions {
			return layout.Stack{Alignment: layout.Center}.Layout(gtx,
				layout.Stacked(func(gtx layout.Context) layout.Dimensions { return badge(gtx, d.Badge, "", "", 32) }),
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					return layout.SE.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "RefreshIcon", 12, brightColor) })
				}),
			)
		}))
		known := false
		for _, p := range tagPalette {
			known = known || d.Primary == p[0] && d.Secondary == p[1]
		}
		cells = append(cells, cell("c", d.Primary != "" && !known, false, custom, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "EyeDropperIcon", 20, brightColor) }))
		var rows []layout.FlexChild
		for start := 0; start < len(cells); start += 8 {
			var line []layout.FlexChild
			for _, c := range cells[start:min(start+8, len(cells))] {
				line = append(line, layout.Rigid(c), layout.Rigid(layout.Spacer{Width: 8}.Layout))
			}
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, line...) })
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
	if a.tagCustom {
		gap(4)
		add(a.text(13, true, "Custom Colors"))
		gap(6)
		hex := func(title string, e *widget.Editor, color string) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						c, _ := hexRGB(color)
						return dot(gtx, rgb(uint32(c[0])<<16|uint32(c[1])<<8|uint32(c[2])), 20)
					}),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Dp(70)
						return a.label(gtx, 13, textColor, font.Medium, 1, title)
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.field(gtx, material.Editor(a.theme, e, "#000000")) }),
				)
			}
		}
		add(hex("Primary", &a.tagPrimary, d.Primary))
		if badgeSides[d.Badge] >= 2 {
			gap(6)
			add(hex("Accent", &a.tagSecondary, d.Secondary))
		}
	}
	a.tagFooter(guild)
}

func (a *App) tagFooter(guild discord.GuildID) {
	d, s := a.tagDraft, a.tagServer
	d.Tag = strings.TrimSpace(d.Tag)
	if !a.tagOn {
		d = client.GuildTag{}
	}
	if a.tagOn == a.tagOnServer && (!a.tagOn || d == s) {
		return
	}
	save, reset, c := a.part("tag/save"), a.part("tag/revert"), a.client
	ok := !a.tagOn || d.Tag != ""
	a.tagBar = func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) && ok {
			a.async(func() error {
				var err error
				if a.tagOn {
					err = c.SaveGuildTag(guild, &d)
				} else {
					err = c.SaveGuildTag(guild, nil)
				}
				a.post(a.loadTag)
				return err
			})
		}
		if reset.Clicked(gtx) {
			a.loadTag()
		}
		return background(gtx, rgb(0x111214), 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, brightColor, font.Medium, 2, "Careful — you have unsaved changes!")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, reset, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 8, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, brightColor, font.Medium, 1, "Reset")
							})
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.button(gtx, save, "Save Changes")
					}),
				)
			})
		})
	}
}

func (a *App) tagChip(gtx layout.Context, t client.GuildTag) layout.Dimensions {
	return background(gtx, rgb(0x2b2b30), 4, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 4, Right: 4, Top: 1, Bottom: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return badge(gtx, t.Badge, t.Primary, t.Secondary, 12) }),
				layout.Rigid(layout.Spacer{Width: 3}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Bold, 1, t.Tag) }),
			)
		})
	})
}

func (a *App) tagMessage(gtx layout.Context, t client.GuildTag, text string) layout.Dimensions {
	me, err := a.client.Cabinet.Me()
	name, avatar := "", ""
	if err == nil {
		name, avatar = me.DisplayOrUsername(), me.AvatarURL()
	}
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, avatar, name, 40, 20) }),
		layout.Rigid(layout.Spacer{Width: 12}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, brightColor, font.Medium, 1, name) }),
						layout.Rigid(layout.Spacer{Width: 6}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tagChip(gtx, t) }),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Normal, 3, text) }),
			)
		}),
	)
}

func (a *App) tagPreview(gtx layout.Context, guild discord.GuildID) layout.Dimensions {
	if !a.tagLoaded || !a.tagOn {
		return layout.Dimensions{}
	}
	t, adopt := a.tagDraft, a.part("tag/adopt")
	if adopt.Clicked(gtx) && !a.tagUsing && a.tagOnServer {
		c := a.client
		a.async(func() error {
			err := c.AdoptTag(guild)
			a.post(func() { a.tagUsing = err == nil })
			return err
		})
	}
	card := func(w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(16).Layout(gtx, w)
			})
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(card(func(gtx layout.Context) layout.Dimensions { return a.tagMessage(gtx, t, "check out my tag!") })),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !a.tagOnServer {
				return layout.Dimensions{}
			}
			return card(func(gtx layout.Context) layout.Dimensions {
				note := "You don't have this Server Tag on your own profile yet. Would you like to adopt it?"
				if a.tagUsing {
					note = "You're currently using this Server Tag. This is how people will see you."
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Medium, 4, note) }),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.tagMessage(gtx, a.tagServer, "wow this looks so cool") }),
					layout.Rigid(layout.Spacer{Height: 12}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						if a.tagUsing {
							gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
							return background(gtx, activeColor, 4, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									l := material.Label(a.theme, 14, "Adopt Tag")
									l.Color, l.Alignment = mutedColor, text.Middle
									return l.Layout(gtx)
								})
							})
						}
						return a.button(gtx, adopt, "Adopt Tag")
					}),
				)
			})(gtx)
		}),
	)
}
