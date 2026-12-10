package client

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Recent struct {
	Member struct {
		User   discord.User `json:"user"`
		Nick   string       `json:"nick"`
		Joined time.Time    `json:"joined_at"`
	} `json:"member"`
	Invite string `json:"source_invite_code"`
}

type Boost struct {
	ID    discord.Snowflake `json:"id"`
	User  discord.User      `json:"user"`
	Ended bool              `json:"ended"`
}

func (c *Client) RecentMembers(guildID discord.GuildID, query string, limit int, after *Recent) (list []Recent, total int, err error) {
	filter := map[string]any{}
	if query != "" {
		filter["usernames"] = map[string]any{"or_query": []string{query}}
	}
	body := map[string]any{"limit": limit, "sort": 1, "and_query": filter, "or_query": map[string]any{}}
	if after != nil {
		body["after"] = map[string]any{"guild_joined_at": after.Member.Joined.UnixMilli(), "user_id": after.Member.User.ID.String()}
	}
	var reply struct {
		Members []Recent `json:"members"`
		Total   int      `json:"total_result_count"`
	}
	err = c.RequestJSON(&reply, "POST", api.EndpointGuilds+guildID.String()+"/members-search", httputil.WithJSONBody(body))
	return reply.Members, reply.Total, err
}

func (c *Client) BoostList(guildID discord.GuildID) (list []Boost, err error) {
	err = c.RequestJSON(&list, "GET", api.EndpointGuilds+guildID.String()+"/premium/subscriptions")
	return list, err
}

type Perk struct {
	ID, Name, About, Image string
	Price                  int
	Level, Active          bool
}

type localized string

func (l *localized) UnmarshalJSON(raw []byte) error {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		var named struct {
			Default string `json:"default"`
		}
		if err := json.Unmarshal(raw, &named); err != nil {
			return err
		}
		text = named.Default
	}
	*l = localized(text)
	return nil
}

func (c *Client) Perks(guildID discord.GuildID) (perks []Perk, err error) {
	var catalog []struct {
		SKU struct {
			ID          string    `json:"id"`
			Name        localized `json:"name"`
			Description localized `json:"description"`
			Meta        struct {
				Price int    `json:"boost_price"`
				Type  string `json:"category_type"`
				Image string `json:"static_image_url"`
			} `json:"powerup_metadata"`
		} `json:"sku"`
		Description localized `json:"description"`
	}
	if err = c.RequestJSON(&catalog, "GET", api.Endpoint+"store/published-listings/skus?application_id=1340102344645283891"); err != nil {
		return nil, err
	}
	var owned []struct {
		SKU string `json:"sku_id"`
	}
	err = c.RequestJSON(&owned, "GET", api.EndpointGuilds+guildID.String()+"/powerups")
	for _, entry := range catalog {
		s := entry.SKU
		about := string(entry.Description)
		if about == "" {
			about = string(s.Description)
		}
		active := slices.ContainsFunc(owned, func(o struct {
			SKU string `json:"sku_id"`
		}) bool {
			return o.SKU == s.ID
		})
		perks = append(perks, Perk{s.ID, string(s.Name), about, s.Meta.Image, s.Meta.Price, s.Meta.Type == "level", active})
	}
	slices.SortStableFunc(perks, func(x, y Perk) int { return cmp.Compare(x.Price, y.Price) })
	return perks, err
}
