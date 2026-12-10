package client

import (
	"strconv"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type PageItem struct {
	Label, Sub, Open, Input string
	Radio, Check, On        bool
	Danger, Primary         bool
	Do                      func(value string) error
}

type PageSection struct {
	Title, Note string
	Items       []PageItem
}

var auditActions = map[int]string{1: "Update Server", 10: "Create Channel", 11: "Update Channel", 12: "Delete Channel", 13: "Create Channel Permissions", 14: "Update Channel Permissions", 15: "Delete Channel Permissions", 20: "Kick Member", 21: "Prune Members", 22: "Ban Member", 23: "Unban Member", 24: "Update Member", 25: "Update Member Roles", 26: "Move Member", 27: "Disconnect Member", 28: "Add App", 30: "Create Role", 31: "Update Role", 32: "Delete Role", 40: "Create Invite", 41: "Update Invite", 42: "Delete Invite", 50: "Create Webhook", 51: "Update Webhook", 52: "Delete Webhook", 60: "Create Emoji", 61: "Update Emoji", 62: "Delete Emoji", 72: "Delete Messages", 73: "Bulk Delete Messages", 74: "Pin Message", 75: "Unpin Message", 80: "Add Integration", 81: "Update Integration", 82: "Remove Integration", 90: "Create Sticker", 91: "Update Sticker", 92: "Delete Sticker", 100: "Create Event", 101: "Update Event", 102: "Cancel Event", 110: "Create Thread", 111: "Update Thread", 112: "Delete Thread", 130: "Create Soundboard Sound", 131: "Update Soundboard Sound", 132: "Delete Soundboard Sound", 140: "Block Message", 141: "Flag Message", 142: "Time Out Member"}

type guildProfile struct {
	Tag         string `json:"tag"`
	Description string `json:"description"`
	BrandColor  string `json:"brand_color_primary"`
	Traits      []struct {
		Label string `json:"label"`
		Emoji string `json:"emoji_name"`
	} `json:"traits"`
}

var bannerColors = []string{"#f9a0d1", "#f01e43", "#fd8a1e", "#fbd13c", "#8c52ef", "#31a4f8", "#6ee3d1", "#57801e", "#2b2c31"}

func (c *Client) send(method, url string, body any) error {
	if body == nil {
		return c.FastRequest(method, url)
	}
	return c.FastRequest(method, url, httputil.WithJSONBody(body))
}

func (c *Client) ProfileColors(guild discord.GuildID) (PageSection, PageSection, error) {
	var p guildProfile
	url := api.EndpointGuilds + guild.String() + "/profile"
	err := c.RequestJSON(&p, "GET", url)
	colors := PageSection{Title: "Banner"}
	for _, color := range bannerColors {
		colors.Items = append(colors.Items, PageItem{Label: color, Radio: true, On: strings.EqualFold(p.BrandColor, color), Do: func(string) error { return c.send("PATCH", url, map[string]any{"brand_color_primary": color}) }})
	}
	traits := PageSection{Title: "Traits", Note: "Add up to 5 traits to show off your server's interests and personality."}
	for _, t := range p.Traits {
		traits.Items = append(traits.Items, PageItem{Label: strings.TrimSpace(t.Emoji + " " + t.Label)})
	}
	return colors, traits, err
}

func (c *Client) GuildPage(guild discord.GuildID, page string) (out []PageSection, err error) {
	base := api.EndpointGuilds + guild.String()
	g, err := c.Cabinet.Guild(guild)
	if err != nil {
		return nil, err
	}
	patch := func(field string, value any) func(string) error {
		return func(string) error { return c.EditServer(guild, map[string]any{field: value}) }
	}
	choices := func(title, note, field string, current int, labels, subs []string) PageSection {
		s := PageSection{Title: title, Note: note}
		for i, label := range labels {
			item := PageItem{Label: label, Radio: true, On: i == current, Do: patch(field, i)}
			if i < len(subs) {
				item.Sub = subs[i]
			}
			s.Items = append(s.Items, item)
		}
		return s
	}
	remove := func(label, url string) PageItem {
		return PageItem{Label: label, Danger: true, Do: func(string) error { return c.send("DELETE", url, nil) }}
	}
	switch page {
	case "Safety Setup":
		return []PageSection{
			choices("Verification Level", "Members of the server must meet the following criteria before they can send messages in text channels or initiate a direct message conversation.", "verification_level", int(g.Verification), []string{"None", "Low", "Medium", "High", "Highest"}, []string{"Unrestricted", "Must have a verified email on their Discord account.", "Must also be registered on Discord for longer than 5 minutes.", "Must also be a member of this server for longer than 10 minutes.", "Must have a verified phone on their Discord account."}),
			choices("Explicit content filter", "Automatically scan and delete media sent in this server that contains explicit content.", "explicit_content_filter", int(g.ExplicitFilter), []string{"Don't scan any media content", "Scan media content from members without a role", "Scan media content from all members"}, nil),
			{Title: "Require 2FA for moderator actions", Items: []PageItem{{Label: "Require 2FA for moderator actions", Check: true, On: int(g.MFA) == 1, Do: func(string) error { return c.send("POST", base+"/mfa", map[string]any{"level": 1 - int(g.MFA)}) }}}},
		}, nil
	case "Audit Log":
		var log struct {
			Entries []struct {
				ID     discord.Snowflake `json:"id"`
				User   discord.UserID    `json:"user_id"`
				Type   int               `json:"action_type"`
				Reason string            `json:"reason"`
			} `json:"audit_log_entries"`
			Users []discord.User `json:"users"`
		}
		err = c.RequestJSON(&log, "GET", base+"/audit-logs?limit=100")
		names := map[discord.UserID]string{}
		for _, u := range log.Users {
			names[u.ID] = UserName(u)
		}
		s := PageSection{}
		for _, e := range log.Entries {
			action := auditActions[e.Type]
			if action == "" {
				action = strconv.Itoa(e.Type)
			}
			sub := e.ID.Time().Local().Format("1/2/2006 3:04 PM")
			if e.Reason != "" {
				sub += " — " + e.Reason
			}
			s.Items = append(s.Items, PageItem{Label: names[e.User] + " · " + action, Sub: sub})
		}
		return []PageSection{s}, err
	case "Integrations":
		var hooks []struct {
			ID      discord.Snowflake `json:"id"`
			Name    string            `json:"name"`
			Channel discord.ChannelID `json:"channel_id"`
		}
		err = c.RequestJSON(&hooks, "GET", base+"/webhooks")
		webhooks := PageSection{Title: "Webhooks", Note: "Webhooks are a simple way to post messages from other apps and websites into Discord using internet magic."}
		for _, h := range hooks {
			name := h.Name
			if ch, err := c.Cabinet.Channel(h.Channel); err == nil {
				name += "  #" + ch.Name
			}
			webhooks.Items = append(webhooks.Items, PageItem{Label: name}, remove("Delete Webhook", api.Endpoint+"webhooks/"+h.ID.String()))
		}
		var list []struct {
			ID   discord.Snowflake `json:"id"`
			Name string            `json:"name"`
		}
		if e := c.RequestJSON(&list, "GET", base+"/integrations"); err == nil {
			err = e
		}
		apps := PageSection{Title: "Bots and Apps"}
		for _, i := range list {
			apps.Items = append(apps.Items, PageItem{Label: i.Name}, remove("Remove Integration", base+"/integrations/"+i.ID.String()))
		}
		return []PageSection{webhooks, apps}, err
	case "Soundboard":
		var sounds struct {
			Items []struct {
				ID    discord.Snowflake `json:"sound_id"`
				Name  string            `json:"name"`
				Emoji string            `json:"emoji_name"`
			} `json:"items"`
		}
		err = c.RequestJSON(&sounds, "GET", base+"/soundboard-sounds")
		s := PageSection{Title: "Soundboard"}
		for _, o := range sounds.Items {
			s.Items = append(s.Items, PageItem{Label: strings.TrimSpace(o.Emoji + " " + o.Name)}, remove("Delete", base+"/soundboard-sounds/"+o.ID.String()))
		}
		return []PageSection{s}, err
	case "Server Template":
		var list []struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Uses  int    `json:"usage_count"`
			Dirty bool   `json:"is_dirty"`
		}
		err = c.RequestJSON(&list, "GET", base+"/templates")
		s := PageSection{Title: "Server Template"}
		if len(list) == 0 {
			s.Items = []PageItem{{Label: "Template title", Input: g.Name}, {Label: "Generate Template", Primary: true, Do: func(name string) error { return c.send("POST", base+"/templates", map[string]any{"name": name}) }}}
		}
		for _, t := range list {
			s.Items = append(s.Items, PageItem{Label: t.Name, Sub: "https://discord.new/" + t.Code + " · " + strconv.Itoa(t.Uses)})
			if t.Dirty {
				s.Items = append(s.Items, PageItem{Label: "Sync Template", Primary: true, Do: func(string) error { return c.send("PUT", base+"/templates/"+t.Code, nil) }})
			}
			s.Items = append(s.Items, remove("Delete", base+"/templates/"+t.Code))
		}
		return []PageSection{s}, err
	case "Community Overview":
		channels, _ := c.Cabinet.Channels(guild)
		pick := func(title, field string, current discord.ChannelID) PageSection {
			s := PageSection{Title: title}
			for _, ch := range channels {
				if ch.Type == discord.GuildText {
					s.Items = append(s.Items, PageItem{Label: ch.Name, Radio: true, On: ch.ID == current, Do: patch(field, ch.ID)})
				}
			}
			return s
		}
		return []PageSection{pick("Rules or Guidelines Channel", "rules_channel_id", g.RulesChannelID), pick("Community Updates Channel", "public_updates_channel_id", g.PublicUpdatesChannelID), {Title: "Server Primary Language", Items: []PageItem{{Label: g.PreferredLocale}}}}, nil
	case "Onboarding":
		var o struct {
			Enabled bool `json:"enabled"`
			Prompts []struct {
				Title   string `json:"title"`
				Options []struct {
					Title string `json:"title"`
				} `json:"options"`
			} `json:"prompts"`
			Channels []discord.ChannelID `json:"default_channel_ids"`
		}
		err = c.RequestJSON(&o, "GET", base+"/onboarding")
		state := "Onboarding is Disabled"
		if o.Enabled {
			state = "Onboarding is Enabled"
		}
		out = []PageSection{{Title: "Onboarding", Items: []PageItem{{Label: state, Check: true, On: o.Enabled, Do: func(string) error { return c.send("PUT", base+"/onboarding", map[string]any{"enabled": !o.Enabled}) }}}}, {Title: "Default Channels"}}
		for _, id := range o.Channels {
			if ch, e := c.Cabinet.Channel(id); e == nil {
				out[1].Items = append(out[1].Items, PageItem{Label: "# " + ch.Name})
			}
		}
		for _, p := range o.Prompts {
			s := PageSection{Title: p.Title}
			for _, option := range p.Options {
				s.Items = append(s.Items, PageItem{Label: option.Title})
			}
			out = append(out, s)
		}
		return out, err
	case "Access":
		join := PageSection{Title: "How can people join your server?"}
		features := map[discord.GuildFeature]bool{}
		for _, f := range g.Features {
			features[f] = true
		}
		apply, public := features["MEMBER_VERIFICATION_GATE_ENABLED"], features["DISCOVERABLE"]
		for _, o := range []struct {
			label, sub string
			on         bool
		}{{"Invite Only", "People can join your server directly with an invite", !apply && !public}, {"Apply to Join", "People must submit an application and be approved to join", apply && !public}, {"Discoverable", "Anyone can join your server directly through Server Discovery", public}} {
			join.Items = append(join.Items, PageItem{Label: o.label, Sub: o.sub, Radio: true, On: o.on})
		}
		return []PageSection{join}, nil
	case "Server Tag":
		var p guildProfile
		err = c.RequestJSON(&p, "GET", base+"/profile")
		return []PageSection{{Title: "Server Tag", Items: []PageItem{{Label: "Name", Input: p.Tag}, {Label: "Save Changes", Primary: true, Do: func(tag string) error { return c.send("PATCH", base+"/profile", map[string]any{"tag": tag}) }}}}}, err
	case "Server Insights":
		return []PageSection{{Items: []PageItem{{Label: "Server Insights", Primary: true, Open: "https://discord.com/developers/servers/" + guild.String()}}}}, nil
	case "Server Web Page":
		return []PageSection{{Items: []PageItem{{Label: "Server Web Page", Primary: true, Open: "https://discord.com/servers/" + guild.String()}}}}, nil
	}
	return nil, nil
}
