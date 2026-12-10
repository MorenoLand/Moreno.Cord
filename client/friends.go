package client

import (
	"errors"
	"slices"
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

var relationships = api.EndpointMe + "/relationships"

type Friend struct {
	ID             discord.UserID
	Name, Username string
	Avatar         string
	Status         discord.Status
	Type           discord.RelationshipType
}

type Profile struct {
	Mutuals     []discord.User `json:"-"`
	User        discord.User   `json:"user"`
	Connections []struct {
		Type string `json:"type"`
		Name string `json:"name"`
	} `json:"connected_accounts"`
	Details struct {
		Bio      string `json:"bio"`
		Pronouns string `json:"pronouns"`
		Color    *int   `json:"accent_color"`
		Colors   []int  `json:"theme_colors"`
	} `json:"user_profile"`
	Badges []struct {
		Icon string `json:"icon"`
	} `json:"badges"`
	Friends int             `json:"mutual_friends_count"`
	Member  *discord.Member `json:"guild_member"`
	Guilds  []struct {
		ID discord.GuildID `json:"id"`
	} `json:"mutual_guilds"`
}

func (c *Client) User(id discord.UserID) discord.User {
	if u, ok := c.users.Load(id); ok {
		return u.(discord.User)
	}
	if p, err := c.PresenceStore.Presence(0, id); err == nil && p.User.Username != "" {
		return p.User
	}
	return discord.User{ID: id, Username: id.String()}
}

func (c *Client) Friends() []Friend {
	var ids []discord.UserID
	types := map[discord.UserID]discord.RelationshipType{}
	c.RelationshipState.Each(func(id discord.UserID, t discord.RelationshipType) bool {
		ids, types[id] = append(ids, id), t
		return false
	})
	list := make([]Friend, len(ids))
	for i, id := range ids {
		u := c.User(id)
		list[i] = Friend{ID: id, Name: c.Name(u), Username: u.Username, Avatar: AvatarURL(u), Status: c.status(0, id), Type: types[id]}
	}
	slices.SortFunc(list, func(a, b Friend) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return list
}

func (c *Client) AddFriend(username, note string) error {
	body := map[string]any{"username": strings.TrimPrefix(username, "@"), "discriminator": nil}
	if note != "" {
		body["note"] = note
	}
	return c.FastRequest("POST", relationships, httputil.WithJSONBody(body))
}

func (c *Client) AcceptFriend(id discord.UserID) error {
	return c.FastRequest("PUT", relationships+"/"+id.String(), httputil.WithJSONBody(map[string]any{}))
}

func (c *Client) RemoveFriend(id discord.UserID) error {
	return c.FastRequest("DELETE", relationships+"/"+id.String())
}

func (c *Client) Profile(userID discord.UserID, guildID discord.GuildID) (Profile, error) {
	var p Profile
	url := api.Endpoint + "users/" + userID.String() + "/profile?with_mutual_guilds=true&with_mutual_friends_count=true"
	if guildID.IsValid() {
		url += "&guild_id=" + guildID.String()
	}
	err := c.RequestJSON(&p, "GET", url)
	if err == nil && p.Friends > 0 {
		c.RequestJSON(&p.Mutuals, "GET", api.Endpoint+"users/"+userID.String()+"/relationships")
	}
	return p, err
}

func (c *Client) IsFriend(id discord.UserID) (friend bool) {
	c.RelationshipState.Each(func(other discord.UserID, t discord.RelationshipType) bool {
		friend = other == id && t == discord.FriendRelationship
		return friend
	})
	return friend
}

func (c *Client) FriendNickname(id discord.UserID, nick string) error {
	return c.FastRequest("PATCH", relationships+"/"+id.String(), httputil.WithJSONBody(map[string]any{"nickname": nick}))
}

func (c *Client) InviteTo(guildID discord.GuildID, userID discord.UserID) error {
	channels, err := c.Cabinet.Channels(guildID)
	if err != nil {
		return err
	}
	slices.SortFunc(channels, func(a, b discord.Channel) int { return a.Position - b.Position })
	for _, ch := range channels {
		if ch.Type != discord.GuildText || !c.Offline().HasPermissions(ch.ID, discord.PermissionCreateInstantInvite) {
			continue
		}
		link, err := c.Invite(ch.ID)
		if err != nil {
			return err
		}
		direct, err := c.DirectMessage(userID)
		if err != nil {
			return err
		}
		return c.Send(direct, link, 0, nil)
	}
	return errors.New("no channel in that server allows invites")
}

func (c *Client) RemoveRecipient(channelID discord.ChannelID, id discord.UserID) error {
	return c.FastRequest("DELETE", api.EndpointChannels+channelID.String()+"/recipients/"+id.String())
}

func (c *Client) GroupOwner(channelID discord.ChannelID, id discord.UserID) error {
	return c.FastRequest("PATCH", api.EndpointChannels+channelID.String(), httputil.WithJSONBody(map[string]any{"owner": id}))
}

func (c *Client) Presence(id discord.UserID) discord.Status { return c.status(0, id) }

func (c *Client) InGuild(id discord.ChannelID) bool {
	ch, err := c.Cabinet.Channel(id)
	return err == nil && ch.GuildID.IsValid()
}

func (c *Client) IsBot(id discord.UserID) bool { return c.User(id).Bot }
