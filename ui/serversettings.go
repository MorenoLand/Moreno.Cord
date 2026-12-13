package ui

import (
	"image"
	"image/color"
	"io"
	"strconv"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type serverPage struct{ title, icon, group string }

var serverPages = []serverPage{{"Server Profile", "", ""}, {"Server Tag", "", ""}, {"Engagement", "", ""}, {"Boost Perks", "", ""}, {"Emoji", "", "Expression"}, {"Stickers", "", ""}, {"Soundboard", "", ""}, {"Members", "", "People"}, {"Roles", "", ""}, {"Invites", "", ""}, {"Access", "", ""}, {"Integrations", "", "Apps"}, {"App Directory", "", ""}, {"Safety Setup", "", "Moderation"}, {"Audit Log", "", ""}, {"Bans", "", ""}, {"Community Overview", "", "-"}, {"Onboarding", "", ""}, {"Server Insights", "", ""}, {"Server Web Page", "", ""}, {"Server Template", "", "-"}}

type serverSettings struct {
	settingsGuild                      discord.GuildID
	serverTab                          string
	settingsRows                       []client.SettingRow
	serverNav, serverBody              widget.List
	serverNameField, serverDescription widget.Editor
	settingsClose                      widget.Clickable
	pageSections                       []client.PageSection
	pageInputs                         map[string]*widget.Editor
	pageLoading                        bool
	expr                               []client.Expression
	roleState
	tagState
}

func (a *App) openServerSettings(guild discord.GuildID, page string) {
	if a.guild != guild {
		a.selectGuild(guild)
	}
	switch page {
	case "Members":
		a.openMembers()
		return
	case "Boost Perks":
		a.openBoosts()
		return
	case "App Directory":
		a.openDiscover()
		return
	}
	g, err := a.client.Cabinet.Guild(guild)
	if err != nil {
		return
	}
	a.settingsGuild, a.serverTab, a.settingsRows = guild, page, nil
	a.serverNav.Axis, a.serverBody.Axis, a.serverNameField.SingleLine = layout.Vertical, layout.Vertical, true
	a.serverNameField.SetText(g.Name)
	a.serverDescription.SetText(g.Description)
	a.pageInputs, a.pageSections = nil, nil
	a.expr, a.roleEditing = nil, false
	if page == "Roles" {
		a.loadRoleCounts()
		return
	}
	if isExpression(page) {
		a.loadExpressions()
		return
	}
	if page == "Server Tag" {
		a.loadTag()
		return
	}
	if page != "Engagement" {
		a.loadPage()
	}
	a.loadRows()
}

func (a *App) loadRows() {
	c, guild, page := a.client, a.settingsGuild, a.serverTab
	a.async(func() error {
		rows, err := c.ServerRows(guild, page)
		a.post(func() {
			if guild == a.settingsGuild && page == a.serverTab {
				a.settingsRows = rows
			}
		})
		return err
	})
}

func (a *App) pickIcon(guild discord.GuildID) {
	c := a.client
	go func() {
		file, err := a.explorer.ChooseFile(".png", ".jpg", ".jpeg", ".gif")
		if err != nil {
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, 10<<20))
		if err == nil {
			err = c.ServerIcon(guild, data)
		}
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
			}
		})
	}()
}

func (a *App) serverSettingsView(gtx layout.Context) layout.Dimensions {
	size, guild := gtx.Constraints.Max, a.settingsGuild
	if !guild.IsValid() {
		return layout.Dimensions{}
	}
	g, err := a.client.Cabinet.Guild(guild)
	if err != nil {
		return layout.Dimensions{}
	}
	closing := a.settingsClose.Clicked(gtx)
	for {
		e, ok := gtx.Event(key.Filter{Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			closing = true
		}
	}
	if closing {
		a.settingsGuild = 0
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	block := a.part("serversettings/block")
	block.Clicked(gtx)
	block.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	fill(gtx, chatColor, size, 0)
	heading := func(s string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 12, Top: 6, Bottom: 6}.Layout(gtx, a.text(13, false, s))
		}
	}
	nav := []layout.Widget{heading(g.Name)}
	for _, p := range serverPages {
		if p.group != "" {
			label := p.group
			nav = append(nav, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					s := image.Pt(gtx.Constraints.Max.X, 1)
					fill(gtx, menuEdge, s, 0)
					return layout.Dimensions{Size: s}
				})
			})
			if label != "-" {
				nav = append(nav, heading(label))
			}
		}
		click := a.part("serversettings/" + p.title)
		if click.Clicked(gtx) {
			a.post(func() {
				if p.title == "Members" || p.title == "Boost Perks" || p.title == "App Directory" {
					a.settingsGuild = 0
				}
				a.openServerSettings(guild, p.title)
			})
		}
		nav = append(nav, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, a.serverTab == p.title, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 3, Bottom: 3, Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 15, textColor, font.Medium, 1, p.title)
				})
			})
		})
	}
	var body []layout.Widget
	add := func(w layout.Widget) { body = append(body, w) }
	gap := func(h int) {
		add(func(gtx layout.Context) layout.Dimensions { return layout.Spacer{Height: unit.Dp(h)}.Layout(gtx) })
	}
	if !(a.serverTab == "Roles" && a.roleEditing) {
		add(a.text(20, true, a.serverTab))
		gap(8)
	}
	if a.serverTab == "Engagement" {
		a.engagementPage(gtx, guild, g, add, gap)
	} else if a.serverTab == "Server Profile" {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 3, "Customize how your server appears in invite links and, if enabled, in Server Discovery and Announcement Channel messages")
		})
		field := func(title string, editor *widget.Editor, hint string, height int) {
			gap(28)
			add(a.text(16, true, title))
			gap(8)
			add(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.Y = gtx.Dp(unit.Dp(height))
				return a.field(gtx, material.Editor(a.theme, editor, hint))
			})
		}
		field("Name", &a.serverNameField, "", 0)
		gap(28)
		add(a.text(16, true, "Icon"))
		add(a.text(13, false, "We recommend an image of at least 512x512."))
		gap(8)
		change, remove := a.part("serversettings/icon"), a.part("serversettings/noicon")
		if change.Clicked(gtx) {
			a.pickIcon(guild)
		}
		if remove.Clicked(gtx) {
			c := a.client
			a.async(func() error { return c.ServerIcon(guild, nil) })
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return a.button(gtx, change, "Change Server Icon")
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					b := material.Button(a.theme, remove, "Remove Icon")
					b.Background, b.Color = activeColor, alertColor
					return b.Layout(gtx)
				}),
			)
		})
		field("Description", &a.serverDescription, "Tell the world a bit about this server.", 80)
		a.pageBody(gtx, add, gap)
		if a.serverNameField.Text() != g.Name || a.serverDescription.Text() != g.Description {
			save := a.part("serversettings/save")
			if save.Clicked(gtx) {
				c, change := a.client, map[string]any{"name": a.serverNameField.Text(), "description": a.serverDescription.Text()}
				a.async(func() error { return c.EditServer(guild, change) })
			}
			gap(20)
			add(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.button(gtx, save, "Save Changes")
			})
		}
	} else if a.serverTab == "Server Tag" {
		a.tagPage(gtx, guild, g, add, gap)
	} else if a.serverTab == "Roles" {
		a.rolesPage(gtx, guild, add, gap)
	} else if isExpression(a.serverTab) {
		a.expressionPage(gtx, guild, g, add, gap)
	} else {
		a.pageBody(gtx, add, gap)
	}
	removable := map[string]string{"Bans": "Revoke Ban", "Invites": "Revoke"}[a.serverTab]
	for _, r := range a.settingsRows {
		revoke := a.part("serversettings/remove/" + r.ID)
		if revoke.Clicked(gtx) {
			c, page := a.client, a.serverTab
			a.async(func() error {
				err := c.RemoveRow(guild, page, r.ID)
				a.post(a.loadRows)
				return err
			})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if r.Image == "" {
							return layout.Dimensions{}
						}
						return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, r.Image, r.Name, 32, 6) })
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if r.Detail != "" {
							return a.twoLines(gtx, r.Name, r.Detail, brightColor)
						}
						return a.label(gtx, 15, brightColor, font.Medium, 1, r.Name)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if removable == "" {
							return layout.Dimensions{}
						}
						gtx.Constraints.Min = image.Point{}
						return a.button(gtx, revoke, removable)
					}),
				)
			})
		})
	}
	if a.serverTab != "Server Profile" && len(a.settingsRows) > 0 {
		gap(16)
		add(a.text(13, false, strconv.Itoa(len(a.settingsRows))+" total"))
	}
	side := min(gtx.Dp(300), size.X/3)
	layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(side, size.Y))
			fill(gtx, railColor, gtx.Constraints.Max, 0)
			return layout.Inset{Top: 48, Left: 40, Right: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return material.List(a.theme, &a.serverNav).Layout(gtx, len(nav), func(gtx layout.Context, i int) layout.Dimensions { return nav[i](gtx) })
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !(a.serverTab == "Roles" && a.roleEditing) {
				return layout.Dimensions{}
			}
			gtx.Constraints = layout.Exact(image.Pt(min(gtx.Dp(260), size.X/4), size.Y))
			return layout.Inset{Top: 48, Left: 12, Right: 0}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.roleColumn(gtx, guild) })
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 56, Left: 40, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				width := map[bool]unit.Dp{true: 660, false: 500}[isExpression(a.serverTab) || a.serverTab == "Roles" && !a.roleEditing]
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(width))
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Stack{Alignment: layout.S}.Layout(gtx,
					layout.Expanded(func(gtx layout.Context) layout.Dimensions {
						return material.List(a.theme, &a.serverBody).Layout(gtx, len(body), func(gtx layout.Context, i int) layout.Dimensions { return body[i](gtx) })
					}),
					layout.Stacked(func(gtx layout.Context) layout.Dimensions {
						bar := a.roleBar
						if a.serverTab == "Server Tag" {
							bar = a.tagBar
						} else if !a.roleEditing {
							bar = nil
						}
						if bar == nil {
							return layout.Dimensions{}
						}
						return layout.Inset{Bottom: 16}.Layout(gtx, bar)
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if a.serverTab != "Server Tag" {
				return layout.Dimensions{}
			}
			gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(340))
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Inset{Top: 56, Right: 72, Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.tagPreview(gtx, guild) })
		}),
	)
	defer op.Offset(image.Pt(size.X-gtx.Dp(64), gtx.Dp(48))).Push(gtx.Ops).Pop()
	iconButton(gtx, &a.settingsClose, iconClose, image.Pt(gtx.Dp(36), gtx.Dp(36)), 18, color.NRGBA{R: 255, G: 255, B: 255, A: 20}, false)
	return layout.Dimensions{Size: size}
}
