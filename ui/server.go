package ui

import (
	"image"
	"strconv"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) dialog(title string, fields []client.Component, submit func(map[string]string)) {
	a.openModal(client.Modal{Title: title, Components: fields})
	a.submitModal, a.message, a.reactor, a.serverMenu = submit, nil, nil, false
}

func input(id, label, value string) client.Component {
	return client.Component{Type: 4, CustomID: id, Label: label, Value: value}
}

func (a *App) info(title string, load func() (string, error)) {
	go func() {
		text, err := load()
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
				return
			}
			a.dialog(title, []client.Component{{Type: 10, Content: text}}, nil)
		})
	}()
}

func (a *App) joinDialog() {
	c := a.client
	a.dialog("Add a Server", []client.Component{input("invite", "Join with an invite link", ""), input("name", "Or create a server named", "")}, func(v map[string]string) {
		if v["invite"] != "" {
			a.async(func() error { return c.JoinServer(v["invite"]) })
		} else if v["name"] != "" {
			a.async(func() error { return c.NewServer(v["name"]) })
		}
	})
}

func (a *App) moderate(user discord.UserID, name string) {
	c, guild := a.client, a.guild
	action := client.Component{Type: 3, CustomID: "action", Label: "Action", Options: []client.Choice{{Label: "Timeout", Value: "timeout"}, {Label: "Remove timeout", Value: "clear"}, {Label: "Kick", Value: "kick"}, {Label: "Ban", Value: "ban"}}}
	a.dialog("Moderate "+name, []client.Component{action, input("minutes", "Timeout minutes", "10")}, func(v map[string]string) {
		minutes, _ := strconv.Atoi(v["minutes"])
		switch v["action"] {
		case "timeout":
			a.async(func() error { return c.Timeout(guild, user, minutes) })
		case "clear":
			a.async(func() error { return c.Timeout(guild, user, 0) })
		case "kick":
			a.async(func() error { return c.Kick(guild, user) })
		case "ban":
			a.async(func() error { return c.BanUser(guild, user) })
		}
	})
}

func (a *App) forwardDialog(m *message) {
	c, from := a.client, m.Message
	a.message = nil
	go func() {
		channels, err := c.DirectChannels()
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
				return
			}
			field := client.Component{Type: 3, CustomID: "to", Label: "Send to"}
			for _, ch := range channels {
				field.Options = append(field.Options, client.Choice{Label: ch.Name, Value: ch.ID.String()})
			}
			a.dialog("Forward Message", []client.Component{field}, func(v map[string]string) {
				if id, err := discord.ParseSnowflake(v["to"]); err == nil {
					a.async(func() error { return c.Forward(from, discord.ChannelID(id)) })
				}
			})
		})
	}()
}

type serverActions struct {
	serverMenu               bool
	serverClick, serverShade widget.Clickable
	joinClick                widget.Clickable
	invitePeople             bool
	serverItems              [8]widget.Clickable
}

var serverEntries = [8]string{"Invite People", "Server Settings", "Create Channel", "Create Voice Channel", "Events", "Server Boosts", "Copy Server ID", "Leave Server"}

func (a *App) serverView(gtx layout.Context) layout.Dimensions {
	if !a.serverMenu || !a.guild.IsValid() {
		return layout.Dimensions{}
	}
	c, guild, name, size := a.client, a.guild, a.guildName, gtx.Constraints.Max
	if a.serverShade.Clicked(gtx) {
		a.serverMenu = false
		gtx.Execute(op.InvalidateCmd{})
	}
	for i := range a.serverItems {
		if !a.serverItems[i].Clicked(gtx) {
			continue
		}
		a.serverMenu = false
		switch i {
		case 0:
			a.invitePeople = true
		case 1:
			a.dialog("Server Settings", []client.Component{input("name", "Server name", name)}, func(v map[string]string) { a.async(func() error { return c.RenameServer(guild, v["name"]) }) })
		case 2, 3:
			voice := i == 3
			a.dialog(serverEntries[i], []client.Component{input("name", "Channel name", "")}, func(v map[string]string) { a.async(func() error { return c.NewChannel(guild, v["name"], voice) }) })
		case 4:
			a.info("Events", func() (string, error) { return c.Events(guild) })
		case 5:
			a.info("Server Boosts", func() (string, error) { return c.Boosts(guild) })
		case 6:
			a.copy = guild.String()
		case 7:
			a.post(func() { a.askLeave(target{guild: guild, name: name}) })
		}
		gtx.Execute(op.InvalidateCmd{})
	}
	a.serverShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	defer op.Offset(image.Pt(gtx.Dp(82), gtx.Dp(84))).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Constraints{Max: size}
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = gtx.Dp(220), gtx.Dp(220)
	background(gtx, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		for i, entry := range serverEntries {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.menuRow(gtx, &a.serverItems[i], entry, "") }))
		}
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	return layout.Dimensions{Size: size}
}
