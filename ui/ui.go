package ui

import (
	"gioui.org/op/paint"
	"io"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
	"gioui.org/x/notify"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/ningen/v3"
	"github.com/diamondburned/ningen/v3/states/read"

	"morenocord/client"
	"morenocord/rpc"
)

type App struct {
	verifySending bool
	verifyNote string
	emojiPopout
	reactorTips
	mentionTags
	publishState
	guildCardState
	toneState
	memberResize
	alertState
	addEmojiState
	accountsUI
	window   *app.Window
	theme    *material.Theme
	images   *images
	explorer *explorer.Explorer
	notifier notify.Notifier
	mutex    sync.Mutex
	queue    []func()
	focused  bool

	client     *client.Client
	session    int
	connecting bool
	status     string

	login
	sidebar
	chat
	panel
	switcher
	friends
	overlay
	frame
	calls
	presenceServer *rpc.Server
	activity       presence
	stopScan       chan struct{}
	prefs          prefs
	picker
	popups
	slash
	forms
	launcher
	statusForm
	memberMenu
	memberPage
	channelMenu
	uploads []*upload
	pinsPopout
	replyJump
	videos map[string]*video
	deletePrompt
	sideResize
	newMessage
	forwarding
	tabbing
	shell
	imageViewer
	serverSettings
	activityFeed
	guildMenu
	eventsPage
	previews map[io.ReadCloser]*paint.ImageOp
	splashed bool
	splash   *splashAnim
	favorites
	discover
	bubbles []client.Bubble
	invites map[string]*client.Invite
	profileExtras
	serverActions
	plate  string
	faces  []font.FontFace
	loaded map[string]bool
	leaving
	typers                        map[discord.ChannelID]map[discord.UserID]time.Time
	hwnd                          atomic.Uintptr
	hidden, quitting, exitOnClose atomic.Bool
	turn                          sync.Mutex
}

func Run(w *app.Window) error {
	debug.SetGCPercent(40)
	theme := material.NewTheme()
	theme.Face = "gg sans, Segoe UI, Segoe UI Symbol, CJK"
	theme.Palette = material.Palette{Fg: textColor, Bg: chatColor, ContrastFg: brightColor, ContrastBg: accentColor}
	a := &App{window: w, theme: theme, explorer: explorer.NewExplorer(w), focused: true, faces: fonts(), loaded: map[string]bool{}}
	a.reshape()
	for _, f := range interfaceFonts {
		a.fetchFont(f)
	}
	a.notifier, _ = notify.NewNotifier()
	a.images = newImages(a.post)
	a.init()
	a.exitOnClose.Store(loadPrefs().ExitOnClose)
	a.startTray()
	a.listenLinks()
	if token := client.SavedToken(); token != "" {
		a.connect(token)
	} else {
		a.startQR()
	}
	var ops op.Ops
	for {
		e := w.Event()
		a.explorer.ListenEvents(e)
		a.viewEvent(e)
		switch e := e.(type) {
		case app.DestroyEvent:
			a.stopQR()
			if a.call != nil {
				a.call.Close()
			}
			if a.client != nil {
				a.client.Close()
			}
			return e.Err
		case app.ConfigEvent:
			a.focused, a.maximized = e.Config.Focused, e.Config.Mode == app.Maximized
			w.Invalidate()
		case app.FrameEvent:
			a.turn.Lock()
			a.drain()
			gtx := app.NewContext(&ops, e)
			if zoom := a.prefs.Zoom; zoom > 0 {
				gtx.Metric.PxPerDp *= float32(zoom) / 100
				gtx.Metric.PxPerSp *= float32(zoom) / 100
			}
			stillImages = a.prefs.NoAnimate
			a.guarded(gtx)
			a.turn.Unlock()
			e.Frame(gtx.Ops)
		}
	}
}

func (a *App) post(f func()) {
	a.mutex.Lock()
	a.queue = append(a.queue, f)
	a.mutex.Unlock()
	if !a.hidden.Load() {
		a.window.Invalidate()
		return
	}
	go func() {
		a.turn.Lock()
		defer a.turn.Unlock()
		a.drain()
	}()
}

func (a *App) drain() {
	a.mutex.Lock()
	queue := a.queue
	a.queue = nil
	a.mutex.Unlock()
	for _, f := range queue {
		f()
	}
}

func (a *App) async(work func() error) {
	session := a.session
	go func() {
		if err := work(); err != nil {
			a.post(func() {
				if session == a.session && !a.limited(err) {
					a.chatError = err.Error()
				}
			})
		}
	}()
}

func (a *App) connect(token string) {
	if a.client != nil {
		a.dropSession("")
	}
	a.stopQR()
	a.connecting, a.status = true, ""
	a.session++
	session := a.session
	go func() {
		c, err := client.Connect(token, func(ev gateway.Event) {
			a.post(func() {
				if session == a.session {
					a.handle(ev)
				}
			})
		})
		a.post(func() {
			a.connecting = false
			if err != nil {
				a.status = err.Error()
			}
			if c == nil {
				if err != nil && strings.Contains(err.Error(), "4004") {
					client.ForgetToken(token)
				}
				a.startQR()
				return
			}
			if me, err := c.Cabinet.Me(); err == nil {
				client.RememberAccount(client.SavedAccount{ID: me.ID.String(), Name: client.UserName(*me), Avatar: client.AvatarURL(*me)}, token)
			}
			a.adding = false
			a.client = c
			c.OnModal(func(m client.Modal) { a.post(func() { a.openModal(m) }) })
			c.OnRing(func(r client.Ring) { a.post(func() { a.incomingCall(r) }) })
			a.startPresence()
			a.loadSynced()
			a.selectGuild(0)
		})
	}()
}

func (a *App) logout(status string) {
	_, id := client.Accounts()
	a.dropSession(status)
	client.ForgetAccount(id)
	if token := client.SavedToken(); token != "" {
		a.connect(token)
		return
	}
	a.startQR()
}

func (a *App) dropSession(status string) {
	c := a.client
	a.leaveCall()
	a.stopPresence()
	a.client, a.status, a.sidebar, a.chat, a.panel, a.switcher = nil, status, sidebar{}, chat{}, panel{}, switcher{}
	a.friends, a.overlay, a.back, a.forward = friends{}, overlay{}, nil, nil
	a.session++
	a.init()
	if c != nil {
		go c.Close()
	}
}

func (a *App) init() {
	a.initSidebar()
	a.initChat()
	a.initPanel()
	a.initSwitcher()
	a.initFriends()
	a.initOverlay()
	a.initPicker()
	a.typers = map[discord.ChannelID]map[discord.UserID]time.Time{}
	a.prefs = loadPrefs()
}

func (a *App) handle(ev gateway.Event) {
	if a.client == nil {
		return
	}
	a.voiceEvent(ev)
	if _, ok := ev.(*gateway.ReadyEvent); ok {
		a.startPresence()
	}
	switch ev := ev.(type) {
	case *ningen.DisconnectedEvent:
		if ev.IsLoggedOut() {
			a.logout("Session expired")
		}
	case *gateway.MessageCreateEvent:
		delete(a.typers[ev.ChannelID], ev.Author.ID)
		if me, err := a.client.Cabinet.Me(); err == nil && !ev.GuildID.IsValid() && ev.Author.ID != me.ID && a.client.MessageMentions(&ev.Message).Has(ningen.MessageNotifies) && !slices.ContainsFunc(ev.Mentions, func(u discord.GuildUser) bool { return u.ID == me.ID }) {
			a.client.ReadState.MarkUnread(ev.ChannelID, ev.ID, 1)
		}
		a.received(ev.Message)
		a.alert(ev)
		a.refresh()
	case *gateway.ThreadUpdateEvent:
		a.retag(ev.Channel)
		a.refresh()
	case *gateway.MessageUpdateEvent:
		a.updated(ev.ID, ev.ChannelID)
	case *gateway.MessageDeleteEvent:
		a.deleted(ev.ID, ev.ChannelID)
	case *gateway.MessageReactionAddEvent:
		a.forgetReactors(ev.MessageID)
		a.updated(ev.MessageID, ev.ChannelID)
	case *gateway.MessageReactionRemoveEvent:
		a.forgetReactors(ev.MessageID)
		a.updated(ev.MessageID, ev.ChannelID)
	case *gateway.MessageReactionRemoveAllEvent:
		a.forgetReactors(ev.MessageID)
		a.updated(ev.MessageID, ev.ChannelID)
	case *gateway.TypingStartEvent:
		if me, err := a.client.Cabinet.Me(); err != nil || me.ID != ev.UserID {
			if a.typers[ev.ChannelID] == nil {
				a.typers[ev.ChannelID] = map[discord.UserID]time.Time{}
			}
			a.typers[ev.ChannelID][ev.UserID] = time.Now().Add(10 * time.Second)
			if ev.ChannelID == a.channel {
				a.typing[ev.UserID] = a.typers[ev.ChannelID][ev.UserID]
			}
		}
	case *gateway.GuildMemberListUpdateEvent:
		if ev.GuildID == a.guild {
			a.loadMembers()
		}
	case *gateway.VoiceStateUpdateEvent, *gateway.RelationshipAddEvent, *gateway.RelationshipRemoveEvent, *gateway.PresenceUpdateEvent, *read.UpdateEvent, *gateway.ChannelCreateEvent, *gateway.ChannelUpdateEvent, *gateway.ChannelDeleteEvent, *gateway.GuildCreateEvent, *gateway.GuildDeleteEvent, *gateway.ThreadCreateEvent, *gateway.ThreadDeleteEvent, *gateway.ThreadListSyncEvent, *gateway.ThreadMemberUpdateEvent, *gateway.ThreadMembersUpdateEvent:
		a.refresh()
	}
}

func (a *App) alert(ev *gateway.MessageCreateEvent) {
	if a.notifier == nil || a.prefs.Silent || a.client.Status() == discord.DoNotDisturbStatus || (a.focused && !a.hidden.Load() && ev.ChannelID == a.channel) || !a.client.MessageMentions(&ev.Message).Has(ningen.MessageNotifies) {
		return
	}
	title, body := a.client.AuthorName(ev.GuildID, ev.Author), ev.Content
	if r := []rune(body); len(r) > 200 {
		body = string(r[:200]) + "…"
	}
	go a.notifier.CreateNotification(title, body)
}

func (a *App) layout(gtx layout.Context) {
	a.screen = gtx.Constraints.Max
	a.logError()
	a.trackShift(gtx)
	gtx.Metric.PxPerSp = gtx.Metric.PxPerSp * 16 / 15
	fill(gtx, chatColor, gtx.Constraints.Max, 0)
	a.copyPick(gtx)
	a.shortcuts(gtx)
	a.openTabKeys(gtx)
	event.Op(gtx.Ops, a)
	defer a.trackMouse(gtx)
	if a.splashing() {
		a.splashView(gtx)
		return
	}
	defer a.captchaView(gtx, gtx.Constraints.Max)
	if a.client == nil {
		a.loginBackdrop(gtx)
	}
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.titleBar),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			if a.client == nil {
				return a.loginView(gtx)
			}
			if a.verifying() {
				return a.verifyView(gtx)
			}
			return layout.Stack{}.Layout(gtx,
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = gtx.Constraints.Max
					if mobile() {
						return a.mobileShell(gtx)
					}
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(a.leftView),
						layout.Flexed(1, a.mainView),
					)
				}),
				layout.Expanded(a.switcherView),
				layout.Expanded(a.overlayView),
				layout.Expanded(a.contextView),
				layout.Expanded(a.composerMenuView),
				layout.Expanded(a.popupView),

				layout.Expanded(a.modalView),
				layout.Expanded(a.favoritesMenu),
				layout.Expanded(a.statusView),
				layout.Expanded(a.memberMenuView),
				layout.Expanded(a.eventsView),
				layout.Expanded(a.serverSettingsView),
				layout.Expanded(a.pinsView), layout.Expanded(a.searchView), layout.Expanded(a.audioMenuView), layout.Expanded(a.deleteView), layout.Expanded(a.publishView), layout.Expanded(a.manageView), layout.Expanded(a.emojiPopView), layout.Expanded(a.guildCardView), layout.Expanded(a.alertView), layout.Expanded(a.addEmojiView), layout.Expanded(a.addView), layout.Expanded(a.newMessageView), layout.Expanded(a.forwardView), layout.Expanded(a.tabPickerView), layout.Expanded(a.viewerView), layout.Expanded(a.fileView),
			)
		}),
	)
}

func (a *App) dismiss() {
	switch {
	case a.open:
		a.open = false
	case a.tooLong > 0:
		a.tooLong, a.focus = 0, true
	case a.confirm != nil || a.menu != nil:
		a.confirm, a.menu = nil, nil
	case a.overlayOpen():
		a.closeOverlay()
	case a.publishing != 0:
		a.publishing = 0
	case a.message != nil || a.reactor != nil || a.composing:
		a.message, a.reactor, a.composing = nil, nil, false
	case a.reply != nil || a.editing != 0 || a.threading != 0:
		a.cancelCompose()
	}
}
