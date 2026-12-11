package ui

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
)

var (
	iconDots             = icon(icons.NavigationMoreVert)
	iconPhone, iconGroup = icon(icons.HardwareSmartphone), icon(icons.CommunicationComment)
	iconShop             = icon(icons.ActionStore)
	iconQuest            = icon(icons.ActionExplore)
)

func (a *App) activityLine(gtx layout.Context, act client.Activity, fallback string, size int) layout.Dimensions {
	text := act.Text
	if text == "" {
		text = fallback
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !act.Game {
				return layout.Dimensions{}
			}
			return layout.Inset{Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				glyph(gtx, "GameControllerIcon", 14, statusColor(discord.OnlineStatus))
				return layout.Dimensions{Size: image.Pt(gtx.Dp(14), gtx.Dp(14))}
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, spOf(float32(size)), mutedColor, font.Normal, 1, text)
		}),
	)
}

func (a *App) friendsHeader(gtx layout.Context) layout.Dimensions {
	if a.friendGroup.Clicked(gtx) {
		a.post(a.openNewMessage)
	}
	return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
		tab := func(i int, name string) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				bg, fg := color.NRGBA{}, textColor
				if a.friendTab == i || a.friendTabs[i].Hovered() {
					bg = activeColor
				}
				if i == friendsAdd {
					if bg, fg = accentColor, brightColor; a.friendTab == friendsAdd {
						bg, fg = color.NRGBA{R: 88, G: 101, B: 242, A: 45}, rgb(0x949cf7)
					}
				}
				return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, &a.friendTabs[i], func(gtx layout.Context) layout.Dimensions {
						return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 5, Bottom: 5, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, fg, font.Medium, 1, name) })
						})
					})
				})
			})
		}
		parts := []layout.FlexChild{
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return glyph(gtx, "FriendsIcon", 20, mutedColor)
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 15, brightColor, font.SemiBold, 1, "Friends")
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 14, Right: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(4), gtx.Dp(4))
					fill(gtx, dividerColor, size, size.X/2)
					return layout.Dimensions{Size: size}
				})
			}),
			tab(friendsOnline, "Online"), tab(friendsAll, "All"),
		}
		for _, f := range a.client.Friends() {
			if f.Type == discord.IncomingFriendRequest || f.Type == discord.SentFriendRequest {
				parts = append(parts, tab(friendsPending, "Pending"))
				break
			}
		}
		parts = append(parts, tab(friendsBlocked, "Blocked"), tab(friendsAdd, "Add Friend"),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.friendGroup.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChatPlusIcon", 24, mutedColor) })
			}),
			layout.Rigid(layout.Spacer{Width: 12}.Layout),
		)
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
	})
}

func (a *App) friendsSearch(gtx layout.Context, shown int) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.field(gtx, material.Editor(a.theme, &a.friendFilter, "Search"))
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 14, Bottom: 12, Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, textColor, font.Medium, 1, []string{"Online", "All", "Pending", "", "Blocked"}[a.friendTab]+" — "+strconv.Itoa(shown))
			})
		}),
	)
}

func (a *App) linkRow(gtx layout.Context, c *widget.Clickable, glyph *widget.Icon, text, url string) layout.Dimensions {
	if c.Clicked(gtx) {
		openURL(url)
	}
	return a.row(gtx, c, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(22), gtx.Dp(22)))
				if glyph == nil {
					nitroGlyph(gtx, mutedColor)
					return layout.Dimensions{Size: gtx.Constraints.Max}
				}
				return glyph.Layout(gtx, mutedColor)
			}),
			layout.Rigid(layout.Spacer{Width: 14}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Medium, 1, text) }),
		)
	})
}

func nitroGlyph(gtx layout.Context, c color.NRGBA) {
	u := float32(gtx.Dp(22)) / 22
	stroke := func(width float32, build func(*clip.Path)) {
		var p clip.Path
		p.Begin(gtx.Ops)
		build(&p)
		paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: width * u}.Op())
	}
	line := func(x1, y1, x2, y2 float32) {
		stroke(2.2, func(p *clip.Path) { p.MoveTo(f32.Pt(x1*u, y1*u)); p.LineTo(f32.Pt(x2*u, y2*u)) })
	}
	stroke(2.6, func(p *clip.Path) {
		p.MoveTo(f32.Pt(19.5*u, 11*u))
		p.ArcTo(f32.Pt(13.5*u, 11*u), f32.Pt(13.5*u, 11*u), 2*math.Pi)
	})
	line(1.5, 6, 13.5, 5)
	line(3.5, 10.5, 8, 10.5)
	line(2.5, 15, 8.5, 15)
	dot := image.Rect(int(11.7*u), int(9.2*u), int(15.3*u), int(12.8*u))
	paint.FillShape(gtx.Ops, c, clip.Ellipse(dot).Op(gtx.Ops))
}
