package ui

import (
	"image"
	"slices"
	"strconv"

	"gioui.org/font"
	"gioui.org/layout"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type engagementState struct {
	widget    client.Widget
	widgetFor discord.GuildID
	engOpen   string
}

var systemToggles = []struct {
	bit   int
	label string
}{{1, "Send a random welcome message when someone joins this server."}, {8, "Prompt members to reply to welcome messages with a sticker."}, {2, "Send a message when someone boosts this server."}, {4, "Send helpful tips for server setup."}}

var idleTimes = []struct {
	seconds int
	label   string
}{{60, "1 minute"}, {300, "5 minutes"}, {900, "15 minutes"}, {1800, "30 minutes"}, {3600, "1 hour"}}

type choiceOption struct{ key, label string }

func (a *App) selectBox(gtx layout.Context, key, title, desc string, current string, options []choiceOption, disabled bool, pick func(string)) layout.Widget {
	toggle := a.part("engagement/select/" + key)
	if toggle.Clicked(gtx) && !disabled {
		a.engOpen = map[bool]string{true: "", false: key}[a.engOpen == key]
	}
	return func(gtx layout.Context) layout.Dimensions {
		open := a.engOpen == key
		children := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Bold, 1, title)
		})}
		if desc != "" {
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, mutedColor, font.Normal, 4, desc) })
			}))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, toggle, func(gtx layout.Context) layout.Dimensions {
					return background(gtx, railColor, 6, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Inset{Left: 12, Right: 12, Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							c := textColor
							if disabled {
								c = mutedColor
							}
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, c, font.Normal, 1, current) }),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return glyph(gtx, map[bool]string{true: "ChevronSmallUpIcon", false: "ChevronSmallDownIcon"}[open], 20, mutedColor)
								}),
							)
						})
					})
				})
			})
		}))
		if open {
			var rows []layout.FlexChild
			for _, o := range options {
				o := o
				click := a.part("engagement/option/" + key + "/" + o.key)
				if click.Clicked(gtx) {
					a.engOpen = ""
					pick(o.key)
				}
				rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.row(gtx, click, o.label == current, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, textColor, font.Normal, 1, o.label)
					})
				}))
			}
			children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return background(gtx, rgb(0x1a1a1e), 6, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
					})
				})
			}))
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
	}
}

func (a *App) loadWidget(guild discord.GuildID) {
	a.widgetFor = guild
	c := a.client
	a.async(func() error {
		w, err := c.Widget(guild)
		a.post(func() {
			if a.widgetFor == guild {
				a.widget = w
			}
		})
		return err
	})
}

func (a *App) engagementPage(gtx layout.Context, guild discord.GuildID, g *discord.Guild, add func(layout.Widget), gap func(int)) {
	c := a.client
	if a.widgetFor != guild {
		a.loadWidget(guild)
	}
	edit := func(change map[string]any) { a.async(func() error { return c.EditServer(guild, change) }) }
	rule := func() {
		gap(24)
		add(func(gtx layout.Context) layout.Dimensions {
			s := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, menuEdge, s, 0)
			return layout.Dimensions{Size: s}
		})
		gap(24)
	}
	section := func(title, desc string) {
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Bold, 1, title) })
		if desc != "" {
			gap(4)
			add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, mutedColor, font.Normal, 4, desc) })
		}
		gap(12)
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, textColor, font.Medium, 3, "Manage settings that help keep your server active.")
	})
	gap(24)
	section("System Messages", "Configure system event messages sent to your server.")
	noChannel := !g.SystemChannelID.IsValid()
	for _, t := range systemToggles {
		flags := int(g.SystemChannelFlags)
		t := t
		add(a.switchRow(gtx, "engagement/"+strconv.Itoa(t.bit), t.label, "", flags&t.bit == 0, func() {
			if !noChannel {
				edit(map[string]any{"system_channel_flags": flags ^ t.bit})
			}
		}))
		gap(12)
	}
	all, _ := c.Cabinet.Channels(guild)
	channelOptions := func(voice bool, none string) ([]choiceOption, map[string]string) {
		options, names := []choiceOption{{"", none}}, map[string]string{"": none}
		for _, ch := range all {
			if voice && ch.Type == discord.GuildVoice || !voice && ch.Type == discord.GuildText {
				options = append(options, choiceOption{ch.ID.String(), ch.Name})
				names[ch.ID.String()] = ch.Name
			}
		}
		return options, names
	}
	idOf := func(id discord.ChannelID) string {
		if id.IsValid() {
			return id.String()
		}
		return ""
	}
	setChannel := func(field string) func(string) {
		return func(key string) {
			if key == "" {
				edit(map[string]any{field: nil})
				return
			}
			edit(map[string]any{field: key})
		}
	}
	options, names := channelOptions(false, "No System Messages")
	add(a.selectBox(gtx, "system", "System Messages Channel", "This is the channel we send system event messages to.", names[idOf(g.SystemChannelID)], options, false, setChannel("system_channel_id")))
	rule()
	section("Activity Feed Settings", "Shows a feed of activity from games and connected apps in this server.")
	enabled := slices.Contains(g.Features, "ACTIVITY_FEED_ENABLED_BY_USER") && !slices.Contains(g.Features, "ACTIVITY_FEED_DISABLED_BY_USER")
	add(a.switchRow(gtx, "engagement/feed", "Display Activity Feed in this server", "", enabled, func() {
		features := slices.DeleteFunc(slices.Clone(g.Features), func(f discord.GuildFeature) bool {
			return f == "ACTIVITY_FEED_ENABLED_BY_USER" || f == "ACTIVITY_FEED_DISABLED_BY_USER"
		})
		features = append(features, map[bool]discord.GuildFeature{true: "ACTIVITY_FEED_DISABLED_BY_USER", false: "ACTIVITY_FEED_ENABLED_BY_USER"}[enabled])
		edit(map[string]any{"features": features})
	}))
	rule()
	section("Default Notification Settings", "This will determine whether members who have not explicitly set their notification settings receive a notification for every message sent in this server or not.")
	for i, label := range []string{"All Messages", "Only @mentions"} {
		click := a.part("engagement/notify/" + strconv.Itoa(i))
		if click.Clicked(gtx) {
			edit(map[string]any{"default_message_notifications": i})
		}
		add(a.radioRow(click, label, "", int(g.Notification) == i))
		gap(12)
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, mutedColor, font.Normal, 3, "We highly recommend setting this to only @mentions for a Community Server.")
	})
	rule()
	voiceOptions, voiceNames := channelOptions(true, "No Inactive Channel")
	timeOptions, current := []choiceOption{}, ""
	for _, t := range idleTimes {
		timeOptions = append(timeOptions, choiceOption{strconv.Itoa(t.seconds), t.label})
		if int(g.AFKTimeout) == t.seconds {
			current = t.label
		}
	}
	add(a.selectBox(gtx, "afk", "Inactive Channel", "", voiceNames[idOf(g.AFKChannelID)], voiceOptions, false, setChannel("afk_channel_id")))
	gap(16)
	add(a.selectBox(gtx, "idle", "Inactive Timeout", "", current, timeOptions, !g.AFKChannelID.IsValid(), func(key string) {
		seconds, _ := strconv.Atoi(key)
		edit(map[string]any{"afk_timeout": seconds})
	}))
	gap(8)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, mutedColor, font.Medium, 3, "Automatically move members to this channel and mute them when they have been idle for longer than the inactive timeout. This does not affect browsers.")
	})
	rule()
	section("Server Widget", "Embed an HTML widget on your website to display your online members, voice channels, and invite link.")
	add(a.switchRow(gtx, "engagement/widget", "Enable Server Widget", "", a.widget.Enabled, func() {
		w := a.widget
		w.Enabled = !w.Enabled
		a.widget = w
		a.async(func() error { return c.SetWidget(guild, w) })
	}))
	if a.widget.Enabled {
		gap(16)
		invite, inviteNames := channelOptions(false, "No Invite")
		for _, ch := range all {
			if ch.Type == discord.GuildVoice {
				invite = append(invite, choiceOption{ch.ID.String(), ch.Name})
				inviteNames[ch.ID.String()] = ch.Name
			}
		}
		add(a.selectBox(gtx, "widgetchannel", "Invite Channel", "If a channel is selected then an invite link will be generated with the widget, otherwise only online members and voice channels will be provided.", inviteNames[a.widget.Channel], invite, false, func(key string) {
			w := a.widget
			w.Channel = key
			a.widget = w
			a.async(func() error { return c.SetWidget(guild, w) })
		}))
		gap(16)
		add(a.text(12, false, "SERVER ID"))
		add(a.text(14, true, guild.String()))
		gap(12)
		add(a.text(12, false, "JSON API"))
		add(a.text(14, true, "https://discord.com/api/guilds/"+guild.String()+"/widget.json"))
		gap(12)
		add(a.text(12, false, "PREMADE WIDGET"))
		add(a.text(13, false, "Embed this HTML on your website to use Discord's beautiful pre-made widget."))
		add(a.text(14, true, `<iframe src="https://discord.com/widget?id=`+guild.String()+`&theme=dark" width="350" height="500" allowtransparency="true" frameborder="0" sandbox="allow-popups allow-popups-to-escape-sandbox allow-same-origin allow-scripts"></iframe>`))
	}
	gap(40)
}
