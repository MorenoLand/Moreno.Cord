package ui

import (
	"image"
	"image/color"
	"io"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type forms struct {
	partClicks              map[string]*widget.Clickable
	openSelect              string
	selectList, modalList   widget.List
	modal                   *client.Modal
	submitModal             func(map[string]string)
	copy                    string
	submitText, ringing     string
	modalFields             map[string]*widget.Editor
	modalShade, modalCard   widget.Clickable
	modalClose, modalSubmit widget.Clickable
}

func (a *App) part(key string) *widget.Clickable {
	if a.partClicks == nil {
		a.partClicks = map[string]*widget.Clickable{}
	}
	if a.partClicks[key] == nil {
		a.partClicks[key] = new(widget.Clickable)
	}
	return a.partClicks[key]
}

func (a *App) component(gtx layout.Context, m *message, c client.Component, key string) layout.Dimensions {
	children := func(gtx layout.Context, axis layout.Axis, list []client.Component) layout.Dimensions {
		var parts []layout.FlexChild
		for i, child := range list {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 4, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.component(gtx, m, child, key+"."+strconv.Itoa(i))
				})
			}))
		}
		return layout.Flex{Axis: axis, Alignment: layout.Start}.Layout(gtx, parts...)
	}
	switch c.Type {
	case 1:
		return children(gtx, layout.Horizontal, c.Components)
	case 2:
		return a.botButton(gtx, m, c, key)
	case 3, 5, 6, 7, 8:
		return a.selectMenu(gtx, m, c, key)
	case 9:
		return layout.Flex{}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return children(gtx, layout.Vertical, c.Components) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if c.Accessory == nil {
					return layout.Dimensions{}
				}
				return a.component(gtx, m, *c.Accessory, key+".a")
			}),
		)
	case 10:
		return a.rich(gtx, m, key, c.Content, 15)
	case 17:
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(520))
		return background(gtx, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return children(gtx, layout.Vertical, c.Components) })
		})
	}
	return children(gtx, layout.Vertical, c.Components)
}

func (a *App) botButton(gtx layout.Context, m *message, c client.Component, key string) layout.Dimensions {
	click := a.part(key)
	if click.Clicked(gtx) && !c.Disabled {
		if c.URL != "" {
			openURL(c.URL)
		} else {
			api, msg, guild := a.client, m.Message, m.GuildID
			a.async(func() error { return api.Press(msg, guild, c, nil) })
		}
	}
	bg := activeColor
	switch c.Style {
	case 1:
		bg = accentColor
	case 3:
		bg = rgb(0x248046)
	case 4:
		bg = rgb(0xda373c)
	}
	if c.Disabled {
		bg.A = 110
	}
	gtx.Constraints.Min = image.Point{}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 7, Bottom: 7, Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if c.Emoji == nil {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							if c.Emoji.ID == "" {
								return a.label(gtx, 14, brightColor, font.Normal, 1, c.Emoji.Name)
							}
							return a.avatar(gtx, "https://cdn.discordapp.com/emojis/"+c.Emoji.ID+".png?size=48", "", 18, 0)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, brightColor, font.Medium, 1, c.Label)
					}),
				)
			})
		})
	})
}

func (a *App) choices(c client.Component, guild discord.GuildID) []client.Choice {
	if c.Type == 3 {
		return c.Options
	}
	var list []client.Choice
	if c.Type == 5 || c.Type == 7 {
		members, _ := a.client.Cabinet.Members(guild)
		for _, member := range members {
			list = append(list, client.Choice{Label: a.client.AuthorName(guild, member.User), Value: member.User.ID.String()})
		}
	}
	if c.Type == 6 || c.Type == 7 {
		roles, _ := a.client.Cabinet.Roles(guild)
		for _, role := range roles {
			list = append(list, client.Choice{Label: "@" + role.Name, Value: role.ID.String()})
		}
	}
	if c.Type == 8 {
		channels, _ := a.client.Cabinet.Channels(guild)
		for _, channel := range channels {
			list = append(list, client.Choice{Label: "#" + channel.Name, Value: channel.ID.String()})
		}
	}
	return list
}

func (a *App) selectMenu(gtx layout.Context, m *message, c client.Component, key string) layout.Dimensions {
	id := m.ID.String() + "/" + key
	head := a.part(id)
	if head.Clicked(gtx) && !c.Disabled {
		if a.openSelect == id {
			a.openSelect = ""
		} else {
			a.openSelect = id
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(400))
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	text := c.Placeholder
	if text == "" {
		text = "Make a selection"
	}
	dims := clickable(gtx, head, func(gtx layout.Context) layout.Dimensions {
		return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, mutedColor, font.Normal, 1, text+"  ▾")
			})
		})
	})
	if a.openSelect != id {
		return dims
	}
	list := a.choices(c, m.GuildID)
	a.selectList.Axis = layout.Vertical
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(dims.Size.X, 0), Max: image.Pt(dims.Size.X, gtx.Dp(280))}
	record := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(0, dims.Size.Y+gtx.Dp(4))).Push(gtx.Ops)
	background(local, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.theme, &a.selectList).Layout(gtx, len(list), func(gtx layout.Context, i int) layout.Dimensions {
			choice := list[i]
			click := a.part(id + "/" + choice.Value)
			if click.Clicked(gtx) {
				a.openSelect = ""
				api, msg, guild := a.client, m.Message, m.GuildID
				a.async(func() error { return api.Press(msg, guild, c, []string{choice.Value}) })
				gtx.Execute(op.InvalidateCmd{})
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return a.twoLines(gtx, choice.Label, choice.Description, textColor)
			})
		})
	})
	offset.Pop()
	op.Defer(gtx.Ops, record.Stop())
	return dims
}

func (a *App) openModal(m client.Modal) {
	a.submitModal, a.submitText, a.ringing = nil, "Submit", ""
	a.modal, a.modalFields = &m, map[string]*widget.Editor{}
	var walk func([]client.Component)
	walk = func(list []client.Component) {
		for _, c := range list {
			if c.Component != nil {
				walk([]client.Component{*c.Component})
			}
			walk(c.Components)
			if c.CustomID != "" {
				e := &widget.Editor{SingleLine: c.Type != 4 || c.Style != 2}
				e.SetText(c.Value)
				a.modalFields[c.CustomID] = e
			}
		}
	}
	walk(m.Components)
}

func (a *App) modalView(gtx layout.Context) layout.Dimensions {
	if a.copy != "" {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(a.copy))})
		a.copy = ""
	}
	m := a.modal
	if m == nil {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.modalClose.Clicked(gtx) || a.modalShade.Clicked(gtx) {
		a.modal = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	if a.modalSubmit.Clicked(gtx) {
		values := map[string]string{}
		for id, e := range a.modalFields {
			values[id] = e.Text()
		}
		api, guild, form := a.client, a.guild, *m
		a.modal = nil
		if a.submitModal != nil {
			a.submitModal(values)
		} else if form.ID != "" {
			a.async(func() error { return api.SubmitModal(form, guild, values) })
		}
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	var rows []layout.Widget
	var walk func(list []client.Component, label string)
	walk = func(list []client.Component, label string) {
		for _, c := range list {
			if c.Component != nil {
				walk([]client.Component{*c.Component}, c.Label)
				continue
			}
			walk(c.Components, label)
			if c.Type == 10 {
				rows = append(rows, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Normal, 20, c.Content)
				})
			}
			e := a.modalFields[c.CustomID]
			if e == nil {
				continue
			}
			name := c.Label
			if name == "" {
				name = label
			}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					parts := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 13, brightColor, font.SemiBold, 2, name)
						}),
						layout.Rigid(layout.Spacer{Height: 6}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.field(gtx, material.Editor(a.theme, e, c.Placeholder))
						}),
					}
					for _, choice := range c.Options {
						click := a.part("modal/" + c.CustomID + "/" + choice.Value)
						if click.Clicked(gtx) {
							e.SetText(choice.Value)
						}
						parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.row(gtx, click, e.Text() == choice.Value, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Normal, 1, choice.Label)
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				})
			})
		}
	}
	walk(m.Components, "")
	fill(gtx, color.NRGBA{A: 170}, size, 0)
	a.modalShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	a.modalList.Axis = layout.Vertical
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(440), 0), Max: image.Pt(gtx.Dp(440), size.Y-gtx.Dp(80))}
		return a.modalCard.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, chatColor, 12, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 20, brightColor, font.Bold, 2, m.Title)
						}),
						layout.Rigid(layout.Spacer{Height: 16}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.Y = 0
							return material.List(a.theme, &a.modalList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Spacing: layout.SpaceStart}.Layout(gtx,
								layout.Rigid(material.Button(a.theme, &a.modalClose, "Cancel").Layout),
								layout.Rigid(layout.Spacer{Width: 8}.Layout),
								layout.Rigid(material.Button(a.theme, &a.modalSubmit, a.submitText).Layout),
							)
						}),
					)
				})
			})
		})
	})
}

func (a *App) replyLine(gtx layout.Context, m *message) layout.Dimensions {
	r := m.ReferencedMessage
	var path clip.Path
	path.Begin(gtx.Ops)
	x, y := float32(gtx.Dp(36)), float32(gtx.Dp(9))
	path.MoveTo(f32.Pt(-x, y+float32(gtx.Dp(11))))
	path.LineTo(f32.Pt(-x, y+float32(gtx.Dp(6))))
	path.QuadTo(f32.Pt(-x, y), f32.Pt(-x+float32(gtx.Dp(6)), y))
	path.LineTo(f32.Pt(-float32(gtx.Dp(4)), y))
	paint.FillShape(gtx.Ops, spoilerColor, clip.Stroke{Path: path.End(), Width: float32(gtx.Dp(2))}.Op())
	spans := []span{{text: "Click to see attachment", color: mutedColor}}
	if r.Type == discord.GuildMemberJoinMessage {
		line := joinLine(r.ID)
		spans = []span{{text: "→ " + line[0] + a.client.AuthorName(m.GuildID, r.Author) + line[1], color: mutedColor}}
	} else if len(r.Stickers) > 0 && r.Content == "" {
		spans = []span{{text: "Click to see sticker", color: mutedColor}}
	}
	if r.Content != "" && r.Type != discord.GuildMemberJoinMessage {
		quoted := *r
		quoted.GuildID = m.GuildID
		spans = markdown(a.client, quoted, "", map[string]bool{})
		for i := range spans {
			spans[i].block, spans[i].url = false, ""
			if spans[i].bg.A == 0 {
				spans[i].color = mutedColor
			}
			spans[i].text = strings.ReplaceAll(spans[i].text, "\n", " ")
		}
	}
	jump := a.part("reply/" + m.ID.String())
	if jump.Clicked(gtx) {
		target := r.ID
		a.post(func() { a.seek(target) })
		gtx.Execute(op.InvalidateCmd{})
	}
	line := func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.avatar(gtx, client.AvatarURL(r.Author), client.UserName(r.Author), 16, 8)
			}),
			layout.Rigid(layout.Spacer{Width: 4}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				name := a.client.AuthorName(m.GuildID, r.Author)
				if slices.ContainsFunc(m.Mentions, func(u discord.GuildUser) bool { return u.ID == r.Author.ID }) {
					name = "@" + name
				}
				color := brightColor
				if m.GuildID.IsValid() {
					if role := a.client.RoleLook(m.GuildID, r.Author.ID); role.Color != 0 {
						color = rgb(role.Color)
					}
				}
				gtx.Constraints.Min = image.Point{}
				return a.userName(gtx, r.Author.ID, name, 14, color, true, true)
			}),
			layout.Rigid(layout.Spacer{Width: 6}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				defer clip.Rect{Max: image.Pt(gtx.Constraints.Max.X, gtx.Sp(22))}.Push(gtx.Ops).Pop()
				return a.flow(gtx, 14, 16, 1, spans, nil, nil)
			}),
		)
	}
	return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return clickable(gtx, jump, line) })
}
