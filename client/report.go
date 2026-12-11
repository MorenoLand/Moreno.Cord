package client

import (
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type ReportNode struct {
	ID        int      `json:"id"`
	Header    string   `json:"header"`
	Subheader string   `json:"subheader"`
	Children  [][2]any `json:"children"`
	Button    *struct {
		Type string `json:"type"`
	} `json:"button"`
	Elements []any `json:"elements"`
}

type ReportMenu struct {
	Name     string                `json:"name"`
	Variant  string                `json:"variant"`
	Version  string                `json:"version"`
	Language string                `json:"language"`
	Root     int                   `json:"root_node_id"`
	Nodes    map[string]ReportNode `json:"nodes"`
}

func (c *Client) ReportMenu() (menu ReportMenu, err error) {
	err = c.RequestJSON(&menu, "GET", api.Endpoint+"reporting/menu/message")
	return menu, err
}

func (c *Client) Report(menu ReportMenu, path []int, channelID discord.ChannelID, id discord.MessageID) error {
	return c.FastRequest("POST", api.Endpoint+"reporting/message", httputil.WithJSONBody(map[string]any{"version": menu.Version, "variant": menu.Variant, "language": menu.Language, "breadcrumbs": path, "elements": map[string]any{}, "name": menu.Name, "channel_id": channelID.String(), "message_id": id.String()}))
}

func (c *Client) UserReportMenu() (menu ReportMenu, err error) {
	err = c.RequestJSON(&menu, "GET", api.Endpoint+"reporting/menu/user")
	return menu, err
}

func (c *Client) ReportUser(menu ReportMenu, path []int, userID discord.UserID, guildID discord.GuildID) error {
	body := map[string]any{"version": menu.Version, "variant": menu.Variant, "language": menu.Language, "breadcrumbs": path, "elements": map[string]any{}, "name": menu.Name, "user_id": userID.String()}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"reporting/user", httputil.WithJSONBody(body))
}

func (c *Client) ApplicationReportMenu() (menu ReportMenu, err error) {
	err = c.RequestJSON(&menu, "GET", api.Endpoint+"reporting/menu/application")
	return menu, err
}

func (c *Client) EventReportMenu() (menu ReportMenu, err error) {
	err = c.RequestJSON(&menu, "GET", api.Endpoint+"reporting/menu/guild_scheduled_event")
	return menu, err
}

func (c *Client) ReportEvent(menu ReportMenu, path []int, guildID discord.GuildID, eventID string) error {
	body := map[string]any{"version": menu.Version, "variant": menu.Variant, "language": menu.Language, "breadcrumbs": path, "elements": map[string]any{}, "name": menu.Name, "guild_id": guildID.String(), "guild_scheduled_event_id": eventID}
	return c.FastRequest("POST", api.Endpoint+"reporting/guild_scheduled_event", httputil.WithJSONBody(body))
}

func (c *Client) ReportApplication(menu ReportMenu, path []int, id discord.UserID, guildID discord.GuildID, channelID discord.ChannelID) error {
	body := map[string]any{"version": menu.Version, "variant": menu.Variant, "language": menu.Language, "breadcrumbs": path, "elements": map[string]any{}, "name": menu.Name, "application_id": id.String()}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	if channelID.IsValid() {
		body["channel_id"] = channelID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"reporting/application", httputil.WithJSONBody(body))
}
