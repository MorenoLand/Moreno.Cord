package client

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Account struct {
	User struct {
		ID       discord.UserID `json:"id"`
		Username string         `json:"username"`
		Name     string         `json:"global_name"`
		Banner   string         `json:"banner"`
		Accent   *int           `json:"accent_color"`
	} `json:"user"`
	Details struct {
		Bio      string `json:"bio"`
		Pronouns string `json:"pronouns"`
		Colors   []int  `json:"theme_colors"`
	} `json:"user_profile"`
	Badges []struct {
		Icon string `json:"icon"`
	} `json:"badges"`
	Custom, Email string
}

type Pick struct {
	ID         string
	Name       string
	Image, URL string
}

func BannerURL(id discord.UserID, hash string) string {
	if hash == "" {
		return ""
	}
	ext := ".png"
	if strings.HasPrefix(hash, "a_") {
		ext = ".gif"
	}
	return cdn + "banners/" + id.String() + "/" + hash + ext + "?size=480"
}

func BadgeURL(icon string) string { return cdn + "badge-icons/" + icon + ".png" }

func (c *Client) Account() (Account, error) {
	var a Account
	me, err := c.Me()
	if err != nil {
		return a, err
	}
	var raw json.RawMessage
	if err := c.RequestJSON(&raw, "GET", api.Endpoint+"users/"+me.ID.String()+"/profile"); err != nil {
		return a, err
	}
	c.learn(raw)
	if err := json.Unmarshal(raw, &a); err != nil {
		return a, err
	}
	a.Email = me.Email
	var settings struct {
		Custom *struct {
			Text string `json:"text"`
		} `json:"custom_status"`
	}
	if c.RequestJSON(&settings, "GET", api.EndpointMe+"/settings") == nil && settings.Custom != nil {
		a.Custom = settings.Custom.Text
	}
	return a, nil
}

func (c *Client) SaveAccount(old Account, name, pronouns, bio, custom string) error {
	patch := func(url string, body any) error { return c.FastRequest("PATCH", url, httputil.WithJSONBody(body)) }
	if name != old.User.Name {
		if err := patch(api.EndpointMe, map[string]any{"global_name": name}); err != nil {
			return err
		}
	}
	if pronouns != old.Details.Pronouns || bio != old.Details.Bio {
		if err := patch(api.EndpointMe+"/profile", map[string]any{"pronouns": pronouns, "bio": bio}); err != nil {
			return err
		}
	}
	if custom != old.Custom {
		var status any
		if custom != "" {
			status = map[string]any{"text": custom}
		}
		return patch(api.EndpointMe+"/settings", map[string]any{"custom_status": status})
	}
	return nil
}

func (c *Client) Mentions() ([]discord.Message, error) {
	var msgs []discord.Message
	err := c.RequestJSON(&msgs, "GET", api.EndpointMe+"/mentions?roles=true&everyone=true&limit=25")
	return msgs, err
}

func (c *Client) LeaveGuild(id discord.GuildID) error {
	if err := c.FastRequest("DELETE", api.EndpointMe+"/guilds/"+id.String(), httputil.WithJSONBody(map[string]any{"lurking": false})); err != nil {
		return err
	}
	c.Cabinet.GuildRemove(id)
	return nil
}

func (c *Client) CloseDM(id discord.ChannelID, silent bool) error {
	if err := c.FastRequest("DELETE", api.EndpointChannels+id.String()+"?silent="+strconv.FormatBool(silent)); err != nil {
		return err
	}
	if ch, err := c.Cabinet.Channel(id); err == nil {
		c.Cabinet.ChannelRemove(ch)
	}
	return nil
}

func (c *Client) Unread() []Channel {
	var list []Channel
	direct, _ := c.DirectChannels()
	for _, ch := range direct {
		if ch.Unread || ch.Mentions {
			list = append(list, ch)
		}
	}
	guilds, _ := c.Cabinet.Guilds()
	for _, g := range guilds {
		channels, _ := c.GuildChannels(g.ID)
		for _, ch := range channels {
			if !ch.Category && !ch.Voice && (ch.Unread || ch.Mentions) {
				ch.Subtitle = g.Name
				list = append(list, ch)
			}
		}
	}
	return list
}

func (c *Client) MarkRead(id discord.ChannelID) {
	if ch, err := c.Cabinet.Channel(id); err == nil {
		c.ReadState.MarkRead(id, ch.LastMessageID)
	}
}

func (c *Client) GIFs(query string) ([]Pick, error) {
	var found []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Preview string `json:"preview"`
		Source  string `json:"gif_src"`
		Src     string `json:"src"`
	}
	endpoint := api.Endpoint + "gifs/trending-gifs?media_format=gif&provider=tenor"
	if query != "" {
		endpoint = api.Endpoint + "gifs/search?media_format=gif&provider=tenor&limit=40&q=" + url.QueryEscape(query)
	}
	if err := c.RequestJSON(&found, "GET", endpoint); err != nil {
		return nil, err
	}
	list := make([]Pick, 0, len(found))
	for _, g := range found {
		image := g.Src
		if image == "" {
			image = g.Source
		}
		list = append(list, Pick{Name: g.Title, Image: image, URL: g.URL})
	}
	return list, nil
}

func (c *Client) SendSticker(channelID discord.ChannelID, id string, reply discord.MessageID) error {
	body := map[string]any{"content": "", "sticker_ids": []string{id}}
	if reply.IsValid() {
		body["message_reference"] = map[string]any{"message_id": reply.String()}
	}
	return c.FastRequest("POST", api.EndpointChannels+channelID.String()+"/messages", httputil.WithJSONBody(body))
}

func (c *Client) MarkUnread(channelID discord.ChannelID, id discord.MessageID) error {
	return c.FastRequest("POST", api.EndpointChannels+channelID.String()+"/messages/"+(id-1).String()+"/ack", httputil.WithJSONBody(map[string]any{"manual": true, "mention_count": 0}))
}

func (c *Client) SetCustomStatus(text, emoji string, expires time.Time) error {
	var status any
	if text != "" || emoji != "" {
		fields := map[string]any{"text": text}
		if name, id, custom := strings.Cut(emoji, ":"); custom {
			fields["emoji_name"], fields["emoji_id"] = name, id
		} else if emoji != "" {
			fields["emoji_name"] = emoji
		}
		if !expires.IsZero() {
			fields["expires_at"] = expires.UTC().Format(time.RFC3339)
		}
		status = fields
	}
	return c.FastRequest("PATCH", api.EndpointMe+"/settings", httputil.WithJSONBody(map[string]any{"custom_status": status}))
}

func (c *Client) GIFCategories() ([]Pick, error) {
	var found struct {
		Categories []struct {
			Name string `json:"name"`
			Src  string `json:"src"`
		} `json:"categories"`
	}
	if err := c.RequestJSON(&found, "GET", api.Endpoint+"gifs/trending?media_format=gif&provider=tenor"); err != nil {
		return nil, err
	}
	list := make([]Pick, 0, len(found.Categories))
	for _, g := range found.Categories {
		list = append(list, Pick{Name: g.Name, Image: g.Src})
	}
	return list, nil
}
