package ui

import (
	"gioui.org/io/key"
	"gioui.org/layout"
	"github.com/diamondburned/arikawa/v3/discord"
	"slices"

	"morenocord/client"
)

func (a *App) threadRows(gtx layout.Context, main, side *menuList, t target, done func(func()) func(), copyText func(string) func()) {
	c, guild, id := a.client, a.guild, t.channel
	noun, joining, leaving := "Thread", "Join Thread", "Leave Thread"
	if t.post {
		noun, joining, leaving = "Post", "Follow Post", "Unfollow Post"
	}
	act := func(work func() error) func() { return done(func() { a.async(work) }) }
	expand := func(key string) func() {
		return func() {
			a.channelExpanded = key
		}
	}
	ch, err := c.Cabinet.Channel(id)
	if t.more {
		main.keys = map[string]layout.FlexChild{}
	}
	manage := c.GuildPermissions(guild).Has(discord.PermissionManageThreads)
	me, meErr := c.Cabinet.Me()
	own := manage || err == nil && meErr == nil && ch.OwnerID == me.ID
	forum := err == nil && c.IsForum(ch.ParentID)
	main.row(gtx, "read", "Mark As Read", "", "", false, done(func() { c.MarkRead(id); a.post(a.refresh) }))
	main.line()
	favorite := "Add to Favorites"
	if slices.Contains(a.prefs.Favorites, id) {
		favorite = "Remove from Favorites"
	}
	main.row(gtx, "favorite", favorite, "", "", false, done(func() { a.toggleFavorite(id) }))
	main.line()
	if a.threadJoined {
		main.row(gtx, "leave", leaving, "", "", false, act(func() error { return c.JoinThread(id, false) }))
	} else {
		main.row(gtx, "join", joining, "", "", false, act(func() error { return c.JoinThread(id, true) }))
	}
	if own {
		main.row(gtx, "close", "Close "+noun, "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true}) }))
		if manage {
			main.row(gtx, "lock", "Lock "+noun, "", "", false, act(func() error { return c.SetThread(id, map[string]any{"archived": true, "locked": true}) }))
		}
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
		if forum {
			main.row(gtx, "tags", "Edit Tags", "", "›", false, expand("tags"))
		}
	}
	main.row(gtx, "link", "Copy Link", "", "", false, copyText("https://discord.com/channels/"+guild.String()+"/"+id.String()))
	if a.threadJoined {
		main.line()
		if a.threadMuted {
			main.row(gtx, "unmute", "Unmute "+noun, "", "", false, act(func() error { return c.MuteThread(id, map[string]any{"muted": false}) }))
		} else {
			main.row(gtx, "mute", "Mute "+noun, "", "›", false, expand("mute"))
		}
		main.row(gtx, "notify", "Notification Settings", "", "›", false, expand("threadnotify"))
	}
	if manage {
		main.line()
		if forum {
			pin, flags := "Pin "+noun, 2
			if ch.Flags&2 != 0 {
				pin, flags = "Unpin "+noun, 0
			}
			main.row(gtx, "pin", pin, "", "", false, act(func() error { return c.SetThread(id, map[string]any{"flags": flags}) }))
		}
		main.row(gtx, "delete", "Delete "+noun, "", "", true, done(func() {
			a.post(func() {
				a.dialog("Delete "+noun, []client.Component{{Type: 10, Content: "Are you sure you want to delete " + t.name + "? This cannot be undone."}}, func(map[string]string) { a.async(func() error { return c.DeleteChannelNow(id) }) })
				a.submitText = "Delete " + noun
			})
		}))
	}
	main.line()
	if forum {
		if a.split == ch.ParentID {
			main.row(gtx, "full", "Open in Full View", "", "", false, done(func() {
				a.noSplit = true
				a.post(func() { a.openChannel(id) })
			}))
		} else {
			main.row(gtx, "split", "Open in Split View", "", "", false, done(func() {
				a.split = ch.ParentID
				a.post(func() { a.openChannel(id) })
			}))
		}
	}
	if a.channel == id {
		main.row(gtx, "top", "Jump To Top", "", "", false, done(func() { a.jumpTop() }))
	}
	main.row(gtx, "id", "Copy Thread ID", "", "", false, copyText(id.String()))
	if t.more {
		main.row(gtx, "search", "Search", "", "", false, done(func() {
			a.searching = true
			gtx.Execute(key.FocusCmd{Tag: &a.search})
		}))
		main.row(gtx, "pins", "Pins", "", "", false, done(func() { a.post(a.openPins) }))
		main.parts = nil
		for _, group := range [][]string{{"join", "leave", "full", "split"}, {"unmute", "mute", "notify"}, {"edit", "pin", "tags"}, {"search", "pins"}, {"close", "lock", "delete"}, {"link", "id"}} {
			start := len(main.parts)
			for _, name := range group {
				if part, ok := main.keys[name]; ok {
					if len(main.parts) == start && start > 0 {
						main.line()
						start++
					}
					main.parts = append(main.parts, part)
				}
			}
		}
	}
	switch a.channelExpanded {
	case "threadnotify":
		for _, n := range []struct {
			label string
			flags int
		}{{"All Messages", 2}, {"Only @mentions", 4}, {"Nothing", 8}} {
			side.row(gtx, n.label, n.label, "", "", false, act(func() error { return c.MuteThread(id, map[string]any{"flags": n.flags}) }))
		}
	case "tags":
		parent, parentErr := c.Cabinet.Channel(ch.ParentID)
		if parentErr != nil {
			return
		}
		for _, tag := range parent.AvailableTags {
			on := slices.Contains(ch.AppliedTags, tag.ID)
			if tag.Moderated && !manage {
				continue
			}
			label := tag.Name
			if tag.EmojiID.IsValid() {
				side.icon = discord.Emoji{ID: tag.EmojiID}.EmojiURL() + "?size=48"
			} else if tag.EmojiName != nil {
				label = string(*tag.EmojiName) + " " + label
			}
			side.row(gtx, "tag/"+tag.ID.String(), label, "", checkMark(on), false, act(func() error {
				applied := slices.DeleteFunc(slices.Clone(ch.AppliedTags), func(t discord.TagID) bool { return t == tag.ID })
				if !on {
					applied = append(applied, tag.ID)
				}
				return c.SetThread(id, map[string]any{"applied_tags": applied})
			}))
		}
	}
}
