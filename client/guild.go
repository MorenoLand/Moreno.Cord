package client

import (
	"fmt"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func (c *Client) JoinServer(invite string) error {
	code := strings.TrimSpace(invite)
	code = code[strings.LastIndexByte(code, '/')+1:]
	return c.FastRequest("POST", api.EndpointInvites+code, httputil.WithJSONBody(map[string]any{}))
}

func (c *Client) NewServer(name string) error {
	return c.FastRequest("POST", api.Endpoint+"guilds", httputil.WithJSONBody(map[string]any{"name": name}))
}

func (c *Client) RenameServer(id discord.GuildID, name string) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String(), httputil.WithJSONBody(map[string]any{"name": name}))
}

func (c *Client) NewChannel(id discord.GuildID, name string, voice bool) error {
	kind := discord.GuildText
	if voice {
		kind = discord.GuildVoice
	}
	return c.FastRequest("POST", api.EndpointGuilds+id.String()+"/channels", httputil.WithJSONBody(map[string]any{"name": name, "type": kind}))
}

func (c *Client) Events(id discord.GuildID) (string, error) {
	var events []struct {
		Name        string    `json:"name"`
		Description string    `json:"description"`
		Start       time.Time `json:"scheduled_start_time"`
	}
	if err := c.RequestJSON(&events, "GET", api.EndpointGuilds+id.String()+"/scheduled-events"); err != nil {
		return "", err
	}
	var out []string
	for _, e := range events {
		out = append(out, strings.TrimSpace(e.Start.Local().Format("Mon Jan 2, 3:04 PM")+" — "+e.Name+"\n"+e.Description))
	}
	if len(out) == 0 {
		return "No upcoming events.", nil
	}
	return strings.Join(out, "\n\n"), nil
}

func (c *Client) Boosts(id discord.GuildID) (string, error) {
	var g struct {
		Tier  int `json:"premium_tier"`
		Count int `json:"premium_subscription_count"`
	}
	err := c.RequestJSON(&g, "GET", api.EndpointGuilds+id.String())
	return fmt.Sprintf("Level %d\n%d boosts", g.Tier, g.Count), err
}

func (c *Client) Kick(guild discord.GuildID, user discord.UserID) error {
	return c.FastRequest("DELETE", api.EndpointGuilds+guild.String()+"/members/"+user.String())
}

func (c *Client) BanUser(guild discord.GuildID, user discord.UserID) error {
	return c.FastRequest("PUT", api.EndpointGuilds+guild.String()+"/bans/"+user.String(), httputil.WithJSONBody(map[string]any{}))
}

func (c *Client) Timeout(guild discord.GuildID, user discord.UserID, minutes int) error {
	var until any
	if minutes > 0 {
		until = time.Now().Add(time.Duration(minutes) * time.Minute).UTC().Format(time.RFC3339)
	}
	return c.FastRequest("PATCH", api.EndpointGuilds+guild.String()+"/members/"+user.String(), httputil.WithJSONBody(map[string]any{"communication_disabled_until": until}))
}

func (c *Client) Forward(from discord.Message, to discord.ChannelID) error {
	ref := map[string]any{"type": 1, "channel_id": from.ChannelID.String(), "message_id": from.ID.String()}
	return c.FastRequest("POST", api.EndpointChannels+to.String()+"/messages", httputil.WithJSONBody(map[string]any{"content": "", "message_reference": ref}))
}

func (c *Client) Reactors(m discord.Message) (string, error) {
	var out []string
	for _, r := range m.Reactions {
		users, err := c.State.Reactions(m.ChannelID, m.ID, r.Emoji.APIString(), 50)
		if err != nil {
			return "", err
		}
		names := make([]string, len(users))
		for i, u := range users {
			names[i] = UserName(u)
		}
		out = append(out, r.Emoji.Name+"  "+strings.Join(names, ", "))
	}
	return strings.Join(out, "\n\n"), nil
}
