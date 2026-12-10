package ui

import (
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) createDialog(category client.Channel) {
	c, guild := a.client, a.guild
	a.dialog("Create Channel", []client.Component{{Type: 4, CustomID: "name", Label: "Channel Name", Style: 1}}, func(values map[string]string) {
		if name := strings.TrimSpace(values["name"]); name != "" {
			a.async(func() error { return c.CreateChannel(guild, category.ID, name) })
		}
	})
	a.submitText = "Create Channel"
}

func (a *App) editDialog(id discord.ChannelID) {
	c := a.client
	ch, err := c.Cabinet.Channel(id)
	if err != nil {
		return
	}
	a.dialog("Edit Channel", []client.Component{{Type: 4, CustomID: "name", Label: "Channel Name", Style: 1, Value: ch.Name}, {Type: 4, CustomID: "topic", Label: "Channel Topic", Style: 2, Value: ch.Topic}}, func(values map[string]string) {
		a.async(func() error { return c.EditChannel(id, values["name"], values["topic"]) })
	})
	a.submitText = "Save Changes"
}

func (a *App) smallButton(gtx layout.Context, key, name, text string, run func()) layout.Dimensions {
	click := a.part(key)
	if click.Clicked(gtx) {
		a.post(run)
	}
	size := image.Pt(gtx.Dp(20), gtx.Dp(18))
	dims := clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		color := mutedColor
		if click.Hovered() {
			color = brightColor
		}
		defer op.Offset(image.Pt(gtx.Dp(2), gtx.Dp(1))).Push(gtx.Ops).Pop()
		glyph(gtx, name, 16, color)
		return layout.Dimensions{Size: size}
	})
	a.tip(gtx, click, size, text, true)
	return dims
}

func (a *App) channelButtons(gtx layout.Context, ch client.Channel) layout.Dimensions {
	id := ch.ID
	parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return a.smallButton(gtx, "channel/invite/"+id.String(), "GroupPlusIcon", "Create Invite", func() {
			c := a.client
			a.info("Invite", func() (string, error) { return c.Invite(id) })
		})
	})}
	if a.client.CanManage(id) {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.smallButton(gtx, "channel/edit/"+id.String(), "SettingsIcon", "Edit Channel", func() { a.editDialog(id) })
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
}

func (a *App) welcome(gtx layout.Context) layout.Dimensions {
	ch, err := a.client.Cabinet.Channel(a.channel)
	if err != nil {
		return layout.Dimensions{}
	}
	name, title, line := a.channelName, "Welcome to #"+a.channelName+"!", "This is the start of the #"+a.channelName+" channel."
	switch ch.Type {
	case discord.DirectMessage:
		title, line = name, "This is the beginning of your direct message history with "+name+"."
	case discord.GroupDM:
		title, line = name, "Welcome to the beginning of the "+name+" group."
	}
	return layout.Inset{Left: 16, Right: 16, Top: 16, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 {
					return a.avatar(gtx, client.AvatarURL(ch.DMRecipients[0]), name, 80, 40)
				}
				if ch.Type == discord.GroupDM {
					icon := ""
					if ch.Icon != "" {
						icon = ch.IconURL() + "?size=80"
					}
					return a.avatar(gtx, icon, name, 80, 40)
				}
				size := image.Pt(gtx.Dp(68), gtx.Dp(68))
				fill(gtx, activeColor, size, size.X/2)
				gtx.Constraints = layout.Exact(size)
				layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return a.label(gtx, 40, brightColor, font.Normal, 1, "#")
				})
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 30, brightColor, font.Bold, 2, title) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, mutedColor, font.Normal, 3, line) }),
		)
	})
}
