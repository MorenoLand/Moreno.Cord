package client

import (
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

type FeedEntry struct {
	Author        discord.UserID
	Title, Image  string
	Detail, AppID string
}

func (c *Client) Feed() ([]FeedEntry, error) {
	var reply struct {
		Entries []struct {
			Content struct {
				Author  discord.UserID `json:"author_id"`
				Started time.Time      `json:"started_at"`
				Traits  []struct {
					Type     int  `json:"type"`
					Count    int  `json:"count"`
					Duration int  `json:"duration_seconds"`
					Live     bool `json:"is_live"`
				} `json:"traits"`
				Extra struct {
					Game   string `json:"game_name"`
					AppID  string `json:"application_id"`
					Artist struct {
						Name string `json:"name"`
						Hash string `json:"image_hash"`
					} `json:"artist"`
				} `json:"extra"`
			} `json:"content"`
		} `json:"entries"`
	}
	if err := c.RequestJSON(&reply, "GET", api.Endpoint+"content-inventory/users/@me"); err != nil {
		return nil, err
	}
	var out []FeedEntry
	var apps []string
	for _, e := range reply.Entries {
		x := e.Content
		entry := FeedEntry{Author: x.Author, Title: x.Extra.Game, AppID: x.Extra.AppID}
		if x.Extra.Artist.Name != "" {
			entry.Title, entry.Image = x.Extra.Artist.Name, "https://i.scdn.co/image/"+x.Extra.Artist.Hash
		}
		if entry.Title == "" {
			continue
		}
		for _, t := range x.Traits {
			switch {
			case t.Type == 12:
				entry.Detail = plural(t.Count, "track") + " this week"
			case t.Type == 2 && t.Duration >= 3600:
				entry.Detail = plural(t.Duration/3600, "hr") + " played"
			case t.Type == 2:
				entry.Detail = plural(t.Duration/60, "min") + " played"
			}
		}
		if entry.Detail == "" && !x.Started.IsZero() {
			entry.Detail = plural(max(int(time.Since(x.Started).Hours()/24), 0), "day") + " ago"
		}
		if entry.AppID != "" {
			apps = append(apps, "application_ids="+entry.AppID)
		}
		out = append(out, entry)
	}
	if len(apps) > 0 {
		var found []struct{ ID, Icon string }
		if err := c.RequestJSON(&found, "GET", api.Endpoint+"applications/public?"+strings.Join(apps, "&")); err == nil {
			for i := range out {
				for _, a := range found {
					if a.ID == out[i].AppID && a.Icon != "" {
						out[i].Image = cdn + "app-icons/" + a.ID + "/" + a.Icon + ".png?size=128"
					}
				}
			}
		}
	}
	return out, nil
}

func plural(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return strconv.Itoa(n) + " " + word
}
