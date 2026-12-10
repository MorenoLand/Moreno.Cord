package client

import (
	"context"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/diamondburned/arikawa/v3/utils/ws"
)

type presenceCommand struct {
	Since      int              `json:"since"`
	Activities []map[string]any `json:"activities"`
	Status     string           `json:"status"`
	AFK        bool             `json:"afk"`
}

func (*presenceCommand) Op() ws.OpCode           { return 3 }
func (*presenceCommand) EventType() ws.EventType { return "" }

func (c *Client) SetActivities(ctx context.Context, list []map[string]any) error {
	status := c.Status()
	if status == discord.OfflineStatus {
		status = discord.InvisibleStatus
	}
	return c.Gateway().Send(ctx, &presenceCommand{Activities: list, Status: string(status)})
}

func (c *Client) RPCUser() map[string]any {
	me, err := c.Me()
	if err != nil {
		return map[string]any{}
	}
	return map[string]any{"id": me.ID.String(), "username": me.Username, "global_name": me.DisplayName, "discriminator": "0", "avatar": me.Avatar, "bot": false}
}

func (c *Client) ResolveActivity(appID string, in map[string]any) map[string]any {
	out := map[string]any{"application_id": appID, "name": "Game", "type": 0}
	for _, key := range []string{"name", "type", "details", "state", "party", "secrets", "instance", "status_display_type", "details_url", "state_url"} {
		if v, ok := in[key]; ok {
			out[key] = v
		}
	}
	var app struct {
		Name string `json:"name"`
	}
	if c.RequestJSON(&app, "GET", api.Endpoint+"oauth2/applications/"+appID+"/rpc") == nil && app.Name != "" {
		if _, ok := in["name"]; !ok {
			out["name"] = app.Name
		}
	}
	if times, ok := in["timestamps"].(map[string]any); ok {
		for key, v := range times {
			if t, ok := v.(float64); ok && t < 1e11 {
				times[key] = t * 1000
			}
		}
		out["timestamps"] = times
	}
	if assets, ok := in["assets"].(map[string]any); ok {
		out["assets"] = c.resolveAssets(appID, assets)
	}
	if buttons, ok := in["buttons"].([]any); ok {
		var labels, urls []any
		for _, b := range buttons {
			if m, ok := b.(map[string]any); ok {
				labels, urls = append(labels, m["label"]), append(urls, m["url"])
			}
		}
		out["buttons"], out["metadata"] = labels, map[string]any{"button_urls": urls}
	}
	return out
}

func (c *Client) resolveAssets(appID string, assets map[string]any) map[string]any {
	var named []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	c.RequestJSON(&named, "GET", api.Endpoint+"oauth2/applications/"+appID+"/assets")
	for _, key := range []string{"large_image", "small_image"} {
		value, ok := assets[key].(string)
		if !ok {
			continue
		}
		if strings.HasPrefix(value, "http") {
			var external []struct {
				Path string `json:"external_asset_path"`
			}
			if c.RequestJSON(&external, "POST", api.Endpoint+"applications/"+appID+"/external-assets", httputil.WithJSONBody(map[string]any{"urls": []string{value}})) == nil && len(external) > 0 {
				assets[key] = "mp:" + external[0].Path
			}
			continue
		}
		for _, a := range named {
			if strings.EqualFold(a.Name, value) {
				assets[key] = a.ID
			}
		}
	}
	return assets
}
