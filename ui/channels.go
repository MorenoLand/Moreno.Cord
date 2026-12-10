package ui

import (
	"image"
	"image/color"
	"io"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
)

var (
	iconDown, iconRight  = icon(icons.NavigationExpandMore), icon(icons.NavigationChevronRight)
	iconVoice, iconForum = icon(icons.AVVolumeUp), icon(icons.CommunicationForum)
	iconRules, iconLock  = icon(icons.ActionAssignmentTurnedIn), icon(icons.ActionLock)
	iconThread, iconAdd  = icon(icons.NavigationSubdirectoryArrowRight), icon(icons.SocialPersonAdd)
	iconFolder           = icon(icons.FileFolder)
)

func hash(gtx layout.Context, c color.NRGBA) {
	unit := float32(gtx.Dp(20)) / 20
	var path clip.Path
	path.Begin(gtx.Ops)
	for _, l := range [][4]float32{{8, 3, 6, 17}, {14, 3, 12, 17}, {4, 7, 17, 7}, {3, 13, 16, 13}} {
		path.MoveTo(f32.Pt(l[0]*unit, l[1]*unit))
		path.LineTo(f32.Pt(l[2]*unit, l[3]*unit))
	}
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: path.End(), Width: 1.8 * unit}.Op())
}

func channelIcon(gtx layout.Context, ch client.Channel, c color.NRGBA) layout.Dimensions {
	size := image.Pt(gtx.Dp(20), gtx.Dp(20))
	var glyph *widget.Icon
	switch {
	case ch.Voice:
		glyph = iconVoice
	case ch.Forum:
		glyph = iconForum
	case ch.Thread:
		glyph = iconThread
	case ch.Rules:
		glyph = iconRules
	}
	c = mutedColor
	if glyph != nil {
		local := gtx
		local.Constraints = layout.Exact(size)
		glyph.Layout(local, c)
	} else {
		hash(gtx, c)
	}
	if ch.Locked {
		defer op.Offset(image.Pt(gtx.Dp(11), -gtx.Dp(2))).Push(gtx.Ops).Pop()
		local := gtx
		local.Constraints = layout.Exact(image.Pt(gtx.Dp(11), gtx.Dp(11)))
		fill(gtx, railColor, local.Constraints.Max, gtx.Dp(3))
		iconLock.Layout(local, c)
	}
	return layout.Dimensions{Size: size}
}

func (a *App) guildHeader(gtx layout.Context) layout.Dimensions {
	if a.inviteClick.Clicked(gtx) || a.invitePeople {
		a.invitePeople = false
		for _, ch := range a.channels {
			if !ch.Category && !ch.Voice {
				c, id := a.client, ch.ID
				a.async(func() error {
					link, err := c.Invite(id)
					a.post(func() {
						if err == nil {
							a.invite, a.chatError = link, "Invite link copied: "+link
						}
					})
					return err
				})
				break
			}
		}
	}
	if a.invite != "" {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(a.invite))})
		a.invite = ""
	}
	return a.header(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if a.serverClick.Clicked(gtx) {
					a.menu, a.menuAt = &target{guild: a.guild, name: a.guildName, header: true}, image.Pt(gtx.Dp(82), gtx.Dp(116))
					gtx.Execute(op.InvalidateCmd{})
				}
				return clickable(gtx, &a.serverClick, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.guildBadge(gtx, a.guild) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 15, brightColor, font.Bold, 1, a.guildName)
										}),
										layout.Rigid(layout.Spacer{Width: 4}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											chevron := "ChevronSmallDownIcon"
											if a.menu != nil && a.menu.header {
												chevron = "ChevronSmallUpIcon"
											}
											return glyph(gtx, chevron, 18, brightColor)
										}),
									)
								}),
							)
						}),
					)
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, &a.inviteClick, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(32), gtx.Dp(32))
					if a.inviteClick.Hovered() {
						fill(gtx, activeColor, size, gtx.Dp(8))
					}
					defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
					glyph(gtx, "GroupPlusIcon", 20, textColor)
					return layout.Dimensions{Size: size}
				})
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
		)
	})
}

func (a *App) folderPill(gtx layout.Context, items []railItem) {
	slot, first := gtx.Dp(48), a.guildList.Position.First
	y := -a.guildList.Position.Offset
	for i := first; i < len(items); i++ {
		if f := items[i].folder; f != nil && a.openFolders[f.ID] {
			offset := op.Offset(image.Pt(gtx.Dp(12), y-gtx.Dp(4))).Push(gtx.Ops)
			fill(gtx, sideColor, image.Pt(gtx.Dp(48), slot*(len(f.Guilds)+1)), gtx.Dp(14))
			offset.Pop()
		}
		if items[i].divider {
			y += gtx.Dp(14)
			continue
		}
		y += slot
	}
}

func threadElbow(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(32), gtx.Dp(20))
	var path clip.Path
	path.Begin(gtx.Ops)
	x, mid := float32(gtx.Dp(9)), float32(gtx.Dp(10))
	path.MoveTo(f32.Pt(x, -float32(gtx.Dp(8))))
	path.LineTo(f32.Pt(x, mid-float32(gtx.Dp(6))))
	path.QuadTo(f32.Pt(x, mid), f32.Pt(x+float32(gtx.Dp(6)), mid))
	path.LineTo(f32.Pt(float32(gtx.Dp(26)), mid))
	paint.FillShape(gtx.Ops, spoilerColor, clip.Stroke{Path: path.End(), Width: float32(gtx.Dp(2))}.Op())
	return layout.Dimensions{Size: size}
}
