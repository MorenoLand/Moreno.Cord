package client

import (
	"net/url"
	"regexp"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

var InviteLink = regexp.MustCompile(`(?:discord\.gg|discord(?:app)?\.com/invite)/([\w-]+)`)

type Invite struct {
	Guild struct {
		ID     discord.GuildID `json:"id"`
		Name   string          `json:"name"`
		Icon   string          `json:"icon"`
		Banner string          `json:"banner"`
		Splash string          `json:"splash"`
	} `json:"guild"`
	Profile struct {
		Tag   string   `json:"tag"`
		Badge string   `json:"badge_hash"`
		Games []string `json:"game_application_ids"`
	} `json:"profile"`
	Icons   []string `json:"-"`
	Members int      `json:"approximate_member_count"`
	Online  int      `json:"approximate_presence_count"`
}

func (c *Client) InviteInfo(code string) (out Invite, err error) {
	err = c.RequestJSON(&out, "GET", api.EndpointInvites+code+"?with_counts=true")
	if err == nil {
		out.Icons = c.gameIcons(out.Profile.Games)
	}
	return out, err
}

func (c *Client) gameIcons(ids []string) (icons []string) {
	if len(ids) == 0 {
		return nil
	}
	var apps []struct {
		ID   string `json:"id"`
		Icon string `json:"icon"`
	}
	if c.RequestJSON(&apps, "GET", api.Endpoint+"applications/public?"+url.Values{"application_ids": ids}.Encode()) == nil {
		for _, app := range apps {
			if app.Icon != "" {
				icons = append(icons, cdn+"app-icons/"+app.ID+"/"+app.Icon+".png?size=64")
			}
		}
	}
	return icons
}

func (i Invite) IconURL() string {
	if i.Guild.Icon == "" {
		return ""
	}
	return cdn + "icons/" + i.Guild.ID.String() + "/" + i.Guild.Icon + ".png?size=128"
}

func (i Invite) BadgeURL() string {
	if i.Profile.Badge == "" {
		return ""
	}
	return cdn + "clan-badges/" + i.Guild.ID.String() + "/" + i.Profile.Badge + ".png?size=32"
}

func (i Invite) BannerURL() string {
	switch {
	case i.Guild.Banner != "":
		return cdn + "banners/" + i.Guild.ID.String() + "/" + i.Guild.Banner + ".png?size=512"
	case i.Guild.Splash != "":
		return cdn + "splashes/" + i.Guild.ID.String() + "/" + i.Guild.Splash + ".png?size=512"
	}
	return ""
}
