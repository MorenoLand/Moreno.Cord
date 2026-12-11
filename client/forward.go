package client

import (
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

type Destination struct {
	ID        discord.ChannelID
	Name, Sub string
	Icon      string
	User      discord.UserID
	Status    discord.Status
	Server    bool
	Group     bool
	Slowmode  bool
}

func (c *Client) Destinations(query string) []Destination {
	query = strings.ToLower(query)
	var list []Destination
	add := func(d Destination) {
		if query == "" || strings.Contains(strings.ToLower(d.Name+" "+d.Sub), query) {
			list = append(list, d)
		}
	}
	direct, _ := c.DirectChannels()
	for _, ch := range direct {
		d := Destination{ID: ch.ID, Name: ch.Name, Icon: ch.Icon, User: ch.User, Status: ch.Status, Group: ch.Group}
		if rec, err := c.Cabinet.Channel(ch.ID); err == nil {
			if ch.Group {
				names := make([]string, 0, len(rec.DMRecipients))
				for _, u := range rec.DMRecipients {
					names = append(names, c.Name(u))
				}
				d.Sub = strings.Join(names, ", ")
			} else if len(rec.DMRecipients) > 0 {
				d.Sub = rec.DMRecipients[0].Username
			}
		}
		add(d)
	}
	guilds, _ := c.Cabinet.Guilds()
	for _, g := range guilds {
		channels, _ := c.Cabinet.Channels(g.ID)
		for _, ch := range channels {
			if ch.Type != discord.GuildText && ch.Type != discord.GuildAnnouncement || !c.CanSend(ch.ID) || !c.Offline().HasPermissions(ch.ID, discord.PermissionViewChannel) {
				continue
			}
			add(Destination{ID: ch.ID, Name: ch.Name, Sub: g.Name, Icon: g.IconURL() + "?size=96", Server: true, Slowmode: ch.UserRateLimit > 0})
		}
	}
	return list[:min(len(list), 200)]
}

func (c *Client) ForwardTo(from discord.Message, to []discord.ChannelID, note string) error {
	var first error
	for _, id := range to {
		if err := c.Forward(from, id); err != nil && first == nil {
			first = err
		}
		if note = strings.TrimSpace(note); note != "" {
			if err := c.Send(id, note, 0, nil); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (c *Client) DirectName(ch *discord.Channel) string {
	if ch.Name != "" {
		return ch.Name
	}
	names := make([]string, len(ch.DMRecipients))
	for i, u := range ch.DMRecipients {
		names[i] = c.Name(u)
	}
	return strings.Join(names, ", ")
}
