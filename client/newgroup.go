package client

import (
	"strings"
	"sync"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

func (c *Client) NewGroup(users []discord.UserID) (discord.ChannelID, error) {
	var ch discord.Channel
	if err := c.RequestJSON(&ch, "POST", api.EndpointMe+"/channels", httputil.WithJSONBody(map[string]any{"recipients": users})); err != nil {
		return 0, err
	}
	c.Cabinet.ChannelSet(&ch, false)
	return ch.ID, nil
}

var appIcons sync.Map

func SmallImage(a discord.Activity) string {
	if a.Assets == nil || a.Assets.SmallImage == "" {
		return ""
	}
	if path, external := strings.CutPrefix(a.Assets.SmallImage, "mp:"); external {
		return "https://media.discordapp.net/" + path
	}
	return cdn + "app-assets/" + a.AppID.String() + "/" + a.Assets.SmallImage + ".png?size=64"
}

func (c *Client) AppIcon(id discord.AppID) string {
	if !id.IsValid() {
		return ""
	}
	if url, ok := appIcons.LoadOrStore(id, ""); ok {
		return url.(string)
	}
	go func() {
		var app struct {
			Icon string `json:"icon"`
		}
		if c.RequestJSON(&app, "GET", api.Endpoint+"applications/"+id.String()+"/rpc") == nil && app.Icon != "" {
			appIcons.Store(id, cdn+"app-icons/"+id.String()+"/"+app.Icon+".png?size=64")
		}
	}()
	return ""
}
