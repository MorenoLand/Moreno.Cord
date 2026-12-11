package client

import (
	"regexp"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
)

var searchFilter = regexp.MustCompile(`(?i)\b(from|in|has|mentions|before|after):\s*("[^"]*"|\S+)`)

func (c *Client) searchData(ch *discord.Channel, query string) api.SearchData {
	data := api.SearchData{IncludeNSFW: true}
	data.Content = strings.Join(strings.Fields(searchFilter.ReplaceAllStringFunc(query, func(found string) string {
		m := searchFilter.FindStringSubmatch(found)
		kind, value := strings.ToLower(m[1]), strings.Trim(m[2], `"`)
		switch kind {
		case "from", "mentions":
			id := c.userNamed(ch, strings.TrimPrefix(value, "@"))
			if !id.IsValid() {
				return found
			}
			if kind == "from" {
				data.AuthorID = id
			} else {
				data.Mentions = id
			}
		case "in":
			if !ch.GuildID.IsValid() {
				return ""
			}
			channels, _ := c.Cabinet.Channels(ch.GuildID)
			for _, other := range channels {
				if ch.GuildID.IsValid() && strings.EqualFold(other.Name, strings.TrimPrefix(value, "#")) {
					data.ChannelID = other.ID
					return ""
				}
			}
			return found
		case "has":
			data.Has = strings.ToLower(value)
		case "before", "after":
			day, err := time.ParseInLocation(time.DateOnly, value, time.Local)
			if err != nil {
				return found
			}
			if kind == "before" {
				data.MaxID = discord.MessageID(discord.NewSnowflake(day))
			} else {
				data.MinID = discord.MessageID(discord.NewSnowflake(day.AddDate(0, 0, 1)))
			}
		}
		return ""
	})), " ")
	return data
}

func (c *Client) userNamed(ch *discord.Channel, name string) discord.UserID {
	users := append([]discord.User(nil), ch.DMRecipients...)
	if me, err := c.Cabinet.Me(); err == nil {
		users = append(users, *me)
	}
	if ch.GuildID.IsValid() {
		members, _ := c.Cabinet.Members(ch.GuildID)
		for _, m := range members {
			if strings.EqualFold(m.Nick, name) {
				return m.User.ID
			}
			users = append(users, m.User)
		}
	}
	for _, u := range users {
		if strings.EqualFold(u.Username, name) || strings.EqualFold(u.DisplayName, name) {
			return u.ID
		}
	}
	id, _ := discord.ParseSnowflake(name)
	return discord.UserID(id)
}
