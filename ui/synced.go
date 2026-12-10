package ui

import (
	"image"
	"slices"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type syncedRow struct {
	head, label, desc string
	setting           client.Setting
	def               uint64
	invert            bool
	bit               uint64
	options           []syncedOption
	consent, email    string
}

type syncedOption struct {
	value       uint64
	label, desc string
}

var (
	embedsSetting    = client.Setting{Section: 6, Field: 12}
	reactionsSetting = client.Setting{Section: 6, Field: 13}
	uploadsSetting   = client.Setting{Section: 6, Field: 9}
	developerSetting = client.Setting{Section: 13, Field: 2, Plain: true}
)

var syncedPages = map[int][]syncedRow{
	pagePrivacy: {
		{head: "How Discord Uses My Data", label: "Use data to improve Discord", desc: "Allow Discord to use and process my information to understand and improve Discord's services.", consent: "usage_statistics"},
		{label: "Use data to personalize my Discord experience", desc: "Allows Discord to use information, such as who you talk to and what games you play, to personalize Discord for you.", consent: "personalization"},
		{label: "Use third-party data to personalize Sponsored Content", desc: "Allows Discord to personalize Sponsored Content, like Quests, using data Discord receives from advertisers and third-party data providers.", setting: client.Setting{Section: 8, Field: 30}, invert: true},
		{head: "Profile Privacy", label: "Share my full profile with", setting: client.Setting{Section: 8, Field: 32, Plain: true}, def: 3, options: []syncedOption{{3, "Friends & All Servers", "Your full profile is visible to friends and any server you join."}, {2, "Friends & Small Servers Only", "Your full profile is visible to friends and any server you join with 200 or fewer members. Everyone else sees a limited version."}, {1, "Friends Only", "Your full profile is visible to friends. Everyone else sees a limited version."}}},
		{label: "Share when I update my profile", desc: "Allow friends to receive a push notification when you update your profile.", setting: client.Setting{Section: 7, Field: 24}, def: 1},
	},
	pageMessaging: {
		{head: "Content Filters", label: "Allow access to age-restricted commands from apps in DMs", desc: "Allows people 18+ to access commands marked as age-restricted in DMs. Applies to all apps.", setting: client.Setting{Section: 6, Field: 23}},
		{label: "Allow access to age-restricted servers on iOS", desc: "Allows people 18+ to join and access age-restricted servers on iOS devices", setting: client.Setting{Section: 6, Field: 20}},
		{head: "Spam Filters", label: "Automatically filter suspected spam messages", desc: "Discord can filter out some messages that contain spam. These messages go to your Spam inbox.", setting: client.Setting{Section: 6, Field: 27, Plain: true}, def: 2, options: []syncedOption{{3, "Filter all spam", ""}, {2, "Filter messages from non-friends (Recommended)", ""}, {1, "Don't filter spam", ""}}},
		{head: "Direct Message (DM) Permissions", label: "Direct Messages", desc: "Allow DMs from other server members", setting: client.Setting{Section: 8, Field: 4, Plain: true}, invert: true},
		{label: "Message requests", desc: "Filter messages from server members you may not know.", setting: client.Setting{Section: 8, Field: 17}},
		{head: "Friend Request Permissions", label: "Everyone", setting: client.Setting{Section: 8, Field: 11}, def: 14, bit: 8},
		{label: "Friend of friends", setting: client.Setting{Section: 8, Field: 11}, def: 14, bit: 2},
		{label: "Server members", desc: "Server members can only send you friend requests from servers where you also allow Direct Messages.", setting: client.Setting{Section: 8, Field: 11}, def: 14, bit: 4},
		{label: "Show personalized messages", desc: "Show personalized messages on incoming friend requests. If you accept, the message will still appear in your DMs.", setting: client.Setting{Section: 8, Field: 33}, invert: true},
	},
	pageNotifications: {
		{head: "Notify me when...", label: "A friend and I reach a friendship anniversary", setting: client.Setting{Section: 7, Field: 14}, def: 1},
		{label: "Friends come online", setting: client.Setting{Section: 7, Field: 12}},
		{label: "A server has an upcoming event", setting: client.Setting{Section: 7, Field: 22}, def: 1},
		{label: "Friends update their profile", setting: client.Setting{Section: 7, Field: 16}, def: 1},
		{head: "Email", label: "Communication Emails", desc: "Receive emails for missed calls, messages, and message digests.", email: "communication"},
		{label: "Social Emails", desc: "Receive emails for friend requests, new friend suggestions, and events in your server.", email: "social"},
		{label: "Announcements and Update Emails", desc: "Receive emails about product updates, our newest features, improvements and bug fixes.", email: "updates_and_announcements"},
		{label: "Tip Emails", desc: "Receive emails with helpful advice on how to use Discord and information on lesser known features.", email: "tips"},
		{label: "Recommendations Emails", desc: "Receive emails with recommended servers and suggested events.", email: "recommendations_and_events"},
	},
	pageChat: {
		{head: "Messages", label: "When uploaded directly to Discord", desc: "Show images, videos, and lolcats", setting: uploadsSetting, def: 1},
		{label: "Show embeds and link previews", setting: embedsSetting, def: 1},
		{label: "Show emoji reactions", setting: reactionsSetting, def: 1},
	},
	pageActivity: {
		{head: "What Activity I Share", label: "Share my activity", desc: "Share activity information from games and connected apps I use, including when and how I engage.", setting: client.Setting{Section: 11, Field: 3}, def: 1},
		{label: "Share when I come online", desc: "Allow friends to receive a push notification when you come online.", setting: client.Setting{Section: 7, Field: 25}, def: 1},
		{label: "Share when I start streaming", desc: "Allow members that you interact with the most to get a notification when you start streaming in small servers.", setting: client.Setting{Section: 7, Field: 26}, def: 1},
		{head: "Where I Share Activity", label: "Automatically share my activity when joining a server", desc: "Your activity is always shared with your friends.", setting: client.Setting{Section: 8, Field: 29, Plain: true}, def: 1, options: []syncedOption{{1, "Share in all servers", ""}, {2, "Share in servers with 200 or fewer members", ""}, {3, "Do not share in any servers", ""}}},
		{head: "Activity Joining", label: "Allow friends to join my game", desc: "Allows friends to join without sending a request.", setting: client.Setting{Section: 8, Field: 1}, def: 1},
		{label: "Allow voice channel participants to join my game", desc: "Allow anyone in a shared voice channel to join my game without sending a request. This feature only works in non-Community enabled servers.", setting: client.Setting{Section: 8, Field: 2}, def: 1},
	},
}

func (a *App) synced(s client.Setting, def uint64) uint64 {
	if value, set := a.client.Setting(s); set {
		return value
	}
	return def
}

func (a *App) applySynced() {
	a.prefs.HideEmbeds, a.prefs.HideReactions, a.prefs.HideAttachments = a.synced(embedsSetting, 1) == 0, a.synced(reactionsSetting, 1) == 0, a.synced(uploadsSetting, 1) == 0
	if value, set := a.client.Setting(developerSetting); set {
		a.prefs.NoDeveloper = value == 0
	}
	a.prefs.save()
}

func (a *App) change(work func(*client.Client) error) {
	c, session := a.client, a.session
	go func() {
		err := work(c)
		a.post(func() {
			if session == a.session {
				if err != nil {
					a.note = err.Error()
				}
				a.applySynced()
			}
		})
	}()
}

func (a *App) loadSynced() {
	a.consents, a.emails = nil, nil
	c, session := a.client, a.session
	go func() {
		err := c.LoadSettings()
		consents, consentErr := c.Consents()
		emails, emailErr := c.EmailCategories()
		a.post(func() {
			if session != a.session {
				return
			}
			a.consents, a.emails = consents, emails
			for _, e := range []error{err, consentErr, emailErr} {
				if e != nil {
					a.note = e.Error()
				}
			}
			if err == nil {
				a.applySynced()
			}
		})
	}()
}

func (a *App) syncedRows(gtx layout.Context, add func(layout.Widget)) {
	for _, row := range syncedPages[a.page] {
		if row.head == "Activity Joining" {
			a.activityServers(gtx, add)
		}
		if row.head != "" {
			add(a.heading(row.head))
		}
		switch {
		case row.options != nil:
			current := a.synced(row.setting, row.def)
			add(a.described(row.label, row.desc))
			for _, option := range row.options {
				click := a.part("radio/" + row.label + option.label)
				if click.Clicked(gtx) && option.value != current {
					setting, value := row.setting, option.value
					a.change(func(c *client.Client) error { return c.SetSetting(setting, value) })
				}
				add(a.radioRow(click, option.label, option.desc, option.value == current))
			}
		case row.consent != "":
			on := a.consents[row.consent]
			add(a.switchRow(gtx, "consent/"+row.consent, row.label, row.desc, on, func() {
				name := row.consent
				a.change(func(c *client.Client) error {
					err := c.SetConsent(name, !on)
					if err == nil {
						a.post(func() { a.loadSynced() })
					}
					return err
				})
			}))
		case row.email != "":
			on := a.emails[row.email]
			add(a.switchRow(gtx, "email/"+row.email, row.label, row.desc, on, func() {
				name := row.email
				a.change(func(c *client.Client) error {
					err := c.SetEmailCategory(name, !on)
					if err == nil {
						a.post(func() { a.loadSynced() })
					}
					return err
				})
			}))
		default:
			raw := a.synced(row.setting, row.def)
			on := raw != 0
			if row.bit != 0 {
				on = raw&row.bit != 0
			}
			add(a.switchRow(gtx, "synced/"+row.label, row.label, row.desc, on != row.invert, func() {
				setting, value := row.setting, uint64(1)
				if row.bit != 0 {
					value = raw ^ row.bit
				} else if raw != 0 {
					value = 0
				}
				a.change(func(c *client.Client) error { return c.SetSetting(setting, value) })
			}))
		}
	}
}

func (a *App) heading(text string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 20, brightColor, font.Bold, 1, text) })
	}
}

func (a *App) described(label, desc string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Medium, 2, label) }),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if desc == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, mutedColor, font.Normal, 4, desc) })
			}),
		)
	}
}

func pill(gtx layout.Context, on bool) layout.Dimensions {
	size, knob, track, at := image.Pt(gtx.Dp(40), gtx.Dp(24)), gtx.Dp(18), activeColor, gtx.Dp(3)
	if on {
		track, at = accentColor, size.X-knob-at
	}
	fill(gtx, track, size, gtx.Dp(12))
	defer op.Offset(image.Pt(at, (size.Y-knob)/2)).Push(gtx.Ops).Pop()
	fill(gtx, brightColor, image.Pt(knob, knob), knob/2)
	return layout.Dimensions{Size: size}
}

func radioDot(gtx layout.Context, on bool) layout.Dimensions {
	outer := image.Pt(gtx.Dp(20), gtx.Dp(20))
	if on {
		fill(gtx, accentColor, outer, outer.X/2)
		inner := gtx.Dp(8)
		defer op.Offset(image.Pt((outer.X-inner)/2, (outer.Y-inner)/2)).Push(gtx.Ops).Pop()
		fill(gtx, brightColor, image.Pt(inner, inner), inner/2)
		return layout.Dimensions{Size: outer}
	}
	fill(gtx, mutedColor, outer, outer.X/2)
	ring := gtx.Dp(2)
	defer op.Offset(image.Pt(ring, ring)).Push(gtx.Ops).Pop()
	fill(gtx, chatColor, outer.Sub(image.Pt(2*ring, 2*ring)), (outer.X-2*ring)/2)
	return layout.Dimensions{Size: outer}
}

func (a *App) switchRow(gtx layout.Context, key, label, desc string, on bool, flip func()) layout.Widget {
	click := a.part("toggle/" + key)
	if click.Clicked(gtx) {
		flip()
	}
	return func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, a.described(label, desc)),
				layout.Rigid(layout.Spacer{Width: 16}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return pill(gtx, on) }),
			)
		})
	}
}

func (a *App) radioRow(click *widget.Clickable, label, desc string, on bool) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return radioDot(gtx, on) }),
				layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout),
				layout.Flexed(1, a.described(label, desc)),
			)
		})
	}
}

func (a *App) activityServers(gtx layout.Context, add func(layout.Widget)) {
	restricted := a.client.SettingIDs(8, 13)
	var guilds []client.Guild
	for _, folder := range a.client.Folders() {
		guilds = append(guilds, folder.Guilds...)
	}
	every := a.part("activity/all")
	if every.Clicked(gtx) {
		var ids []uint64
		if len(restricted) == 0 {
			for _, g := range guilds {
				ids = append(ids, uint64(g.ID))
			}
		}
		a.change(func(c *client.Client) error { return c.SetSettingIDs(8, 13, ids) })
	}
	text := "Toggle All Off"
	if len(restricted) > 0 {
		text = "Toggle All On"
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, every, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, linkColor, font.Medium, 1, text) })
	})
	for _, g := range guilds {
		on := !slices.Contains(restricted, uint64(g.ID))
		add(a.switchRow(gtx, "activity/"+g.ID.String(), g.Name, "", on, func() {
			ids := slices.DeleteFunc(slices.Clone(restricted), func(id uint64) bool { return id == uint64(g.ID) })
			if on {
				ids = append(ids, uint64(g.ID))
			}
			a.change(func(c *client.Client) error { return c.SetSettingIDs(8, 13, ids) })
		}))
	}
}

func (a *App) blockedRows(gtx layout.Context, add func(layout.Widget)) {
	var blocked []client.Friend
	for _, f := range a.client.Friends() {
		if f.Type == discord.BlockedRelationship {
			blocked = append(blocked, f)
		}
	}
	add(a.heading("Ignore & Block"))
	add(a.described("Blocked accounts", plural(len(blocked), "account")))
	for _, f := range blocked {
		click := a.part("unblock/" + f.ID.String())
		if click.Clicked(gtx) {
			id := f.ID
			a.change(func(c *client.Client) error { return c.RemoveFriend(id) })
		}
		add(a.settingRow(f.Name, f.Username, click, "Unblock"))
	}
}
