package client

import (
	"encoding/json"

	"github.com/diamondburned/arikawa/v3/api"
)

func (c *Client) learnAction(data []byte) {
	var body struct {
		Action *string `json:"required_action"`
	}
	if json.Unmarshal(data, &body) != nil {
		return
	}
	if body.Action == nil {
		c.required.Store("")
		return
	}
	c.required.Store(*body.Action)
}

func (c *Client) RequiredAction() string {
	action, _ := c.required.Load().(string)
	return action
}

func (c *Client) ResendVerification() (string, error) {
	me, err := c.Me()
	if err != nil {
		return "", err
	}
	return me.Email, c.RequestJSON(nil, "POST", api.Endpoint+"auth/verify/resend")
}
