package ui

import (
	"errors"
	"strconv"
	"strings"

	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) dialog(title string, fields []client.Component, submit func(map[string]string)) {
	a.openModal(client.Modal{Title: title, Components: fields})
	a.submitModal, a.message, a.reactor = submit, nil, nil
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

func (a *App) joinInvite(invite string) {
	c := a.client
	a.async(func() error {
		err := c.JoinServer(invite)
		if err == nil || !strings.Contains(err.Error(), "captcha_key") {
			return err
		}
		code := strings.TrimSpace(invite)
		openURL("https://discord.com/invite/" + code[strings.LastIndexByte(code, '/')+1:])
		return errors.New("This server asks for a captcha, so the invite was opened in your browser.")
	})
}

func (a *App) joinDialog() {
	c := a.client
	a.dialog("Add a Server", []client.Component{input("invite", "Join with an invite link", ""), input("name", "Or create a server named", "")}, func(v map[string]string) {
		if v["invite"] != "" {
			a.joinInvite(v["invite"])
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
	serverClick  widget.Clickable
	joinClick    widget.Clickable
	invitePeople bool
}
