package client

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Listing struct {
	ID          discord.GuildID `json:"id"`
	Name        string          `json:"name"`
	Icon        string          `json:"icon"`
	Splash      string          `json:"discovery_splash"`
	Banner      string          `json:"banner"`
	Description string          `json:"description"`
	Vanity      string          `json:"vanity_url_code"`
	Members     int             `json:"approximate_member_count"`
	Online      int             `json:"approximate_presence_count"`
}

func (c *Client) Discover(query string, offset int) ([]Listing, error) {
	var out struct {
		Guilds []Listing `json:"guilds"`
	}
	values, path := url.Values{"limit": {"24"}, "offset": {strconv.Itoa(offset)}}, "discoverable-guilds"
	if query != "" {
		values.Set("query", query)
		path += "/search"
	}
	err := c.RequestJSON(&out, "GET", api.Endpoint+path+"?"+values.Encode())
	return out.Guilds, err
}

func (c *Client) JoinListing(l Listing) error {
	if l.Vanity != "" {
		return c.JoinServer(l.Vanity)
	}
	return c.FastRequest("PUT", api.EndpointGuilds+l.ID.String()+"/members/@me?lurker=false", httputil.WithJSONBody(map[string]any{}))
}

func (l Listing) IconURL() string {
	if l.Icon == "" {
		return ""
	}
	return cdn + "icons/" + l.ID.String() + "/" + l.Icon + ".png?size=96"
}

func (l Listing) CoverURL() string {
	switch {
	case l.Splash != "":
		return cdn + "discovery-splashes/" + l.ID.String() + "/" + l.Splash + ".jpg?size=512"
	case l.Banner != "":
		return cdn + "banners/" + l.ID.String() + "/" + l.Banner + ".jpg?size=512"
	}
	return ""
}

type App struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Cover       string `json:"cover_image"`
	Description string `json:"description"`
}

type Shelf struct {
	Title    string
	Position int
	Apps     []App
}

func (c *Client) AppShelves() ([]Shelf, error) {
	var out []struct {
		Title    string `json:"title"`
		Position int    `json:"position"`
		Items    []struct {
			App *App `json:"application"`
		} `json:"application_directory_collection_items"`
	}
	err := c.RequestJSON(&out, "GET", api.Endpoint+"application-directory-static/collections?locale=en-US")
	var shelves []Shelf
	for _, s := range out {
		shelf := Shelf{Title: s.Title, Position: s.Position}
		for _, item := range s.Items {
			if item.App != nil {
				shelf.Apps = append(shelf.Apps, *item.App)
			}
		}
		if len(shelf.Apps) > 0 {
			shelves = append(shelves, shelf)
		}
	}
	slices.SortStableFunc(shelves, func(a, b Shelf) int { return a.Position - b.Position })
	return shelves, err
}

func (c *Client) FindApps(query string, category int) ([]Shelf, error) {
	var out struct {
		Results []struct {
			Data App `json:"data"`
		} `json:"results"`
	}
	values := url.Values{"query": {query}}
	if category != 0 {
		values.Set("category_id", strconv.Itoa(category))
	}
	err := c.RequestJSON(&out, "GET", api.Endpoint+"application-directory/search?"+values.Encode())
	shelf := Shelf{Title: "Results"}
	for _, r := range out.Results {
		shelf.Apps = append(shelf.Apps, r.Data)
	}
	return []Shelf{shelf}, err
}

func (a App) IconURL() string {
	if a.Icon == "" {
		return ""
	}
	return cdn + "app-icons/" + a.ID + "/" + a.Icon + ".png?size=96"
}

func (a App) CoverURL() string {
	if a.Cover == "" {
		return ""
	}
	return cdn + "app-icons/" + a.ID + "/" + a.Cover + ".png?size=512"
}

type Bubble struct {
	ID         discord.ChannelID
	Name, Icon string
	Count      int
}

func (c *Client) Bubbles() (out []Bubble) {
	direct, _ := c.DirectChannels()
	for _, ch := range direct {
		if rs := c.ReadState.ReadState(ch.ID); rs != nil && rs.MentionCount > 0 {
			out = append(out, Bubble{ID: ch.ID, Name: ch.Name, Icon: ch.Icon, Count: rs.MentionCount})
		}
	}
	return out
}
