package ui

import (
	"image"
	"image/color"
	"io"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
)

type target struct {
	guild    discord.GuildID
	channel  discord.ChannelID
	name     string
	group    bool
	header   bool
	bell     bool
	category bool
	folder   int64
	text     bool
	thread   bool
	post     bool
	more     bool
	friend   discord.UserID
	image    string
	role     discord.RoleID
	tabID    int
}

type leaving struct {
	underline                                     *color.NRGBA
	threadDrag                                    gesture.Drag
	threadAnchor                                  float32
	editBox                                       widget.Editor
	editFocus, editPicking                        bool
	attachList                                    layout.List
	fileText                                      map[string]string
	openFiles                                     map[string]*previewState
	fullFile                                      *discord.Attachment
	mouse, menuAt                                 image.Point
	menu, confirm                                 *target
	menuShade, menuLeave, menuRead, menuCopy      widget.Clickable
	menuFavorite                                  widget.Clickable
	dialogShade, dialogCard, cancelLeave, doLeave widget.Clickable
	dialogClose                                   widget.Clickable
	silent                                        widget.Bool
	lengthLimit
	textPick
}

func (a *App) trackMouse(gtx layout.Context) {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &a.mouse, Kinds: pointer.Press | pointer.Move})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok {
			a.mouse = e.Position.Round()
		}
	}
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &a.mouse)
}

func (a *App) secondary(gtx layout.Context, tag event.Tag, open target, w layout.Widget) layout.Dimensions {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.menu, a.menuAt = &open, a.mouse
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	record := op.Record(gtx.Ops)
	dims := w(gtx)
	call := record.Stop()
	defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	call.Add(gtx.Ops)
	return dims
}

func (a *App) askLeave(t target) {
	a.menu, a.confirm, a.silent.Value = nil, &t, false
}

func (a *App) leave(t target, silent bool) {
	c := a.client
	a.confirm = nil
	a.async(func() error {
		var err error
		if t.guild.IsValid() {
			err = c.LeaveGuild(t.guild)
		} else {
			err = c.CloseDM(t.channel, silent)
		}
		a.post(func() {
			if err != nil {
				return
			}
			if t.guild.IsValid() && a.guild == t.guild {
				a.selectGuild(0)
			} else if t.channel.IsValid() && a.channel == t.channel {
				a.openChannel(0)
			}
			a.refresh()
		})
		return err
	})
}

func (a *App) contextView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.confirm != nil {
		return a.leaveDialog(gtx)
	}
	if a.tooLong > 0 {
		return a.tooLongDialog(gtx)
	}
	if a.menu == nil {
		return layout.Dimensions{}
	}
	t := *a.menu
	if t.tabID != 0 {
		return a.tabMenuView(gtx, t)
	}
	if t.friend.IsValid() {
		return a.friendMenuView(gtx, t)
	}
	if t.image != "" {
		return a.imageMenuView(gtx, t)
	}
	if t.role != 0 {
		return a.roleMenuView(gtx, t)
	}
	if t.text {
		return a.textMenuView(gtx)
	}
	if t.folder != 0 {
		return a.folderMenuView(gtx, t)
	}
	if t.guild.IsValid() {
		return a.guildMenuView(gtx, t)
	}
	if a.guild.IsValid() && t.channel.IsValid() && !t.group {
		return a.channelMenuView(gtx, t)
	}
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	if a.menuRead.Clicked(gtx) {
		c := a.client
		a.menu = nil
		if t.channel.IsValid() {
			c.MarkRead(t.channel)
		} else if channels, err := c.Cabinet.Channels(t.guild); err == nil {
			for _, ch := range channels {
				c.MarkRead(ch.ID)
			}
		}
		a.post(a.refresh)
	}
	if a.menuCopy.Clicked(gtx) {
		id := t.channel.String()
		if t.guild.IsValid() {
			id = t.guild.String()
		}
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(id))})
		a.menu = nil
	}
	if a.menuFavorite.Clicked(gtx) {
		a.toggleFavorite(t.channel)
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.menuLeave.Clicked(gtx) {
		a.askLeave(t)
		gtx.Execute(op.InvalidateCmd{})
	}
	copyLabel, leaveLabel := "Copy Channel ID", ""
	if t.guild.IsValid() {
		copyLabel, leaveLabel = "Copy Server ID", "Leave Server"
	} else if t.group {
		leaveLabel = "Leave Group"
	}
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(200), 0), Max: image.Pt(gtx.Dp(200), size.Y)}
	record := op.Record(gtx.Ops)
	dims := background(local, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			parts := []layout.FlexChild{
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.menuRead, "Mark As Read", "") }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.menuCopy, copyLabel, "") }),
			}
			if t.channel.IsValid() {
				label := "Add to Favorites"
				if slices.Contains(a.prefs.Favorites, t.channel) {
					label = "Remove from Favorites"
				}
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.menuFavorite, label, "") }))
			}
			if leaveLabel != "" {
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, &a.menuLeave, false, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, alertColor, font.Medium, 1, leaveLabel)
					})
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt(min(a.menuAt.X, size.X-dims.Size.X), max(min(a.menuAt.Y-gtx.Dp(32), size.Y-dims.Size.Y), 0))).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

func (a *App) leaveDialog(gtx layout.Context) layout.Dimensions {
	size, t := gtx.Constraints.Max, *a.confirm
	closed := a.dialogShade.Clicked(gtx)
	closed = a.cancelLeave.Clicked(gtx) || closed
	closed = a.dialogClose.Clicked(gtx) || closed
	if a.doLeave.Clicked(gtx) {
		a.leave(t, a.silent.Value)
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	if closed {
		a.confirm = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.dialogShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, size, 0)
		return layout.Dimensions{Size: size}
	})
	action, body := "Leave Server", "Are you sure you want to leave "+t.name+"? You won't be able to rejoin this server unless you are re-invited."
	if t.group {
		action, body = "Leave Group", "Are you sure you want to leave "+t.name+"? You won't be able to rejoin this group unless you are re-invited."
	}
	gtx.Constraints = layout.Exact(size)
	layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(440), 0), Max: image.Pt(gtx.Dp(440), size.Y)}
		return a.dialogCard.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, sideColor, 12, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					parts := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 18, brightColor, font.Bold, 2, "Leave '"+t.name+"'")
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return iconButton(gtx, &a.dialogClose, iconClose, image.Pt(gtx.Dp(28), gtx.Dp(28)), 20, activeColor, false)
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 14}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Normal, 5, body) }),
					}
					if t.group {
						parts = append(parts, layout.Rigid(layout.Spacer{Height: 12}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							box := material.CheckBox(a.theme, &a.silent, "Leave without notifying other members")
							box.Color, box.IconColor, box.TextSize = mutedColor, mutedColor, 14
							return box.Layout(gtx)
						}))
					}
					parts = append(parts, layout.Rigid(layout.Spacer{Height: 20}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						button := func(c *widget.Clickable, text string, fillColor color.NRGBA) layout.FlexChild {
							return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								style := material.Button(a.theme, c, text)
								style.Background, style.Color, style.CornerRadius, style.TextSize = fillColor, brightColor, 8, 14
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return style.Layout(gtx)
							})
						}
						return layout.Flex{}.Layout(gtx, button(&a.cancelLeave, "Cancel", activeColor), layout.Rigid(layout.Spacer{Width: 8}.Layout), button(&a.doLeave, action, alertColor))
					}))
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				})
			})
		})
	})
	return layout.Dimensions{Size: size}
}
