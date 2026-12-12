package ui

import (
	"image"
	"io"
	"slices"
	"strconv"
	"time"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type memberMenu struct {
	menuMember     discord.UserID
	menuName       string
	menuRoles      bool
	menuInvite     bool
	menuCard       bool
	menuInfo       bool
	menuApps       bool
	inviteList     widget.List
	memberAt       image.Point
	memberShade    widget.Clickable
	memberContexts map[discord.UserID]*discord.UserID
}

func (a *App) loadUserApps(channel discord.ChannelID) {
	c, session, guild := a.client, a.session, a.guild
	go func() {
		list := c.UserCommands(channel, guild)
		a.post(func() {
			if session == a.session && channel == a.channel {
				a.userApps = list
			}
		})
	}()
}

func (a *App) memberContext(gtx layout.Context, id discord.UserID, name string, w layout.Widget) layout.Dimensions {
	if a.memberContexts == nil {
		a.memberContexts = map[discord.UserID]*discord.UserID{}
	}
	tag := a.memberContexts[id]
	if tag == nil {
		tag = &id
		a.memberContexts[id] = tag
	}
	return a.userContext(gtx, tag, id, name, w)
}

func (a *App) userContext(gtx layout.Context, tag *discord.UserID, id discord.UserID, name string, w layout.Widget) layout.Dimensions {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.menuMember, a.menuName, a.memberAt, a.menuRoles, a.menuCard = id, name, a.mouse, false, false
			a.menuInvite, a.menuApps = false, false
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	record := op.Record(gtx.Ops)
	dims := w(gtx)
	call := record.Stop()
	defer clip.Rect{Max: dims.Size}.Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
	return dims
}

func (a *App) memberMenuView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if !a.menuMember.IsValid() {
		return layout.Dimensions{}
	}
	if a.memberShade.Clicked(gtx) {
		a.menuMember = 0
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.memberShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	id, name := a.menuMember, a.menuName
	me, err := a.client.Cabinet.Me()
	other := err == nil && me.ID != id
	var parts []layout.FlexChild
	c, guild := a.client, a.guild
	can := discord.Permissions(0)
	if guild.IsValid() {
		can = c.GuildPermissions(guild)
	}
	row := func(key, label, sub, mark string, danger, stay bool, run func(gtx layout.Context)) {
		if a.prefs.NoDeveloper && isCopyID(label) {
			return
		}
		click := a.part("member/" + key)
		if click.Clicked(gtx) {
			if !stay {
				a.menuMember = 0
			}
			run(gtx)
			gtx.Execute(op.InvalidateCmd{})
		}
		if click.Hovered() {
			open := key == "invite" && a.menuInvite || key == "roles" && a.menuRoles
			switch {
			case mark == "›" && !open:
				a.hovered = click
				run(gtx)
				gtx.Execute(op.InvalidateCmd{})
			case mark != "›" && (a.menuInvite || a.menuRoles):
				a.menuInvite, a.menuRoles = false, false
				gtx.Execute(op.InvalidateCmd{})
			}
		}
		color := textColor
		if danger {
			color = alertColor
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return menuIcon(gtx, label, color) }),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							if sub != "" {
								return a.twoLines(gtx, label, sub, color)
							}
							return a.label(gtx, 14, color, font.Medium, 1, label)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, mutedColor, font.Normal, 1, mark)
						}),
					)
				})
			})
		}))
	}
	item := func(label string, danger bool, run func(gtx layout.Context)) {
		row(label, label, "", "", danger, false, run)
	}
	line := func() {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 5, Bottom: 5, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				s := image.Pt(gtx.Constraints.Max.X, gtx.Dp(1))
				fill(gtx, menuLine, s, 0)
				return layout.Dimensions{Size: s}
			})
		}))
	}
	form := func(title string, field client.Component, submit func(string) error) func(layout.Context) {
		return func(layout.Context) {
			a.post(func() {
				a.dialog(title, []client.Component{field}, func(v map[string]string) { a.async(func() error { return submit(v[field.CustomID]) }) })
			})
		}
	}
	confirm := func(title, body string, work func() error) func(layout.Context) {
		return func(layout.Context) {
			a.post(func() {
				a.dialog(title, []client.Component{{Type: 10, Content: body}}, func(map[string]string) { a.async(work) })
			})
		}
	}
	copyText := func(value string) func(layout.Context) {
		return func(gtx layout.Context) {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		}
	}
	ignore := func() {
		item("Ignore", false, confirm("Ignore "+name, "You won't be notified about messages from "+name+".", func() error { return c.Ignore(id) }))
		item("Block", true, confirm("Block "+name+"?", "They won't be able to message you or send you friend requests.", func() error { return c.Block(id) }))
	}
	flyout := func() {
		main := parts
		parts = nil
		if a.menuInvite {
			for _, f := range a.folders {
				for _, g := range f.Guilds {
					row("invite/"+g.ID.String(), g.Name, "", "", false, false, func(layout.Context) { a.async(func() error { return c.InviteTo(g.ID, id) }) })
				}
			}
		}
		if a.menuApps {
			for i, cmd := range a.userApps {
				cmd, key := cmd, "app/"+strconv.Itoa(i)
				row(key, cmd.Name, cmd.App, "", false, false, func(layout.Context) {
					channel, guild := a.channel, a.guild
					a.async(func() error { return c.RunUserCommand(cmd, channel, guild, id) })
				})
			}
		}
		if a.menuInfo {
			row("copy/id", "Copy User ID", "", "", false, false, copyText(id.String()))
			row("copy/name", "Copy Username", "", "", false, false, copyText(c.User(id).Username))
			row("copy/profile", "Copy Profile Link", "", "", false, false, copyText("https://discord.com/users/"+id.String()))
			user := c.User(id)
			if user.Bot {
				row("copy/app", "Copy App ID", "", "", false, false, copyText(id.String()))
			}
			avatar := ""
			if guild.IsValid() {
				if m, err := c.Cabinet.Member(guild, id); err == nil && m.Avatar != "" {
					avatar = m.AvatarURLWithType(discord.PNGImage, guild)
				}
			}
			if avatar == "" && user.Avatar != "" {
				avatar = user.AvatarURLWithType(discord.PNGImage)
			}
			if avatar != "" {
				row("copy/avatar", "Copy Avatar Image Link", "", "", false, false, copyText(avatar))
			}
			if banner := client.BannerURL(id, string(user.Banner)); banner != "" {
				row("copy/banner", "Copy Banner Image Link", "", "", false, false, copyText(banner))
			}
		}
		if member, err := c.Cabinet.Member(guild, id); a.menuRoles && err == nil {
			roles, _ := c.Cabinet.Roles(guild)
			slices.SortFunc(roles, func(x, y discord.Role) int { return y.Position - x.Position })
			for _, r := range roles {
				if r.ID == discord.RoleID(guild) || r.Managed {
					continue
				}
				has, click := slices.Contains(member.RoleIDs, r.ID), a.part("member/role/"+r.ID.String())
				if click.Clicked(gtx) {
					a.async(func() error { return c.SetRole(guild, id, r.ID, !has) })
				}
				parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.roleRow(gtx, click, r, has) }))
			}
		}
		a.menuAt = a.memberAt.Add(image.Pt(0, gtx.Dp(32)))
		a.flyout(gtx, size, main, parts, &a.inviteList, 0.5)
	}
	if a.menuCard && a.menuRoles {
		flyout()
		return layout.Dimensions{Size: size}
	}
	if a.menuCard {
		item("View Full Profile", false, func(layout.Context) { a.post(func() { a.openFullProfile(id) }) })
		item("Share Profile", false, copyText("https://discord.com/users/"+id.String()))
		if len(a.userApps) > 0 {
			row("apps", "Apps", "", "›", false, true, func(layout.Context) { a.menuApps, a.menuInvite, a.menuInfo = !a.menuApps, false, false })
		}
		row("invite", "Invite to Server", "", "›", false, true, func(layout.Context) { a.menuInvite, a.menuInfo, a.menuApps = !a.menuInvite, false, false })
		line()
		ignore()
		if c.User(id).Bot {
			item("Report App", true, func(layout.Context) { a.startReportApplication(id, guild, a.channel) })
		} else {
			item("Report User Profile", true, func(layout.Context) { a.startReportUser(id, guild) })
		}
		line()
		row("copyinfo", "Copy User Info", "", "›", false, true, func(layout.Context) { a.menuInfo, a.menuInvite = !a.menuInfo, false })
		flyout()
		return layout.Dimensions{Size: size}
	}
	direct := discord.ChannelID(0)
	if channels, err := c.Cabinet.PrivateChannels(); err == nil && !guild.IsValid() && other {
		for _, ch := range channels {
			if ch.Type == discord.DirectMessage && len(ch.DMRecipients) > 0 && ch.DMRecipients[0].ID == id {
				direct = ch.ID
			}
		}
	}
	if direct.IsValid() {
		item("Mark As Read", false, func(layout.Context) { c.MarkRead(direct); a.post(a.refresh) })
		favorite := "Add to Favorites"
		if slices.Contains(a.prefs.Favorites, direct) {
			favorite = "Remove from Favorites"
		}
		item(favorite, false, func(layout.Context) { a.toggleFavorite(direct) })
		line()
	}
	item("Profile", false, func(layout.Context) { a.post(func() { a.openFullProfile(id) }) })
	if a.plugin(pluginViewIcons) {
		item("View Avatar", false, func(layout.Context) {
			user := c.User(id)
			a.post(func() { a.viewImage(user.Username, client.AvatarURL(user)) })
		})
	}
	if len(a.userApps) > 0 {
		row("apps", "Apps", "", "›", false, true, func(layout.Context) { a.menuApps, a.menuInvite, a.menuInfo = !a.menuApps, false, false })
	}
	if a.channel.IsValid() && a.canSend {
		item("Mention", false, func(layout.Context) {
			if a.mentioned == nil {
				a.mentioned = map[string]discord.UserID{}
			}
			a.mentioned[name] = id
			a.composer.Insert("@" + name + " ")
			a.focus = true
		})
	}
	if other {
		item("Message", false, func(layout.Context) { a.post(func() { a.direct(id) }) })
		if !c.IsBot(id) {
			item("Start a Call", false, func(layout.Context) {
				a.async(func() error {
					channel, err := c.DirectMessage(id)
					if err == nil {
						a.post(func() { a.direct(id); a.joinCall(channel, name, true) })
					}
					return err
				})
			})
		}
		row("note", "Add Note", "Only visible to you", "", false, false, form("Add Note", input("note", "Note", ""), func(v string) error { return c.SetNote(id, v) }))
		line()
		if c.IsFriend(id) {
			item("Add Friend Nickname", false, form("Add Friend Nickname", input("friend", "Friend Nickname", ""), func(v string) error { return c.FriendNickname(id, v) }))
		}
	}
	if direct.IsValid() {
		item("Close DM", false, func(layout.Context) { a.async(func() error { return c.CloseDM(direct, false) }) })
		line()
	}
	if guild.IsValid() && (other && can.Has(discord.PermissionManageNicknames) || !other && can.Has(discord.PermissionChangeNickname)) {
		item("Change Nickname", false, form("Change Nickname", input("nick", "Nickname", ""), func(v string) error {
			if other {
				return c.Nickname(guild, id, v)
			}
			return c.ServerNick(guild, v)
		}))
	}
	if other {
		row("invite", "Invite to Server", "", "›", false, true, func(layout.Context) { a.menuInvite, a.menuInfo, a.menuRoles = !a.menuInvite, false, false })
		if c.IsFriend(id) {
			item("Remove Friend", false, confirm("Remove "+name, "Are you sure you want to remove "+name+" from your friends?", func() error { return c.RemoveFriend(id) }))
		} else if !c.IsBot(id) {
			username := c.User(id).Username
			item("Add Friend", false, func(layout.Context) { a.async(func() error { return c.AddFriend(username, "") }) })
		}
		ignore()
	}
	if ch, err := c.Cabinet.Channel(a.channel); other && !guild.IsValid() && err == nil && ch.Type == discord.GroupDM && ch.OwnerID == me.ID && slices.ContainsFunc(ch.DMRecipients, func(u discord.User) bool { return u.ID == id }) {
		line()
		item("Remove From Group", true, confirm("Remove "+name+" from Group", "Are you sure you want to remove "+name+" from the group?", func() error { return c.RemoveRecipient(ch.ID, id) }))
		item("Make Group Owner", true, confirm("Transfer Group Ownership", "Make "+name+" the owner of this group? You will lose ownership.", func() error { return c.GroupOwner(ch.ID, id) }))
	}
	if can.Has(discord.PermissionManageRoles) {
		line()
		row("roles", "Roles", "", "›", false, true, func(layout.Context) { a.menuRoles, a.menuInvite, a.menuInfo = !a.menuRoles, false, false })
	}
	if other && can&(discord.PermissionKickMembers|discord.PermissionBanMembers|discord.PermissionModerateMembers) != 0 {
		line()
		item("Open in Mod View", false, func(layout.Context) { a.post(func() { a.moderate(id, name) }) })
		if member, err := c.Cabinet.Member(guild, id); err == nil && can.Has(discord.PermissionModerateMembers) && member.CommunicationDisabledUntil.IsValid() && member.CommunicationDisabledUntil.Time().After(time.Now()) {
			item("Remove Timeout From "+name, true, func(layout.Context) { a.async(func() error { return c.Timeout(guild, id, 0) }) })
		} else if can.Has(discord.PermissionModerateMembers) {
			item("Timeout "+name, true, func(layout.Context) {
				a.post(func() {
					a.dialog("Timeout "+name, []client.Component{input("minutes", "Timeout minutes", "10")}, func(v map[string]string) {
						if minutes, err := strconv.Atoi(v["minutes"]); err == nil {
							a.async(func() error { return c.Timeout(guild, id, minutes) })
						}
					})
				})
			})
		}
		if can.Has(discord.PermissionKickMembers) {
			item("Kick "+name, true, confirm("Kick "+name, "Remove "+name+" from the server? They can rejoin with a new invite.", func() error { return c.Kick(guild, id) }))
		}
		if can.Has(discord.PermissionBanMembers) {
			item("Ban "+name, true, confirm("Ban "+name, "Ban "+name+" from the server?", func() error { return c.BanUser(guild, id) }))
		}
	}
	line()
	item("Copy User ID", false, copyText(id.String()))
	if direct.IsValid() {
		item("Copy Channel ID", false, copyText(direct.String()))
	}
	a.menuInfo = false
	flyout()
	return layout.Dimensions{Size: size}
}

func (a *App) roleRow(gtx layout.Context, click *widget.Clickable, r discord.Role, has bool) layout.Dimensions {
	dot := mutedColor
	if r.Color != 0 {
		dot = rgb(uint32(r.Color))
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(12), gtx.Dp(12))
					fill(gtx, dot, size, size.X/2)
					return layout.Dimensions{Size: size}
				}),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, r.Name) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(18), gtx.Dp(18))
					edge, bg := menuLine, menuColor
					if has {
						edge, bg = accentColor, accentColor
					}
					gtx.Constraints = layout.Exact(size)
					return framed(gtx, edge, bg, func(gtx layout.Context) layout.Dimensions {
						if has {
							return a.label(gtx, 12, brightColor, font.Bold, 1, "✓")
						}
						return layout.Dimensions{Size: gtx.Constraints.Min}
					})
				}),
			)
		})
	})
}
