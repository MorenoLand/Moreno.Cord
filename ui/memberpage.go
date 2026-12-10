package ui

import (
	"image"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const recentPage = 12

type memberPage struct {
	recentFor     discord.ChannelID
	recentGuild   discord.GuildID
	recentList    widget.List
	recentSearch  widget.Editor
	recent        []client.Recent
	recentCursors []*client.Recent
	recentTotal   int
}

func (a *App) openMembers() {
	a.recentGuild, a.recentFor, a.boostsGuild = a.guild, a.channel, 0
	a.recentList.Axis, a.recentSearch.SingleLine, a.recentSearch.Submit = layout.Vertical, true, true
	a.recentSearch.SetText("")
	a.recentCursors = []*client.Recent{nil}
	a.loadRecent()
}

func (a *App) membersShown() bool {
	return a.guild.IsValid() && a.recentGuild == a.guild && a.recentFor == a.channel
}

func (a *App) loadRecent() {
	c, guild, query, after := a.client, a.guild, strings.TrimSpace(a.recentSearch.Text()), a.recentCursors[len(a.recentCursors)-1]
	a.recent = nil
	a.async(func() error {
		list, total, err := c.RecentMembers(guild, query, recentPage, after)
		a.post(func() {
			if guild == a.recentGuild {
				a.recent, a.recentTotal = list, total
				a.recentList.Position = layout.Position{}
			}
		})
		return err
	})
}

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Hour:
		return plural(int(d.Minutes()), "min") + " ago"
	case d < 24*time.Hour:
		return plural(int(d.Hours()), "hr") + " ago"
	case d < 30*24*time.Hour:
		return plural(int(d.Hours()/24), "day") + " ago"
	case d < 365*24*time.Hour:
		return plural(int(d.Hours()/24/30), "month") + " ago"
	}
	return plural(int(d.Hours()/24/365), "year") + " ago"
}

func (a *App) columns(gtx layout.Context, cells ...layout.Widget) layout.Dimensions {
	weights := []float32{0.36, 0.2, 0.2, 0.18, 0.06}
	var parts []layout.FlexChild
	for i, cell := range cells {
		parts = append(parts, layout.Flexed(weights[i], func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			return cell(gtx)
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
}

func (a *App) text(size unit.Sp, bright bool, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		color := textColor
		if bright {
			color = brightColor
		}
		return a.label(gtx, size, color, font.Medium, 1, s)
	}
}

func (a *App) recentView(gtx layout.Context) layout.Dimensions {
	for {
		e, ok := a.recentSearch.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			a.recentCursors = []*client.Recent{nil}
			a.loadRecent()
		}
	}
	previous, next := a.part("recent/previous"), a.part("recent/next")
	if previous.Clicked(gtx) && len(a.recentCursors) > 1 {
		a.recentCursors = a.recentCursors[:len(a.recentCursors)-1]
		a.loadRecent()
	}
	if next.Clicked(gtx) && len(a.recent) == recentPage {
		last := a.recent[len(a.recent)-1]
		a.recentCursors = append(a.recentCursors, &last)
		a.loadRecent()
	}
	size := gtx.Constraints.Max
	fill(gtx, chatColor, size, 0)
	row := func(height unit.Dp, w layout.Widget) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = gtx.Dp(height)
			dims := layout.Inset{Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.W.Layout(gtx, w) })
			line := op.Offset(image.Pt(0, dims.Size.Y-1)).Push(gtx.Ops)
			fill(gtx, menuEdge, image.Pt(dims.Size.X, 1), 0)
			line.Pop()
			return dims
		}
	}
	rows := []layout.Widget{row(52, func(gtx layout.Context) layout.Dimensions {
		return a.columns(gtx, a.text(14, false, "Name"), a.text(14, false, "Member Since"), a.text(14, false, "Joined Discord"), a.text(14, false, "Join Method"), a.text(14, false, ""))
	})}
	for _, member := range a.recent {
		user := member.Member.User
		name := member.Member.Nick
		if name == "" {
			name = a.client.Name(user)
		}
		click, more := a.part("recent/"+user.ID.String()), a.part("recent/more/"+user.ID.String())
		if click.Clicked(gtx) {
			a.post(func() { a.showProfile(user.ID) })
		}
		if more.Clicked(gtx) {
			a.menuMember, a.menuName, a.memberAt = user.ID, name, a.mouse
			gtx.Execute(op.InvalidateCmd{})
		}
		method := ""
		if member.Invite != "" {
			method = "🔗 " + member.Invite
		}
		rows = append(rows, row(62, func(gtx layout.Context) layout.Dimensions {
			return a.columns(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, client.AvatarURL(user), name, 32, 16) }),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, name, user.Username, brightColor) }),
					)
				})
			}, a.text(14, true, ago(member.Member.Joined)), a.text(14, true, ago(user.ID.Time())), a.text(13, true, method), func(gtx layout.Context) layout.Dimensions {
				return a.glyphButton(gtx, more, "MoreHorizontalIcon", "More", false)
			})
		}))
	}
	rows = append(rows, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			link := func(c *widget.Clickable, label string) layout.FlexChild {
				return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return layout.Inset{Left: 18}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return clickable(gtx, c, a.text(14, true, label)) })
				})
			}
			shown := "Showing " + strconv.Itoa(len(a.recent)) + " members of " + strconv.Itoa(a.recentTotal)
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Flexed(1, a.text(14, false, shown)), link(previous, "‹ Previous"),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return layout.Inset{Left: 18}.Layout(gtx, a.text(14, true, strconv.Itoa(len(a.recentCursors))))
				}), link(next, "Next ›"))
		})
	})
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.pageHeader(gtx, "FriendsIcon", "Members") }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, a.text(16, true, "Recent Members")),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(250), gtx.Dp(250)
										return a.field(gtx, material.Editor(a.theme, &a.recentSearch, "Search by username or id"))
									}),
								)
							})
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							list := material.List(a.theme, &a.recentList)
							list.AnchorStrategy = material.Overlay
							return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
						}),
					)
				})
			})
		}),
	)
	return layout.Dimensions{Size: size}
}

func (a *App) pageHeader(gtx layout.Context, icon, title string) layout.Dimensions {
	return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, icon, 20, mutedColor) }),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Rigid(a.text(15, true, title)),
			)
		})
	})
}
