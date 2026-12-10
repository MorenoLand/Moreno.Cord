package client

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Component struct {
	Type        int         `json:"type"`
	Style       int         `json:"style"`
	Label       string      `json:"label"`
	Description string      `json:"description"`
	Content     string      `json:"content"`
	CustomID    string      `json:"custom_id"`
	URL         string      `json:"url"`
	Placeholder string      `json:"placeholder"`
	Value       string      `json:"value"`
	Disabled    bool        `json:"disabled"`
	Required    bool        `json:"required"`
	MaxValues   int         `json:"max_values"`
	Components  []Component `json:"components"`
	Component   *Component  `json:"component"`
	Accessory   *Component  `json:"accessory"`
	Emoji       *struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Animated bool   `json:"animated"`
	} `json:"emoji"`
	Options []Choice `json:"options"`
}

type Choice struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

type Modal struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	CustomID    string      `json:"custom_id"`
	ChannelID   string      `json:"channel_id"`
	Components  []Component `json:"components"`
	Application struct {
		ID string `json:"id"`
	} `json:"application"`
}

func Components(m discord.Message) (list []Component) {
	if len(m.Components) == 0 {
		return nil
	}
	data, err := json.Marshal(m.Components)
	if err == nil {
		json.Unmarshal(data, &list)
	}
	return list
}

type Ring struct {
	ChannelID string   `json:"channel_id"`
	Ringing   []string `json:"ringing"`
}

func (c *Client) OnRing(f func(Ring)) { c.ring.Store(f) }

func (c *Client) showRing(raw []byte) {
	var r Ring
	if f, ok := c.ring.Load().(func(Ring)); ok && json.Unmarshal(raw, &r) == nil {
		f(r)
	}
}

func (c *Client) OnModal(f func(Modal)) { c.modal.Store(f) }

func (c *Client) showModal(raw []byte) {
	var m Modal
	if f, ok := c.modal.Load().(func(Modal)); ok && json.Unmarshal(raw, &m) == nil {
		f(m)
	}
}

func (c *Client) interact(body map[string]any, guildID discord.GuildID) error {
	session, _ := c.session.Load().(string)
	body["session_id"], body["nonce"] = session, strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10)
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"interactions", httputil.WithJSONBody(body))
}

func (c *Client) Press(m discord.Message, guildID discord.GuildID, comp Component, values []string) error {
	app := m.Author.ID.String()
	if m.ApplicationID.IsValid() {
		app = m.ApplicationID.String()
	}
	data := map[string]any{"component_type": comp.Type, "custom_id": comp.CustomID}
	if comp.Type != 2 {
		data["values"] = values
	}
	return c.interact(map[string]any{"type": 3, "application_id": app, "channel_id": m.ChannelID.String(), "message_id": m.ID.String(), "message_flags": m.Flags, "data": data}, guildID)
}

func (c *Client) SubmitModal(m Modal, guildID discord.GuildID, values map[string]string) error {
	var answer func(Component) map[string]any
	answer = func(comp Component) map[string]any {
		out := map[string]any{"type": comp.Type}
		switch {
		case comp.Component != nil:
			out["component"] = answer(*comp.Component)
		case len(comp.Components) > 0:
			var list []map[string]any
			for _, child := range comp.Components {
				list = append(list, answer(child))
			}
			out["components"] = list
		case comp.Type == 4:
			out["custom_id"], out["value"] = comp.CustomID, values[comp.CustomID]
		default:
			out["custom_id"], out["values"] = comp.CustomID, []string{values[comp.CustomID]}
		}
		return out
	}
	var list []map[string]any
	for _, comp := range m.Components {
		if comp.Type != 10 {
			list = append(list, answer(comp))
		}
	}
	return c.interact(map[string]any{"type": 5, "application_id": m.Application.ID, "channel_id": m.ChannelID, "data": map[string]any{"id": m.ID, "custom_id": m.CustomID, "components": list}}, guildID)
}

func (c *Client) MentionsMe(m discord.Message, guildID discord.GuildID) bool {
	me, err := c.Cabinet.Me()
	if err != nil || m.Author.ID == me.ID {
		return false
	}
	if m.MentionEveryone {
		return true
	}
	for _, u := range m.Mentions {
		if u.ID == me.ID {
			return true
		}
	}
	if member, err := c.Cabinet.Member(guildID, me.ID); err == nil {
		for _, role := range m.MentionRoleIDs {
			for _, mine := range member.RoleIDs {
				if role == mine {
					return true
				}
			}
		}
	}
	return false
}
