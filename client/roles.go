package client

import "github.com/diamondburned/arikawa/v3/discord"

type RoleLook struct {
	Color       uint32
	Icon, Emoji string
}

func (c *Client) RoleLook(guildID discord.GuildID, id discord.UserID) (out RoleLook) {
	member, err := c.Cabinet.Member(guildID, id)
	if err != nil {
		c.MemberState.RequestMember(guildID, id)
		return out
	}
	color, icon := -1, -1
	for _, roleID := range member.RoleIDs {
		r, err := c.Cabinet.Role(guildID, roleID)
		if err != nil {
			continue
		}
		if r.Color != 0 && r.Position > color {
			color, out.Color = r.Position, uint32(r.Color)
		}
		if (r.Icon != "" || r.UnicodeEmoji != "") && r.Position > icon {
			icon, out.Icon, out.Emoji = r.Position, "", r.UnicodeEmoji
			if r.Icon != "" {
				out.Icon = cdn + "role-icons/" + r.ID.String() + "/" + string(r.Icon) + ".png?size=32"
			}
		}
	}
	return out
}
