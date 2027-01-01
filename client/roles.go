package client

import "github.com/diamondburned/arikawa/v3/discord"

type RoleLook struct {
	Color       uint32
	Colors      []int
	Icon, Emoji string
}

func (c *Client) recordRole(id any, colors map[string]any) {
	text, _ := id.(string)
	s, err := discord.ParseSnowflake(text)
	if err != nil {
		return
	}
	var list []int
	for _, name := range []string{"primary_color", "secondary_color", "tertiary_color"} {
		if value, ok := colors[name].(float64); ok {
			list = append(list, int(value))
		}
	}
	if len(list) < 2 {
		c.roleColors.Delete(discord.RoleID(s))
		return
	}
	c.roleColors.Store(discord.RoleID(s), list)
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
			color, out.Color, out.Colors = r.Position, uint32(r.Color), []int{int(r.Color)}
			if colors, ok := c.roleColors.Load(roleID); ok {
				out.Colors = colors.([]int)
			}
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
