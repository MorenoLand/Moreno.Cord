package ui

import (
	"gioui.org/layout"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) threadRows(gtx layout.Context, main *menuList, t target, done func(func()) func(), copyText func(string) func()) {
	c, guild, id := a.client, a.guild, t.channel
	noun, joining, leaving := "Thread", "Join Thread", "Leave Thread"
	if t.post {
		noun, joining, leaving = "Post", "Follow Post", "Unfollow Post"
	}
	act := func(work func() error) func() { return done(func() { a.async(work) }) }
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() { c.MarkRead(id); a.post(a.refresh) }))
	main.line()
	if !a.threadJoined {
		main.row(gtx, "join", joining, "", "", false, act(func() error { return c.JoinThread(id, true) }))
	} else {
		main.row(gtx, "leave", leaving, "", "", false, act(func() error { return c.JoinThread(id, false) }))
		if a.threadMuted {
			main.row(gtx, "unmute", "Unmute "+noun, "", "", false, act(func() error { return c.MuteThread(id, map[string]any{"muted": false}) }))
		} else {
			main.row(gtx, "mute", "Mute "+noun, "", "›", false, func() { a.channelExpanded = "mute" })
		}
	}
	main.line()
	main.row(gtx, "link", "Copy Link", "", "", false, copyText("https://discord.com/channels/"+guild.String()+"/"+id.String()))
	ch, err := c.Cabinet.Channel(id)
	manage := c.GuildPermissions(guild).Has(discord.PermissionManageThreads)
	me, meErr := c.Cabinet.Me()
	if manage || err == nil && meErr == nil && ch.OwnerID == me.ID {
		main.line()
		main.row(gtx, "edit", "Edit "+noun, "", "", false, done(func() {
			a.post(func() {
				name := input("name", noun+" Name", "")
				name.Value = t.name
				a.dialog("Edit "+noun, []client.Component{name}, func(v map[string]string) {
					a.async(func() error { return c.SetThread(id, map[string]any{"name": v["name"]}) })
				})
				a.submitText = "Save Changes"
			})
		}))
		main.row(gtx, "close", "Close "+noun, "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true}) }))
	}
	if manage {
		main.row(gtx, "lock", "Lock "+noun, "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true, "locked": true}) }))
		main.row(gtx, "delete", "Delete "+noun, "", "", true, done(func() {
			a.post(func() {
				a.dialog("Delete "+noun, []client.Component{{Type: 10, Content: "Are you sure you want to delete " + t.name + "? This cannot be undone."}}, func(map[string]string) { a.async(func() error { return c.DeleteChannelNow(id) }) })
				a.submitText = "Delete " + noun
			})
		}))
	}
	main.line()
	main.row(gtx, "id", "Copy "+noun+" ID", "", "", false, copyText(id.String()))
}
