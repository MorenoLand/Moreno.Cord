package client

import (
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Event struct {
	ID          string
	Name        string
	Description string
	Start, End  time.Time
	Status      int
	Type        int
	ChannelID   discord.ChannelID
	CreatorID   discord.UserID
	UserCount   int
}

func (c *Client) ScheduledEvents(guildID discord.GuildID) ([]Event, error) {
	var list []struct {
		ID          string            `json:"id"`
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Start       time.Time         `json:"scheduled_start_time"`
		End         time.Time         `json:"scheduled_end_time"`
		Status      int               `json:"status"`
		Type        int               `json:"entity_type"`
		ChannelID   discord.ChannelID `json:"channel_id"`
		CreatorID   discord.UserID    `json:"creator_id"`
		UserCount   int               `json:"user_count"`
	}
	if err := c.RequestJSON(&list, "GET", api.EndpointGuilds+guildID.String()+"/scheduled-events?with_user_count=true"); err != nil {
		return nil, err
	}
	events := make([]Event, len(list))
	for i, e := range list {
		events[i] = Event{ID: e.ID, Name: e.Name, Description: e.Description, Start: e.Start, End: e.End, Status: e.Status, Type: e.Type, ChannelID: e.ChannelID, CreatorID: e.CreatorID, UserCount: e.UserCount}
	}
	return events, nil
}

func (c *Client) SetEventStatus(guildID discord.GuildID, eventID string, status int) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+guildID.String()+"/scheduled-events/"+eventID, httputil.WithJSONBody(map[string]any{"status": status}))
}

func (c *Client) UpdateEvent(guildID discord.GuildID, eventID, name, description string, start, end time.Time, external bool) error {
	body := map[string]any{"name": name, "description": description, "scheduled_start_time": start.UTC().Format(time.RFC3339)}
	if external || !end.IsZero() {
		body["scheduled_end_time"] = end.UTC().Format(time.RFC3339)
	}
	return c.FastRequest("PATCH", api.EndpointGuilds+guildID.String()+"/scheduled-events/"+eventID, httputil.WithJSONBody(body))
}
