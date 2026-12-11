package ui

import (
	"io"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

func (a *App) card2(w layout.Widget) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(14).Layout(gtx, w)
		})
	}
}

func (a *App) accountRows(gtx layout.Context, v *settingsView) {
	user, mail, reveal, secret, devices := a.part("account/user"), a.part("account/email"), a.part("account/reveal"), a.part("account/password"), a.part("account/devices")
	if user.Clicked(gtx) || mail.Clicked(gtx) || secret.Clicked(gtx) {
		openURL("https://discord.com/channels/@me")
	}
	if reveal.Clicked(gtx) {
		a.revealEmail = !a.revealEmail
		gtx.Execute(op.InvalidateCmd{})
	}
	if devices.Clicked(gtx) {
		a.post(func() { a.showPage(pageDevices) })
	}
	email, toggle := a.account.Email, "Hide"
	if _, domain, ok := strings.Cut(email, "@"); ok && !a.revealEmail {
		email, toggle = "*********@"+domain, "Reveal"
	}
	a.section(v, "Account Info")
	v.add(a.settingRow("Username", a.account.User.Username, user, "Edit"))
	v.add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, a.settingRow("Email", email+"  ", reveal, toggle)),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.button(gtx, mail, "Edit") }),
		)
	})
	a.section(v, "Password & Security")
	v.add(a.settingRow("Password", "", secret, "Edit"))
	count := ""
	if a.linkedPage == pageAccount && a.linked != nil {
		count = plural(len(a.linked), "device")
	}
	v.add(a.settingRow("Logged-in Devices", count, devices, "›"))
}

func (a *App) pageRows(gtx layout.Context, v *settingsView) {
	flip := func(value *bool) func() {
		return func() {
			*value = !*value
			a.prefs.save()
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	switch a.page {
	case pageVencord:
		a.pluginRows(gtx, func(s string) { v.add(a.subheading(s)) }, v.add)
	case pageAccount:
		a.accountRows(gtx, v)
	case pageDevices:
		a.section(v, "Logged-in Devices")
		a.linkedRows(gtx, v.add, pageDevices, a.linked)
	case pageApps:
		a.section(v, "Connections")
		v.add(a.described("", "These are accounts from other platforms."))
		a.linkedRows(gtx, v.add, pageConnections, a.linked)
		a.section(v, "Authorized Apps")
		v.add(a.described("", "These include third-party services you've given permission to access your Discord account. You can review what each app can do and revoke access anytime."))
		a.linkedRows(gtx, v.add, pageApps, a.authorized)
	case pagePrivacy, pageNotifications, pageMessaging, pageActivity:
		if a.page == pageNotifications {
			a.section(v, "Overview")
			v.add(a.switchRow(gtx, "desktop", "Enable Desktop Notifications", "If you're looking for per-channel or per-server notifications, right-click the desired server icon and select Notification Settings.", !a.prefs.Silent, flip(&a.prefs.Silent)))
		}
		a.syncedRows(gtx, v)
		if a.page == pageMessaging {
			a.blockedRows(gtx, v)
		}
		if a.page == pagePrivacy {
			request := a.part("privacy/harvest")
			if request.Clicked(gtx) {
				a.change(func(c *client.Client) error {
					err := c.RequestData()
					if err == nil {
						a.post(func() { a.note = "Data requested" })
					}
					return err
				})
			}
			v.add(a.settingRow("Request my data", "", request, "Request Data"))
		}
	case pageAppearance:
		a.syncedRows(gtx, v)
		v.add(a.switchRow(gtx, "favorites", "Show Favorites server", "Your Favorites stay saved, even if you toggle this off.", !a.prefs.HideFavorites, flip(&a.prefs.HideFavorites)))
		v.add(a.switchRow(gtx, "tabs", "Channel tabs", "Open several chats at once in tabs along the top of the window.", a.prefs.Tabs, flip(&a.prefs.Tabs)))
		a.section(v, "Chat Box")
		v.add(a.switchRow(gtx, "gifbutton", "Show GIF button", "", !a.prefs.HideGIF, flip(&a.prefs.HideGIF)))
		v.add(a.switchRow(gtx, "stickerbutton", "Show sticker button", "", !a.prefs.HideSticker, flip(&a.prefs.HideSticker)))
		v.add(a.switchRow(gtx, "emojibutton", "Show emoji button", "", !a.prefs.HideEmoji, flip(&a.prefs.HideEmoji)))
		v.add(a.switchRow(gtx, "appsbutton", "Show apps button", "", !a.prefs.HideApps, flip(&a.prefs.HideApps)))
		v.add(a.switchRow(gtx, "storebuttons", "Show Nitro, Shop and Quests buttons", "", a.prefs.ShowStore, flip(&a.prefs.ShowStore)))
		v.add(a.switchRow(gtx, "sendbutton", "Show send message button", "", a.prefs.SendButton, flip(&a.prefs.SendButton)))
	case pageAccessibility:
		a.section(v, "Reduced Motion")
		v.add(a.switchRow(gtx, "animate", "Play GIFs, animated emoji and stickers", "", !a.prefs.NoAnimate, flip(&a.prefs.NoAnimate)))
		a.section(v, "Zoom Level")
		current := a.prefs.Zoom
		if current == 0 {
			current = 100
		}
		for _, zoom := range []int{80, 90, 100, 110, 125, 150} {
			click := a.part("zoom/" + strconv.Itoa(zoom))
			if click.Clicked(gtx) {
				a.prefs.Zoom = zoom
				a.prefs.save()
				gtx.Execute(op.InvalidateCmd{})
			}
			v.add(a.radioRow(click, strconv.Itoa(zoom)+"%", "", zoom == current))
		}
	case pageDeveloper:
		v.add(a.switchRow(gtx, "developer", "Developer Mode", "Developer Mode exposes context menu items helpful for people writing apps using the Discord API.", !a.prefs.NoDeveloper, func() {
			a.prefs.NoDeveloper = !a.prefs.NoDeveloper
			a.prefs.save()
			value := uint64(1)
			if a.prefs.NoDeveloper {
				value = 0
			}
			a.change(func(c *client.Client) error { return c.SetSetting(developerSetting, value) })
		}))
	case pageSystem:
		a.section(v, "Default Keybinds")
		group := ""
		for _, bind := range keybinds {
			if bind.group != group {
				group = bind.group
				v.add(a.subheading(group))
			}
			v.add(a.card2(func(gtx layout.Context) layout.Dimensions {
				parts := []layout.FlexChild{layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 15, textColor, font.Normal, 1, bind.label)
				})}
				for _, name := range bind.shown {
					parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return background(gtx, hoverColor, 4, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Left: 8, Right: 8, Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = 0
									return a.label(gtx, 12, textColor, font.Bold, 1, name)
								})
							})
						})
					}))
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
			}))
		}
		a.section(v, "Windows Settings")
		if startupSupported {
			on := startsOnLogin()
			v.add(a.switchRow(gtx, "startup", "Open Moreno.Cord when you log in", "", on, func() {
				if err := setStartsOnLogin(!on); err != nil {
					a.note = err.Error()
				}
				gtx.Execute(op.InvalidateCmd{})
			}))
		}
		if closesToTray {
			v.add(a.switchRow(gtx, "tray", "Minimize to tray", "", !a.prefs.ExitOnClose, func() {
				a.prefs.ExitOnClose = !a.prefs.ExitOnClose
				a.exitOnClose.Store(a.prefs.ExitOnClose)
				a.prefs.save()
				gtx.Execute(op.InvalidateCmd{})
			}))
		}
	case pageGames:
		a.gameRows(gtx, v)
	case pageProfile:
		for _, f := range []struct {
			label  string
			editor *widget.Editor
		}{{"Display Name", &a.nameEdit}, {"Pronouns", &a.pronounEdit}, {"About Me", &a.bioEdit}, {"Custom Status", &a.statusEdit}} {
			v.add(a.subheading(f.label))
			v.add(func(gtx layout.Context) layout.Dimensions {
				return a.field(gtx, material.Editor(a.theme, f.editor, ""))
			})
		}
		if a.saveClick.Clicked(gtx) {
			c, old, session := a.client, a.account, a.session
			name, pronouns, bio, custom := a.nameEdit.Text(), a.pronounEdit.Text(), a.bioEdit.Text(), a.statusEdit.Text()
			a.note = ""
			a.async(func() error {
				err := c.SaveAccount(old, name, pronouns, bio, custom)
				a.post(func() {
					if session == a.session {
						if a.note = "Saved"; err != nil {
							a.note = err.Error()
						}
						a.loadAccount()
					}
				})
				return nil
			})
		}
		v.add(func(gtx layout.Context) layout.Dimensions { return a.button(gtx, &a.saveClick, "Save Changes") })
	case pageVoice:
		a.voiceRows(gtx, v)
	}
	if a.page == pageAccount {
		id := a.part("account/id")
		if id.Clicked(gtx) {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(a.account.User.ID.String()))})
		}
		if !a.prefs.NoDeveloper {
			v.add(a.settingRow("User ID", a.account.User.ID.String(), id, "Copy"))
		}
	}
	if a.note != "" {
		v.add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 13, alertColor, font.Normal, 3, a.note)
		})
	}
}

func (a *App) voiceRows(gtx layout.Context, v *settingsView) {
	a.section(v, "Voice")
	volume := func() {
		if a.call != nil {
			a.call.SetVolume(100-a.prefs.InCut, 100-a.prefs.OutCut)
		}
	}
	column := func(label, key, volumeLabel string, names []string, chosen string, kind int, f *widget.Float, cut *int) layout.Widget {
		if f.Update(gtx) {
			*cut = 100 - int(f.Value*100+0.5)
			a.prefs.save()
			volume()
		} else if !f.Dragging() {
			f.Value = float32(100-*cut) / 100
		}
		parts := &settingsView{}
		a.choice(gtx, parts, key, label, names, chosen, func(name string) { a.setDevice(kind, name) })
		parts.add(a.subheading(volumeLabel))
		parts.add(func(gtx layout.Context) layout.Dimensions {
			bar := material.Slider(a.theme, f)
			bar.Color = accentColor
			return bar.Layout(gtx)
		})
		return func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, len(parts.rows))
			for i, row := range parts.rows {
				children[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Bottom: 10}.Layout(gtx, row)
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		}
	}
	microphone := column("Microphone", "input", "Microphone Volume", a.inputs, a.prefs.Input, audioInput, &a.micLevel, &a.prefs.InCut)
	speaker := column("Speaker", "output", "Speaker Volume", a.outputs, a.prefs.Output, audioOutput, &a.speakerLevel, &a.prefs.OutCut)
	v.add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx, layout.Flexed(1, microphone), layout.Rigid(layout.Spacer{Width: 16}.Layout), layout.Flexed(1, speaker))
	})
	v.add(a.subheading("Input Profile"))
	profile := a.prefs.InProfile
	if profile == "" {
		profile = "Custom"
	}
	notes := []string{"Just your beautiful voice: let Discord cut through the noise", "Pure audio: open mic with no processing", "Advanced mode: give me all the buttons and dials!"}
	for i, name := range inputProfiles {
		click := a.part("profile/" + name)
		if click.Clicked(gtx) {
			a.prefs.InProfile = name
			a.prefs.save()
			if a.call != nil {
				a.call.SetIsolation(name == profileIsolation)
			}
			gtx.Execute(op.InvalidateCmd{})
		}
		v.add(a.radioRow(click, name, notes[i], profile == name))
	}
	reset := a.part("voice/reset")
	if reset.Clicked(gtx) {
		a.prefs.InCut, a.prefs.OutCut, a.prefs.InProfile = 0, 0, ""
		a.setDevice(audioInput, "")
		a.setDevice(audioOutput, "")
		volume()
	}
	v.add(a.settingRow("Reset all Voice & Video settings", "", reset, "Reset"))
}
