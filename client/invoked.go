package client

import "github.com/diamondburned/arikawa/v3/discord"

func (c *Client) recordInvoker(message map[string]any) {
	meta, _ := message["interaction_metadata"].(map[string]any)
	owners, _ := meta["authorizing_integration_owners"].(map[string]any)
	user, _ := meta["user"].(map[string]any)
	if _, userInstall := owners["1"]; !userInstall || len(owners) != 1 {
		return
	}
	id, _ := message["id"].(string)
	invoker, _ := user["id"].(string)
	m, err := discord.ParseSnowflake(id)
	u, userErr := discord.ParseSnowflake(invoker)
	if err == nil && userErr == nil {
		c.invoked.Store(discord.MessageID(m), discord.UserID(u))
	}
}

func (c *Client) Invoker(id discord.MessageID) discord.UserID {
	user, _ := c.invoked.Load(id)
	u, _ := user.(discord.UserID)
	return u
}
