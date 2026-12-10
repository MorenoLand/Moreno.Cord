package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const (
	friendsOnline = iota
	friendsAll
	friendsPending
	friendsAdd
)

type friends struct {
	friendTab    int
	friendTabs   [4]widget.Clickable
	friendList   widget.List
	friendClicks map[discord.UserID]*[3]widget.Clickable
	friendName   widget.Editor
	friendSend   widget.Clickable
	friendNote   string
	pending      []client.Friend
	friendFilter widget.Editor
	friendGroup  widget.Clickable
	storeClicks  [3]widget.Clickable
	activeList   widget.List
}

func (a *App) initFriends() {
	a.friendFilter.SingleLine = true
	a.activeList.Axis = layout.Vertical
	a.friendList.Axis, a.friendName.SingleLine, a.friendName.Submit = layout.Vertical, true, true
	a.friendClicks = map[discord.UserID]*[3]widget.Clickable{}
}

func (a *App) friendRequest(work func() error, done string) {
	session := a.session
	a.friendNote = ""
	a.async(func() error {
		err := work()
		a.post(func() {
			if session == a.session {
				if a.friendNote = done; err != nil {
					a.friendNote = err.Error()
				}
			}
		})
		return nil
	})
}

func (a *App) friendsView(gtx layout.Context) layout.Dimensions {
	for i := range a.friendTabs {
		if a.friendTabs[i].Clicked(gtx) {
			a.friendTab, a.friendNote = i, ""
		}
	}
	var shown []client.Friend
	for _, f := range a.client.Friends() {
		switch {
		case a.friendTab == friendsOnline && f.Type == discord.FriendRelationship && f.Status != discord.OfflineStatus && f.Status != discord.InvisibleStatus:
		case a.friendTab == friendsAll && f.Type == discord.FriendRelationship:
		case a.friendTab == friendsPending && (f.Type == discord.IncomingFriendRequest || f.Type == discord.SentFriendRequest):
		default:
			continue
		}
		if !strings.Contains(strings.ToLower(f.Name+" "+f.Username), strings.ToLower(a.friendFilter.Text())) {
			continue
		}
		shown = append(shown, f)
	}
	main := func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if a.friendTab == friendsAdd {
				return a.addFriendView(gtx)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.friendsSearch(gtx, len(shown)) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 13, alertColor, font.Normal, 2, a.friendNote)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = gtx.Constraints.Max
					list := material.List(a.theme, &a.friendList)
					list.AnchorStrategy = material.Overlay
					return list.Layout(gtx, len(shown), func(gtx layout.Context, i int) layout.Dimensions { return a.friendRow(gtx, shown[i]) })
				}),
			)
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.friendsHeader),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			if gtx.Constraints.Max.X < gtx.Dp(700) {
				return main(gtx)
			}
			return layout.Flex{}.Layout(gtx, layout.Flexed(1, main), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(340), gtx.Constraints.Max.Y))
				return a.activeNow(gtx)
			}))
		}),
	)
}

func (a *App) addFriendView(gtx layout.Context) layout.Dimensions {
	send := a.friendSend.Clicked(gtx)
	for {
		e, ok := a.friendName.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			send = true
		}
	}
	if name := strings.TrimSpace(a.friendName.Text()); send && name != "" {
		c := a.client
		a.friendName.SetText("")
		a.friendRequest(func() error { return c.AddFriend(name) }, "Friend request sent to "+name)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.text(20, true, "Add Friend")),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(a.text(15, false, "You can add friends with their Discord username.")),
		layout.Rigid(layout.Spacer{Height: 14}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					editor := material.Editor(a.theme, &a.friendName, "Enter a username")
					editor.Color, editor.HintColor, editor.TextSize = brightColor, mutedColor, 15
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, editor.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.button(gtx, &a.friendSend, "Send Friend Request")
						}),
					)
				})
			})
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 3, a.friendNote)
		}),
		layout.Rigid(a.addFriendExtras),
	)
}

func (a *App) friendRow(gtx layout.Context, f client.Friend) layout.Dimensions {
	if a.friendClicks[f.ID] == nil {
		a.friendClicks[f.ID] = new([3]widget.Clickable)
	}
	clicks, c := a.friendClicks[f.ID], a.client
	if clicks[0].Clicked(gtx) {
		a.post(func() { a.showProfile(f.ID) })
	}
	if clicks[1].Clicked(gtx) {
		if f.Type == discord.IncomingFriendRequest {
			a.friendRequest(func() error { return c.AcceptFriend(f.ID) }, "")
		} else {
			a.direct(f.ID)
		}
	}
	if clicks[2].Clicked(gtx) {
		if f.Type == discord.FriendRelationship {
			a.menu, a.menuAt = &target{friend: f.ID, name: f.Name}, a.mouse
			gtx.Execute(op.InvalidateCmd{})
		} else {
			a.friendRequest(func() error { return c.RemoveFriend(f.ID) }, "")
		}
	}
	act := c.Activity(0, f.ID)
	subtitle := map[discord.Status]string{discord.OnlineStatus: "Online", discord.IdleStatus: "Idle", discord.DoNotDisturbStatus: "Do Not Disturb"}[f.Status]
	if subtitle == "" {
		subtitle = "Offline"
	}
	switch f.Type {
	case discord.IncomingFriendRequest:
		act, subtitle = client.Activity{}, "Incoming Friend Request"
	case discord.SentFriendRequest:
		act, subtitle = client.Activity{}, "Outgoing Friend Request"
	}
	round := func(c *widget.Clickable, name string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(36), gtx.Dp(36))
					if clicks[0].Hovered() || c.Hovered() {
						fill(gtx, rgb(0x111214), size, gtx.Dp(18))
					}
					gtx.Constraints = layout.Exact(size)
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return glyph(gtx, name, 20, textColor)
					})
				})
			})
		})
	}
	button := func(c *widget.Clickable, i *widget.Icon) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return iconButton(gtx, c, i, image.Pt(gtx.Dp(36), gtx.Dp(36)), 20, activeColor, false)
		})
	}
	defer func() {
		fill(gtx, borderColor, image.Pt(gtx.Constraints.Max.X, 1), 0)
	}()
	row := func(gtx layout.Context) layout.Dimensions {
		return a.row(gtx, &clicks[0], false, func(gtx layout.Context) layout.Dimensions {
			parts := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.face(gtx, f.ID, f.Avatar, f.Name, 32, f.Status) }),
				layout.Rigid(layout.Spacer{Width: 12}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.userName(gtx, f.ID, f.Name, 15, brightColor, true, clicks[0].Hovered())
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if !clicks[0].Hovered() {
										return layout.Dimensions{}
									}
									return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 13, mutedColor, font.Normal, 1, f.Username)
									})
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.activityLine(gtx, act, subtitle, 13) }),
					)
				}),
			}
			if f.Type == discord.IncomingFriendRequest {
				parts = append(parts, button(&clicks[1], iconCheck))
			} else if f.Type == discord.FriendRelationship {
				parts = append(parts, round(&clicks[1], "ChatIcon"))
			}
			last := button(&clicks[2], iconClose)
			if f.Type == discord.FriendRelationship {
				last = round(&clicks[2], "MoreVerticalIcon")
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx, append(parts, last)...)
		})
	}
	return a.memberContext(gtx, f.ID, f.Name, row)
}

func (a *App) friendMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, c, id, name := gtx.Constraints.Max, a.client, t.friend, t.name
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	main := &menuList{a: a, scope: "friendmenu/"}
	call := func(video bool) func() {
		return func() {
			a.menu = nil
			a.async(func() error {
				channel, err := c.DirectMessage(id)
				if err == nil {
					a.post(func() {
						a.direct(id)
						a.joinCall(channel, name, true)
						if video {
							a.chatError = "Camera video is not supported yet; joined with voice."
						}
					})
				}
				return err
			})
		}
	}
	main.row(gtx, "video", "Start Video Call", "", "", false, call(true))
	main.row(gtx, "voice", "Start Voice Call", "", "", false, call(false))
	main.row(gtx, "remove", "Remove Friend", "", "", true, func() {
		a.menu = nil
		a.post(func() {
			a.dialog("Remove "+name, []client.Component{{Type: 10, Content: "Remove " + name + " from your friends?"}}, func(map[string]string) {
				a.friendRequest(func() error { return c.RemoveFriend(id) }, "")
			})
			a.submitText = "Remove Friend"
		})
	})
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
