package client

import (
	"slices"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

const (
	optInOff = 1 << 13
	optInOn  = 1 << 14
)

type GuildSettings struct {
	Muted         bool `json:"muted"`
	Notifications int  `json:"message_notifications"`
	Unreads       int  `json:"unread_setting"`
	HideMuted     bool `json:"hide_muted_channels"`
	Flags         int  `json:"flags"`
	Everyone      bool `json:"suppress_everyone"`
	Roles         bool `json:"suppress_roles"`
	Highlights    int  `json:"notify_highlights"`
	Events        bool `json:"mute_scheduled_events"`
	Push          bool `json:"mobile_push"`
}

func (s GuildSettings) ShowAll() bool { return s.Flags&optInOn == 0 }

func (c *Client) SetGuildSettings(id discord.GuildID, change map[string]any) (s GuildSettings, err error) {
	err = c.RequestJSON(&s, "PATCH", api.EndpointMe+"/guilds/"+id.String()+"/settings", httputil.WithJSONBody(change))
	if err == nil {
		c.hidden.Store(id, s.HideMuted)
	}
	return s, err
}

func (c *Client) MuteServer(id discord.GuildID, muted bool) (GuildSettings, error) {
	return c.SetGuildSettings(id, map[string]any{"muted": muted, "mute_config": nil})
}

func (c *Client) ShowAllChannels(id discord.GuildID, s GuildSettings, all bool) (GuildSettings, error) {
	flags := s.Flags &^ (optInOff | optInOn)
	if all {
		return c.SetGuildSettings(id, map[string]any{"flags": flags | optInOff})
	}
	return c.SetGuildSettings(id, map[string]any{"flags": flags | optInOn})
}

func (c *Client) ServerNick(id discord.GuildID, nick string) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String()+"/members/@me", httputil.WithJSONBody(map[string]any{"nick": nick}))
}

func (c *Client) NewCategory(id discord.GuildID, name string) error {
	return c.FastRequest("POST", api.EndpointGuilds+id.String()+"/channels", httputil.WithJSONBody(map[string]any{"name": name, "type": discord.GuildCategory}))
}

func (c *Client) NewEvent(id discord.GuildID, name, location, hours string) error {
	wait, err := strconv.ParseFloat(hours, 64)
	if err != nil {
		return err
	}
	start := time.Now().Add(time.Duration(wait * float64(time.Hour)))
	return c.FastRequest("POST", api.EndpointGuilds+id.String()+"/scheduled-events", httputil.WithJSONBody(map[string]any{"name": name, "privacy_level": 2, "entity_type": 3, "entity_metadata": map[string]any{"location": location}, "scheduled_start_time": start.UTC().Format(time.RFC3339), "scheduled_end_time": start.Add(time.Hour).UTC().Format(time.RFC3339)}))
}

func (c *Client) PauseActions(id discord.GuildID, hours int, invites, dms bool) error {
	until := time.Now().Add(time.Duration(hours) * time.Hour).UTC().Format(time.RFC3339)
	body := map[string]any{"invites_disabled_until": nil, "dms_disabled_until": nil}
	if invites && hours > 0 {
		body["invites_disabled_until"] = until
	}
	if dms && hours > 0 {
		body["dms_disabled_until"] = until
	}
	return c.FastRequest("PUT", api.EndpointGuilds+id.String()+"/incident-actions", httputil.WithJSONBody(body))
}

func (c *Client) GuildPermissions(id discord.GuildID) discord.Permissions {
	g, err := c.Cabinet.Guild(id)
	me, meErr := c.Cabinet.Me()
	if err != nil || meErr != nil {
		return 0
	}
	if g.OwnerID == me.ID {
		return discord.PermissionAll
	}
	m, err := c.Cabinet.Member(id, me.ID)
	if err != nil {
		if m, err = c.Member(id, me.ID); err != nil {
			return 0
		}
	}
	var out discord.Permissions
	roles, _ := c.Cabinet.Roles(id)
	for _, r := range roles {
		if r.ID == discord.RoleID(id) || slices.Contains(m.RoleIDs, r.ID) {
			out |= r.Permissions
		}
	}
	if out.Has(discord.PermissionAdministrator) {
		return discord.PermissionAll
	}
	return out
}

func (c *Client) Note(user discord.UserID) string {
	var out struct {
		Note string `json:"note"`
	}
	c.RequestJSON(&out, "GET", api.EndpointMe+"/notes/"+user.String())
	return out.Note
}

func (c *Client) SetNote(user discord.UserID, note string) error {
	return c.FastRequest("PUT", api.EndpointMe+"/notes/"+user.String(), httputil.WithJSONBody(map[string]any{"note": note}))
}

func (c *Client) Block(user discord.UserID) error {
	return c.FastRequest("PUT", relationships+"/"+user.String(), httputil.WithJSONBody(map[string]any{"type": 2}))
}

func (c *Client) Ignore(user discord.UserID) error {
	return c.FastRequest("PUT", relationships+"/"+user.String()+"/ignore")
}

func (c *Client) Nickname(id discord.GuildID, user discord.UserID, nick string) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+id.String()+"/members/"+user.String(), httputil.WithJSONBody(map[string]any{"nick": nick}))
}

func (c *Client) SetRole(id discord.GuildID, user discord.UserID, role discord.RoleID, on bool) error {
	method := "DELETE"
	if on {
		method = "PUT"
	}
	return c.FastRequest(method, api.EndpointGuilds+id.String()+"/members/"+user.String()+"/roles/"+role.String())
}
