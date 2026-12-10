package client

import (
	"strings"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Linked struct {
	ID, Name, Detail string
	Shown            bool
}

func (c *Client) Connections() ([]Linked, error) {
	var raw []struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Name       string `json:"name"`
		Visibility int    `json:"visibility"`
	}
	err := c.RequestJSON(&raw, "GET", api.Endpoint+"users/@me/connections")
	out := make([]Linked, len(raw))
	for i, r := range raw {
		out[i] = Linked{ID: r.Type + "/" + r.ID, Name: r.Name, Detail: r.Type, Shown: r.Visibility == 1}
	}
	return out, err
}

func (c *Client) ShowConnection(id string, shown bool) error {
	visibility := 0
	if shown {
		visibility = 1
	}
	return c.FastRequest("PATCH", api.Endpoint+"users/@me/connections/"+id, httputil.WithJSONBody(map[string]any{"visibility": visibility}))
}

func (c *Client) Disconnect(id string) error {
	return c.FastRequest("DELETE", api.Endpoint+"users/@me/connections/"+id)
}

func (c *Client) AuthorizedApps() ([]Linked, error) {
	var raw []struct {
		ID          string   `json:"id"`
		Scopes      []string `json:"scopes"`
		Application struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"application"`
	}
	err := c.RequestJSON(&raw, "GET", api.Endpoint+"oauth2/tokens")
	out := make([]Linked, len(raw))
	for i, r := range raw {
		out[i] = Linked{ID: r.ID, Name: r.Application.Name, Detail: strings.Join(r.Scopes, ", ")}
	}
	return out, err
}

func (c *Client) Deauthorize(id string) error {
	return c.FastRequest("DELETE", api.Endpoint+"oauth2/tokens/"+id)
}

func (c *Client) Sessions() ([]Linked, error) {
	var raw struct {
		Sessions []struct {
			Hash string `json:"id_hash"`
			Info struct {
				OS       string `json:"os"`
				Platform string `json:"platform"`
				Location string `json:"location"`
			} `json:"client_info"`
		} `json:"user_sessions"`
	}
	err := c.RequestJSON(&raw, "GET", api.Endpoint+"auth/sessions")
	out := make([]Linked, len(raw.Sessions))
	for i, s := range raw.Sessions {
		out[i] = Linked{ID: s.Hash, Name: s.Info.OS + " · " + s.Info.Platform, Detail: s.Info.Location}
	}
	return out, err
}
