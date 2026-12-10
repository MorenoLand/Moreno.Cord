package ui

import (
	"context"
	"image"
	"slices"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/disgoorg/snowflake/v2"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
	"morenocord/voice"
)

var (
	iconCall   = icon(icons.CommunicationCall)
	iconHangUp = icon(icons.CommunicationCallEnd)
)

type calls struct {
	call                                       *voice.Call
	callName                                   string
	muteClick, deafClick, hangClick, callClick widget.Clickable
	muted, deafened, connected                 bool
	voicing                                    map[discord.UserID]discord.ChannelID
	audioMenu
}

func voiceUpdate(c *client.Client, state *voice.Call) voice.Update {
	return func(ctx context.Context, guild, channel snowflake.ID) error {
		command := &gateway.UpdateVoiceStateCommand{GuildID: discord.GuildID(guild), ChannelID: discord.ChannelID(channel)}
		if guild == 0 {
			command.GuildID = discord.GuildID(discord.NullSnowflake)
		}
		if channel == 0 {
			command.ChannelID = discord.ChannelID(discord.NullSnowflake)
		} else if state != nil {
			command.SelfMute, command.SelfDeaf = state.Muted(), state.Deafened()
		}
		return c.Gateway().Send(ctx, command)
	}
}

func (a *App) joinCall(channel discord.ChannelID, name string, ring bool) {
	if a.call != nil && a.call.Channel() == snowflake.ID(channel) {
		return
	}
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return
	}
	a.leaveCall()
	c, session := a.client, a.session
	var call *voice.Call
	update := func(ctx context.Context, guild, target snowflake.ID) error {
		return voiceUpdate(c, call)(ctx, guild, target)
	}
	guild := snowflake.ID(0)
	if ch, err := c.Cabinet.Channel(channel); err == nil && ch.GuildID.IsValid() {
		guild = snowflake.ID(ch.GuildID)
	}
	call, err = voice.Join(snowflake.ID(me.ID), guild, snowflake.ID(channel), update)
	if err != nil {
		a.chatError = err.Error()
		return
	}
	call.Input, call.Output = a.prefs.Input, a.prefs.Output
	call.SetVolume(100-a.prefs.InCut, 100-a.prefs.OutCut)
	call.SetIsolation(a.prefs.InProfile == profileIsolation)
	a.call, a.callName, a.connected = call, name, false
	go func() {
		err := call.Open()
		if err == nil && ring {
			err = c.FastRequest("POST", api.EndpointChannels+channel.String()+"/call/ring", httputil.WithJSONBody(map[string]any{"recipients": nil}))
		}
		a.post(func() {
			if session != a.session || a.call != call {
				go call.Close()
				return
			}
			if err != nil {
				a.chatError = "Voice: " + err.Error()
				a.leaveCall()
				return
			}
			a.muted, a.connected = a.muted || call.NoMic, true
			if a.muted || a.deafened {
				a.applyMute()
			}
		})
	}()
}

func (a *App) leaveCall() {
	if call := a.call; call != nil {
		a.call = nil
		go call.Close()
	}
}

func (a *App) applyMute() {
	call, muted, deafened := a.call, a.muted, a.deafened
	if call == nil {
		return
	}
	update := voiceUpdate(a.client, call)
	a.async(func() error { return call.SetMuted(update, muted, deafened) })
}

func (a *App) voiceEvent(ev gateway.Event) {
	if state, ok := ev.(*gateway.VoiceStateUpdateEvent); ok {
		a.trackVoice(state.UserID, state.ChannelID)
		if a.hushed == nil {
			a.hushed = map[discord.UserID]bool{}
		}
		a.hushed[state.UserID] = state.SelfMute || state.SelfDeaf || state.Mute
	}
	if a.call == nil {
		return
	}
	call := a.call
	switch ev := ev.(type) {
	case *gateway.VoiceStateUpdateEvent:
		if me, err := a.client.Cabinet.Me(); err == nil && me.ID == ev.UserID {
			guild, channel := snowflake.ID(0), snowflake.ID(0)
			if ev.GuildID.IsValid() {
				guild = snowflake.ID(ev.GuildID)
			}
			if ev.ChannelID.IsValid() {
				channel = snowflake.ID(ev.ChannelID)
			}
			go call.StateUpdate(guild, channel, snowflake.ID(me.ID), ev.SessionID)
		}
	case *gateway.VoiceServerUpdateEvent:
		guild := snowflake.ID(0)
		if ev.GuildID.IsValid() {
			guild = snowflake.ID(ev.GuildID)
		}
		go call.ServerUpdate(guild, ev.Token, ev.Endpoint)
	}
}

func (a *App) voiceButtons(gtx layout.Context) []layout.FlexChild {
	if a.muteClick.Clicked(gtx) {
		a.muted = !a.muted || a.call != nil && a.call.NoMic
		a.deafened = a.deafened && a.muted
		a.applyMute()
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.deafClick.Clicked(gtx) {
		a.deafened = !a.deafened
		a.applyMute()
		gtx.Execute(op.InvalidateCmd{})
	}
	mic, deaf := "MicrophoneIcon", "HeadphonesIcon"
	if a.muted || a.deafened {
		mic = "MicrophoneSlashIcon"
	}
	if a.deafened {
		deaf = "HeadphonesSlashIcon"
	}
	return []layout.FlexChild{a.splitButton(&a.muteClick, mic, "audio/input", audioInput, a.muted || a.deafened), a.splitButton(&a.deafClick, deaf, "audio/output", audioOutput, a.deafened)}
}

func (a *App) callBar(gtx layout.Context) layout.Dimensions {
	if a.hangClick.Clicked(gtx) {
		a.leaveCall()
		gtx.Execute(op.InvalidateCmd{})
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			line := a.callName
			var names []string
			for _, id := range a.call.Speaking() {
				names = append(names, client.UserName(a.client.User(discord.UserID(id))))
			}
			if len(names) > 0 {
				line = "🔊 " + strings.Join(names, ", ")
			}
			gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(200 * time.Millisecond)})
			title, tint := "Voice Connected", statusColor(discord.OnlineStatus)
			if !a.connected {
				title, tint = "RTC Connecting", statusColor(discord.IdleStatus)
			}
			return a.twoLines(gtx, title, line, tint)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			noise := a.part("callbar/noise")
			if noise.Clicked(gtx) {
				if a.prefs.InProfile == "" || a.prefs.InProfile == profileIsolation {
					a.prefs.InProfile = "Studio"
				} else {
					a.prefs.InProfile = profileIsolation
				}
				a.prefs.save()
				a.call.SetIsolation(a.prefs.InProfile == profileIsolation)
				gtx.Execute(op.InvalidateCmd{})
			}
			name := "WaveformSlashIcon"
			if a.prefs.InProfile == "" || a.prefs.InProfile == profileIsolation {
				name = "WaveformIcon"
			}
			return a.glyphButton(gtx, noise, name, "Noise Suppression", false)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return iconButton(gtx, &a.hangClick, iconHangUp, image.Pt(gtx.Dp(32), gtx.Dp(32)), 20, activeColor, false)
		}),
	)
}

func (a *App) incomingCall(ring client.Ring) {
	me, err := a.client.Cabinet.Me()
	if err != nil {
		return
	}
	if !slices.Contains(ring.Ringing, me.ID.String()) {
		if a.ringing == ring.ChannelID {
			a.modal, a.ringing = nil, ""
		}
		return
	}
	id, err := discord.ParseSnowflake(ring.ChannelID)
	if err != nil || a.ringing == ring.ChannelID {
		return
	}
	channel, name := discord.ChannelID(id), "Direct call"
	if ch, err := a.client.Cabinet.Channel(channel); err == nil {
		if name = ch.Name; name == "" && len(ch.DMRecipients) > 0 {
			name = client.UserName(ch.DMRecipients[0])
		}
	}
	a.dialog("Incoming Call", []client.Component{{Type: 10, Content: name + " is calling."}}, func(map[string]string) {
		a.ringing = ""
		a.joinCall(channel, name, false)
	})
	a.ringing, a.submitText = ring.ChannelID, "Join"
	if a.notifier != nil {
		go a.notifier.CreateNotification(name, "Incoming call")
	}
}
