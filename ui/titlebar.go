package ui

import (
	"image"
	"image/color"

	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"golang.org/x/exp/shiny/materialdesign/icons"
)

func icon(data []byte) *widget.Icon { i, _ := widget.NewIcon(data); return i }

var (
	iconBack, iconForward  = icon(icons.NavigationArrowBack), icon(icons.NavigationArrowForward)
	iconMin, iconClose     = icon(icons.ContentRemove), icon(icons.NavigationClose)
	iconMax, iconRestore   = icon(icons.ToggleCheckBoxOutlineBlank), icon(icons.ContentContentCopy)
	iconPin, iconPeople    = icon(icons.ActionBookmark), icon(icons.SocialPeople)
	iconSettings, iconPlus = icon(icons.ActionSettings), icon(icons.ContentAdd)
	iconEmoji, iconAttach  = icon(icons.EditorInsertEmoticon), icon(icons.ContentAddCircle)
	iconMessage, iconCheck = icon(icons.CommunicationChatBubble), icon(icons.NavigationCheck)
	iconFriend, iconSearch = icon(icons.SocialPerson), icon(icons.ActionSearch)
)

type place struct {
	guild   discord.GuildID
	channel discord.ChannelID
}

type frame struct {
	inboxClick, helpClick          widget.Clickable
	maximized                      bool
	back, forward                  []place
	backClick, forwardClick        widget.Clickable
	minClick, maxClick, closeClick widget.Clickable
}

func (a *App) visit(from place) {
	if from != (place{a.guild, a.channel}) {
		a.back, a.forward = append(a.back, from), nil
	}
}

func (a *App) travel(from, to *[]place) {
	if len(*from) == 0 {
		return
	}
	next := (*from)[len(*from)-1]
	*from, *to = (*from)[:len(*from)-1], append(*to, place{a.guild, a.channel})
	if next.guild != a.guild {
		a.selectGuild(next.guild)
	}
	a.openChannel(next.channel)
}

var iconInbox, iconHelp = icon(icons.ContentInbox), icon(icons.ActionHelp)

func iconButton(gtx layout.Context, c *widget.Clickable, i *widget.Icon, size image.Point, glyph unit.Dp, hover color.NRGBA, active bool) layout.Dimensions {
	fg := mutedColor
	if c.Hovered() || active {
		fg = brightColor
	}
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
		if c.Hovered() {
			fill(gtx, hover, size, 0)
		}
		gtx.Constraints = layout.Exact(size)
		layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(glyph), gtx.Dp(glyph)))
			return i.Layout(gtx, fg)
		})
		return layout.Dimensions{Size: size}
	})
}

func (a *App) titleBar(gtx layout.Context) layout.Dimensions {
	if a.minClick.Clicked(gtx) {
		a.window.Perform(system.ActionMinimize)
	}
	if a.maxClick.Clicked(gtx) {
		if a.maximized {
			a.window.Perform(system.ActionUnmaximize)
		} else {
			a.window.Perform(system.ActionMaximize)
		}
	}
	if a.closeClick.Clicked(gtx) {
		a.window.Perform(system.ActionClose)
	}
	if a.backClick.Clicked(gtx) {
		if a.tabsOn() {
			a.post(func() { a.tabStep(-1) })
		} else {
			a.post(func() { a.travel(&a.back, &a.forward) })
		}
	}
	if a.forwardClick.Clicked(gtx) {
		if a.tabsOn() {
			a.post(func() { a.tabStep(1) })
		} else {
			a.post(func() { a.travel(&a.forward, &a.back) })
		}
	}
	height := gtx.Dp(32)
	if a.tabsOn() {
		height = gtx.Dp(40)
	}
	gtx.Constraints = layout.Exact(image.Pt(gtx.Constraints.Max.X, height))
	if a.client != nil {
		fill(gtx, railColor, gtx.Constraints.Max, 0)
	}
	button := func(c *widget.Clickable, i *widget.Icon, width, glyph unit.Dp, hover color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return iconButton(gtx, c, i, image.Pt(gtx.Dp(width), height), glyph, hover, false)
		})
	}
	maximize := iconMax
	if a.maximized {
		maximize = iconRestore
	}
	var parts []layout.FlexChild
	if a.client != nil {
		arrow := func(c *widget.Clickable, i *widget.Icon, usable bool) layout.FlexChild {
			if usable {
				return button(c, i, 36, 18, railColor)
			}
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				size, side := image.Pt(gtx.Dp(36), height), gtx.Dp(18)
				defer op.Offset(image.Pt((size.X-side)/2, (size.Y-side)/2)).Push(gtx.Ops).Pop()
				gtx.Constraints = layout.Exact(image.Pt(side, side))
				dim := mutedColor
				dim.A = 90
				i.Layout(gtx, dim)
				return layout.Dimensions{Size: size}
			})
		}
		canBack, canForward := len(a.back) > 0, len(a.forward) > 0
		if a.tabsOn() {
			canBack, canForward = a.canTabBack(), a.canTabForward()
		}
		parts = append(parts, arrow(&a.backClick, iconBack, canBack), arrow(&a.forwardClick, iconForward, canForward))
	}
	parts = append(parts, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
		if a.tabsOn() {
			return a.tabStrip(gtx)
		}
		size := gtx.Constraints.Max
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
		title := "Moreno.Cord"
		if a.client != nil {
			if title = a.guildName; title == "Direct Messages" && !a.channel.IsValid() {
				title = "Friends"
			}
		}
		lean := gtx.Dp(138)
		if a.client != nil {
			lean = gtx.Dp(210 - 72)
		}
		defer op.Offset(image.Pt(lean/2, 0)).Push(gtx.Ops).Pop()
		if a.client == nil {
			return layout.Dimensions{Size: size}
		}
		layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.titleIcon(gtx) }),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, font.Medium, 1, title) }),
			)
		})
		return layout.Dimensions{Size: size}
	}))
	if a.client != nil {
		if a.inboxClick.Clicked(gtx) {
			a.post(a.openInbox)
		}
		if a.helpClick.Clicked(gtx) {
			openURL("https://support.discord.com")
		}
		parts = append(parts, button(&a.inboxClick, iconInbox, 36, 19, railColor), button(&a.helpClick, iconHelp, 36, 19, railColor))
	}
	if windowControls {
		parts = append(parts, button(&a.minClick, iconMin, 46, 16, hoverColor), button(&a.maxClick, maximize, 46, 13, hoverColor), button(&a.closeClick, iconClose, 46, 17, alertColor))
	}
	return layout.Flex{}.Layout(gtx, parts...)
}

func (a *App) titleIcon(gtx layout.Context) layout.Dimensions {
	if a.client == nil {
		return logo(gtx, 18)
	}
	if g, err := a.client.Cabinet.Guild(a.guild); a.guild.IsValid() && err == nil {
		if g.Icon != "" {
			return a.avatar(gtx, g.IconURLWithType(discord.PNGImage)+"?size=64", g.Name, 18, 5)
		}
	}
	if a.guildName == "Direct Messages" && !a.channel.IsValid() {
		return glyph(gtx, "FriendsIcon", 18, textColor)
	}
	return logo(gtx, 18)
}
