package ui

import (
	"gioui.org/layout"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) threadRows(gtx layout.Context, main *menuList, t target, done func(func()) func(), copyText func(string) func()) {
	c, guild, id := a.client, a.guild, t.channel
	act := func(work func() error) func() { return done(func() { a.async(work) }) }
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() { c.MarkRead(id); a.post(a.refresh) }))
	main.line()
	if !a.threadJoined {
		main.row(gtx, "join", "Join Thread", "", "", false, act(func() error { return c.JoinThread(id, true) }))
	} else {
		main.row(gtx, "leave", "Leave Thread", "", "", false, act(func() error { return c.JoinThread(id, false) }))
		if a.threadMuted {
			main.row(gtx, "unmute", "Unmute Thread", "", "", false, act(func() error { return c.MuteThread(id, map[string]any{"muted": false}) }))
		} else {
			main.row(gtx, "mute", "Mute Thread", "", "›", false, func() { a.channelExpanded = "mute" })
		}
	}
	main.line()
	main.row(gtx, "link", "Copy Link", "", "", false, copyText("https://discord.com/channels/"+guild.String()+"/"+id.String()))
	ch, err := c.Cabinet.Channel(id)
	manage := c.GuildPermissions(guild).Has(discord.PermissionManageThreads)
	me, meErr := c.Cabinet.Me()
	if manage || err == nil && meErr == nil && ch.OwnerID == me.ID {
		main.line()
		main.row(gtx, "edit", "Edit Thread", "", "", false, done(func() {
			a.post(func() {
				name := input("name", "Thread Name", "")
				name.Value = t.name
				a.dialog("Edit Thread", []client.Component{name}, func(v map[string]string) {
					a.async(func() error { return c.SetThread(id, map[string]any{"name": v["name"]}) })
				})
				a.submitText = "Save Changes"
			})
		}))
		main.row(gtx, "close", "Close Thread", "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true}) }))
	}
	if manage {
		main.row(gtx, "lock", "Lock Thread", "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true, "locked": true}) }))
		main.row(gtx, "delete", "Delete Thread", "", "", true, done(func() {
			a.post(func() {
				a.dialog("Delete Thread", []client.Component{{Type: 10, Content: "Are you sure you want to delete " + t.name + "? This cannot be undone."}}, func(map[string]string) { a.async(func() error { return c.DeleteChannelNow(id) }) })
				a.submitText = "Delete Thread"
			})
		}))
	}
	main.line()
	main.row(gtx, "id", "Copy Thread ID", "", "", false, copyText(id.String()))
}
