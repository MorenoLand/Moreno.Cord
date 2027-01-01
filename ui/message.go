package ui

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type message struct {
	discord.Message
	spans      []span
	history    []span
	kept       bool
	jumbo      bool
	textClicks map[int]*widget.Clickable
	links      map[string]*widget.Clickable
	chips      map[discord.APIEmoji]*widget.Clickable
	actions    [5]widget.Clickable
	hovered    bool
	overBar    bool
	author     widget.Clickable
	faceTag    discord.UserID
	nameTag    discord.UserID
	nameClick  widget.Clickable
	richClicks map[string]map[int]*widget.Clickable
	revealed   map[string]bool
	gone       bool
}

const stickerGIF = 4

const (
	actReact = iota
	actReply
	actMore
	actEdit
	actAdd
)

func (a *App) wrap(m discord.Message) *message {
	if !m.GuildID.IsValid() {
		m.GuildID = a.guild
	}
	a.client.Learn(m.Author)
	out := &message{Message: m, links: map[string]*widget.Clickable{}, chips: map[discord.APIEmoji]*widget.Clickable{}, textClicks: map[int]*widget.Clickable{}, spans: markdown(a.client, m, "", nil), revealed: map[string]bool{}}
	out.jumbo = jumbo(out.spans)
	return out
}

func (a *App) messageRow(gtx layout.Context, i int) layout.Dimensions {
	if a.rowFull == nil {
		a.rowFull, a.rowLead, a.rowTop = map[discord.MessageID]int{}, map[discord.MessageID]int{}, map[discord.MessageID]int{}
	}
	id := a.messages[i].ID
	a.rowWidth, a.rowLead[id] = gtx.Constraints.Max.X, 0
	dims := a.leadRow(gtx, i)
	a.rowFull[id] = dims.Size.Y
	return dims
}

func (a *App) lead(id discord.MessageID, w layout.Widget) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		dims := w(gtx)
		a.rowLead[id] += dims.Size.Y
		return dims
	})
}

func (a *App) leadRow(gtx layout.Context, i int) layout.Dimensions {
	if a.split.IsValid() && discord.ChannelID(a.messages[i].ID) == a.channel {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, a.lead(a.messages[i].ID, a.postHeader), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.markedRow(gtx, i) }), layout.Rigid(a.rule(1, dividerColor)), layout.Rigid(a.postActions), layout.Rigid(a.rule(8, activeColor)), layout.Rigid(a.startConversation))
	}
	if i == 0 && a.complete && a.chatError == "" {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, a.lead(a.messages[i].ID, a.welcome), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.markedRow(gtx, i) }))
	}
	return a.markedRow(gtx, i)
}

func (a *App) markedRow(gtx layout.Context, i int) layout.Dimensions {
	if a.firstNew.IsValid() && a.messages[i].ID == a.firstNew {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, a.lead(a.messages[i].ID, a.newDivider), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.messageContent(gtx, i) }))
	}
	return a.flashed(gtx, a.messages[i], func(gtx layout.Context) layout.Dimensions { return a.messageContent(gtx, i) })
}

func (a *App) messageContent(gtx layout.Context, i int) layout.Dimensions {
	m := a.messages[i]
	if m.Type == 3 {
		return a.callMessage(gtx, m)
	}
	if m.Type == 6 {
		return a.systemRow(gtx, m, "PinIcon", " pinned a message to this channel.")
	}
	if m.Type == 7 {
		return a.joinRow(gtx, m)
	}
	if isMembership(m) {
		return a.membership(gtx, m)
	}
	grouped := i > 0 && a.messages[i-1].Author.ID == m.Author.ID && (a.messages[i-1].Type == discord.DefaultMessage || a.messages[i-1].Type == discord.InlinedReplyMessage) && m.ReferencedMessage == nil && m.Timestamp.Time().Sub(a.messages[i-1].Timestamp.Time()) < 7*time.Minute
	day := i == 0 || m.Timestamp.Time().Local().Format(time.DateOnly) != a.messages[i-1].Timestamp.Time().Local().Format(time.DateOnly)
	grouped = grouped && !day && !(a.split.IsValid() && discord.ChannelID(a.messages[i-1].ID) == a.channel)
	margin, pad := unit.Dp(12), unit.Dp(2)
	if grouped {
		margin, pad = 0, 1
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: m, Kinds: pointer.Enter | pointer.Leave | pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok {
			if e.Kind == pointer.Enter || e.Kind == pointer.Leave {
				if m.hovered = e.Kind == pointer.Enter; m.hovered {
					a.barOwner = m.ID
				}
			} else if e.Kind == pointer.Press && e.Buttons.Contain(pointer.ButtonSecondary) {
				a.post(func() { a.openMessageMenu(m) })
			}
		}
	}
	a.act(gtx, m)
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	separator := 0
	if day && i > 0 {
		separator = a.dateLine(gtx, m.Timestamp.Time().Local()).Size.Y
	}
	separator += gtx.Dp(margin)
	defer op.Offset(image.Pt(0, separator)).Push(gtx.Ops).Pop()
	record := op.Record(gtx.Ops)
	dims := layout.Inset{Top: pad, Bottom: pad, Left: 16, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if grouped {
					size := image.Pt(gtx.Dp(56), 0)
					if m.hovered {
						gtx.Constraints = layout.Constraints{Max: image.Pt(size.X, gtx.Dp(20))}
						layout.Inset{Top: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 11, mutedColor, font.Normal, 1, m.Timestamp.Time().Local().Format("3:04 PM"))
						})
					}
					return layout.Dimensions{Size: size}
				}
				if m.author.Clicked(gtx) {
					a.post(func() { a.showProfile(m.Author.ID) })
				}
				below := layout.Inset{Right: 16}
				if m.ReferencedMessage != nil {
					below.Top = 22
				}
				return below.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.userContext(gtx, &m.faceTag, m.Author.ID, client.UserName(m.Author), func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, &m.author, func(gtx layout.Context) layout.Dimensions {
							return a.face(gtx, m.Author.ID, client.AvatarURL(m.Author), client.UserName(m.Author), 40, "")
						})
					})
				})
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.messageBody(gtx, m, grouped) }),
		)
	})
	call := record.Stop()
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, m)
	if m.gone {
		fill(gtx, color.NRGBA{R: 242, G: 63, B: 67, A: 28}, dims.Size, 0)
	} else if a.reply != nil && a.reply.ID == m.ID {
		fill(gtx, color.NRGBA{R: 88, G: 101, B: 242, A: 24}, dims.Size, 0)
		fill(gtx, accentColor, image.Pt(gtx.Dp(2), dims.Size.Y), 0)
	} else if a.client.MentionsMe(m.Message, m.GuildID) {
		fill(gtx, rgb(0x2b2722), dims.Size, 0)
		fill(gtx, rgb(0xf0b232), image.Pt(gtx.Dp(2), dims.Size.Y), 0)
	} else if m.hovered || a.editing == m.ID {
		fill(gtx, rgb(0x2e3035), dims.Size, 0)
	}
	call.Add(gtx.Ops)
	pass.Pop()
	area.Pop()
	a.floatingBar(gtx, m, dims.Size)
	a.rowTop[m.ID] = separator
	dims.Size.Y += separator
	return dims
}

func (a *App) mine(m *message) bool {
	me, err := a.client.Cabinet.Me()
	return err == nil && me.ID == m.Author.ID
}

func (a *App) act(gtx layout.Context, m *message) {
	if m.actions[actReact].Clicked(gtx) {
		a.post(func() { a.openReactor(m) })
	}
	if m.actions[actReply].Clicked(gtx) {
		a.cancelCompose()
		a.reply, a.focus, a.quiet = m, true, a.client.QuietReplies.Load()
	}
	if m.actions[actMore].Clicked(gtx) {
		a.post(func() { a.openMessageMenu(m) })
	}
	if m.actions[actEdit].Clicked(gtx) && a.mine(m) {
		a.cancelCompose()
		a.startEdit(m)
		a.composer.SetText(m.Content)
	}
}

func (a *App) messageBody(gtx layout.Context, m *message, grouped bool) layout.Dimensions {
	var parts []layout.FlexChild
	a.headHeight = 0
	add := func(w layout.Widget) {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			dims := w(gtx)
			a.headHeight += dims.Size.Y
			return dims
		}))
	}
	line := func(size unit.Sp, s string) {
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, size, mutedColor, font.Normal, 1, s) })
	}
	if r := m.ReferencedMessage; r != nil {
		add(func(gtx layout.Context) layout.Dimensions { return a.replyLine(gtx, m) })
	}
	if !grouped {
		add(func(gtx layout.Context) layout.Dimensions {
			mark := a.markFor(m.ID, image.Pt(gtx.Dp(72), gtx.Dp(2)+a.headHeight))
			at := m.Timestamp.Time().Local()
			stamp := at.Format("1/2/2006 3:04 PM")
			switch at.Format(time.DateOnly) {
			case gtx.Now.Format(time.DateOnly):
				stamp = at.Format("3:04 PM")
			case gtx.Now.AddDate(0, 0, -1).Format(time.DateOnly):
				stamp = "Yesterday at " + at.Format("3:04 PM")
			}
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							name := a.client.AuthorName(m.GuildID, m.Author)
							if a.plugin(pluginRealNames) && name != m.Author.Username {
								name += " (" + m.Author.Username + ")"
							}
							return a.userContext(gtx, &m.nameTag, m.Author.ID, client.UserName(m.Author), func(gtx layout.Context) layout.Dimensions {
								if m.nameClick.Clicked(gtx) && !a.picked {
									a.post(func() { a.showProfile(m.Author.ID) })
								}
								return clickable(gtx, &m.nameClick, func(gtx layout.Context) layout.Dimensions {
									if m.nameClick.Hovered() {
										shade := a.nameColor(m)
										a.underline = &shade
									}
									pointer.CursorPointer.Add(gtx.Ops)
									record := op.Record(gtx.Ops)
									dims := a.userName(gtx, m.Author.ID, name, 15, brightColor, true, true)
									call := record.Stop()
									a.pickName(gtx, m, name, dims.Size, mark)
									call.Add(gtx.Ops)
									return dims
								})
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.appBadge(gtx, m.Author.Bot) }),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.opBadge(gtx, m.Author.ID) }),
					)
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 11, mutedColor, font.Normal, 1, stamp) }),
			)
		})
	}
	if len(m.spans) > 0 && !bareMedia(m.Message) {
		add(func(gtx layout.Context) layout.Dimensions {
			if a.editing == m.ID {
				return a.editView(gtx, m)
			}
			size := unit.Dp(20)
			if m.jumbo {
				size = 44
			}
			spans := m.spans
			if len(m.history) > 0 {
				spans = append(append([]span{}, m.history...), spans...)
			}
			if m.EditedTimestamp.IsValid() {
				spans = append(spans[:len(spans):len(spans)], span{text: " (edited)", color: mutedColor, scale: 0.66})
			}
			origin := image.Pt(gtx.Dp(72), gtx.Dp(2))
			if grouped {
				origin.Y = gtx.Dp(1)
			}
			origin.Y += a.headHeight
			mark := a.markFor(m.ID, origin)
			a.marking = mark
			defer func() {
				a.marking = nil
				if mark != nil && a.pickedText != nil {
					a.pickedText[m.ID] += mark.out.String()
				}
			}()
			record := op.Record(gtx.Ops)
			dims := a.flow(gtx, 15, size, 0, spans, m.textClicks, func(url string) {
				if strings.HasPrefix(url, spoilerLink) {
					m.revealed[url] = true
					m.spans = markdown(a.client, m.Message, "", m.revealed)
					gtx.Execute(op.InvalidateCmd{})
				} else {
					a.follow(url)
				}
			})
			call := record.Stop()
			area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
			pointer.CursorText.Add(gtx.Ops)
			area.Pop()
			call.Add(gtx.Ops)
			return dims
		})
	}
	for _, found := range client.InviteLink.FindAllStringSubmatch(m.Content, 4) {
		add(func(gtx layout.Context) layout.Dimensions { return a.inviteCard(gtx, found[1]) })
	}
	for _, e := range m.Embeds {
		if a.prefs.HideEmbeds {
			break
		}
		if notice, ok := parseSafety(e); ok && len(m.Embeds) == 1 {
			add(func(gtx layout.Context) layout.Dimensions { return a.safetyCard(gtx, notice) })
			continue
		}
		if client.InviteLink.MatchString(string(e.URL)) {
			continue
		}
		if t := e.Thumbnail; (e.Type == discord.GIFVEmbed || e.Type == discord.ImageEmbed) && t != nil {
			url := string(t.Proxy)
			if e.Type == discord.GIFVEmbed {
				url += "?format=gif&animated=true"
			}
			add(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.viewable(gtx, m, string(t.URL), url, int(t.Width), int(t.Height), func(gtx layout.Context) layout.Dimensions {
						return a.picture(gtx, url, int(t.Width), int(t.Height), min(gtx.Constraints.Max.X, gtx.Dp(400)), gtx.Dp(300))
					})
				})
			})
			continue
		}
		if e.Type == discord.VideoEmbed && e.Thumbnail != nil && e.Author == nil && e.Title == "" {
			continue
		}
		if e.Title != "" || e.Description != "" || len(e.Fields) > 0 || e.Author != nil || e.Footer != nil || e.Image != nil || e.Thumbnail != nil {
			add(func(gtx layout.Context) layout.Dimensions { return a.embed(gtx, m, e) })
		}
	}
	gallery := mosaicImages(m)
	if len(gallery) > 0 && !a.prefs.HideAttachments {
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.mosaic(gtx, m, gallery) })
		})
	}
	for _, file := range m.Attachments {
		if a.prefs.HideAttachments {
			break
		}
		if slices.ContainsFunc(gallery, func(g discord.Attachment) bool { return g.ID == file.ID }) {
			continue
		}
		add(func(gtx layout.Context) layout.Dimensions { return a.attachment(gtx, m, file) })
	}
	for _, s := range m.Stickers {
		url := stickerURL(s.ID, s.FormatType)
		add(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, url, "", 160, 0) })
	}
	for i, c := range client.Components(m.Message) {
		add(func(gtx layout.Context) layout.Dimensions { return a.component(gtx, m, c, "c"+strconv.Itoa(i)) })
	}
	if len(m.Reactions) > 0 && !a.prefs.HideReactions {
		add(func(gtx layout.Context) layout.Dimensions { return a.reactions(gtx, m) })
	}
	if m.Flags&flagEphemeral != 0 {
		add(func(gtx layout.Context) layout.Dimensions { return a.onlyYou(gtx, m) })
	}
	extra := a.client.Extra(m.ID)
	if f := extra.Forwarded; f != nil {
		add(func(gtx layout.Context) layout.Dimensions { return a.forwarded(gtx, m, f) })
	}
	if extra.Poll != "" {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 15, textColor, font.Medium, 12, extra.Poll)
		})
	}
	if a.bumps[m.ID] && !published(m) {
		add(func(gtx layout.Context) layout.Dimensions { return a.publishBar(gtx, m) })
	}
	if m.Flags&128 != 0 {
		line(14, a.client.AuthorName(m.GuildID, m.Author)+" is thinking…")
	} else if text := client.SystemText(m.Message, a.client.AuthorName(m.GuildID, m.Author)); text != "" {
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, mutedColor, font.Normal, 2, text) })
	} else if extra == (client.Extra{}) && m.Content == "" && len(m.Embeds)+len(m.Attachments)+len(m.Stickers)+len(m.Components) == 0 {
		line(14, "Unsupported message")
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}

func (a *App) reactions(gtx layout.Context, m *message) layout.Dimensions {
	var rows, cells []layout.FlexChild
	perRow := max(gtx.Constraints.Max.X/gtx.Dp(64), 1)
	flush := func() {
		row := cells
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, row...) }))
		cells = nil
	}
	for _, r := range m.Reactions {
		emoji := r.Emoji.APIString()
		chip := click(m.chips, emoji)
		if chip.Clicked(gtx) {
			c, channel, id := a.client, m.ChannelID, m.ID
			a.async(func() error { return c.ToggleReaction(channel, id, emoji, r.Me) })
		}
		bg, edge := activeColor, activeColor
		if r.Me {
			bg, edge = rgb(0x373a53), accentColor
		}
		cells = append(cells, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4, Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				dims := clickable(gtx, chip, func(gtx layout.Context) layout.Dimensions {
					return framed(gtx, edge, bg, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 3, Bottom: 3, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if r.Emoji.ID.IsValid() {
										return a.avatar(gtx, emojiURL(r.Emoji), "", 20, 0)
									}
									return a.avatar(gtx, twemoji(r.Emoji.Name), "", 20, 0)
								}),
								layout.Rigid(layout.Spacer{Width: 6}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, textColor, font.Medium, 1, strconv.Itoa(r.Count))
								}),
							)
						})
					})
				})
				a.reactorTip(gtx, m, r, chip, dims.Size)
				return dims
			})
		}))
		if len(cells) == perRow {
			flush()
		}
	}
	add := a.part("react+" + m.ID.String())
	if add.Clicked(gtx) {
		a.post(func() { a.openReactor(m) })
	}
	cells = append(cells, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, add, func(gtx layout.Context) layout.Dimensions {
				return framed(gtx, activeColor, activeColor, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ReactionIcon", 20, textColor) })
				})
			})
		})
	}))
	flush()
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) rich(gtx layout.Context, m *message, scope, content string, size unit.Sp) layout.Dimensions {
	if content == "" {
		return layout.Dimensions{}
	}
	spans := markdown(a.client, discord.Message{Content: content, GuildID: m.GuildID}, scope, m.revealed)
	return a.flow(gtx, size, 18, 0, spans, m.textClicksFor(scope), func(url string) {
		if strings.HasPrefix(url, spoilerLink) {
			m.revealed[url] = true
			gtx.Execute(op.InvalidateCmd{})
		} else {
			a.follow(url)
		}
	})
}

func (m *message) textClicksFor(key string) map[int]*widget.Clickable {
	if m.richClicks == nil {
		m.richClicks = map[string]map[int]*widget.Clickable{}
	}
	if m.richClicks[key] == nil {
		m.richClicks[key] = map[int]*widget.Clickable{}
	}
	return m.richClicks[key]
}

func (a *App) picture(gtx layout.Context, url string, width, height, maxWidth, maxHeight int) layout.Dimensions {
	if width <= 0 || height <= 0 {
		width, height = maxWidth, maxHeight
	}
	scale := min(1, float32(maxWidth)/float32(width), float32(maxHeight)/float32(height))
	size := image.Pt(max(int(float32(width)*scale), 1), max(int(float32(height)*scale), 1))
	gtx.Constraints = layout.Exact(size)
	defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(4)).Push(gtx.Ops).Pop()
	if p := a.images.get(url); p.ready {
		widget.Image{Src: p.frame(gtx), Fit: widget.Contain}.Layout(gtx)
	}
	return layout.Dimensions{Size: size}
}

func (a *App) videoPreview(gtx layout.Context, url string, t *discord.EmbedThumbnail) layout.Dimensions {
	click := a.part("video/" + url)
	if click.Clicked(gtx) {
		openURL(url)
	}
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		dims := a.picture(gtx, string(t.Proxy), int(t.Width), int(t.Height), min(gtx.Constraints.Max.X, gtx.Dp(400)), gtx.Dp(450))
		edge := gtx.Dp(52)
		defer op.Offset(dims.Size.Sub(image.Pt(edge, edge)).Div(2)).Push(gtx.Ops).Pop()
		fill(gtx, color.NRGBA{A: 170}, image.Pt(edge, edge), edge/2)
		local := gtx
		local.Constraints = layout.Exact(image.Pt(edge, edge))
		layout.Center.Layout(local, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return a.label(gtx, 22, brightColor, font.Normal, 1, "▶")
		})
		return dims
	})
}

func (a *App) embed(gtx layout.Context, m *message, e discord.Embed) layout.Dimensions {
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(432))
	gtx.Constraints.Min = image.Point{}
	scope := e.Title + e.Timestamp.Format(time.RFC3339Nano)
	var parts []layout.FlexChild
	add := func(w layout.Widget) {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, w) }))
	}
	if e.Provider != nil && e.Provider.Name != "" {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Normal, 1, e.Provider.Name)
		})
	}
	if e.Author != nil && e.Author.Name != "" {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, brightColor, font.SemiBold, 2, e.Author.Name)
		})
	}
	if e.Title != "" {
		add(func(gtx layout.Context) layout.Dimensions { return a.link(gtx, m, string(e.URL), e.Title) })
	}
	if e.Description != "" {
		add(func(gtx layout.Context) layout.Dimensions { return a.rich(gtx, m, scope, e.Description, 14) })
	}
	column := func(index int, f discord.EmbedField) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, brightColor, font.SemiBold, 2, f.Name)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.rich(gtx, m, scope+"."+strconv.Itoa(index), f.Value, 14)
				}),
			)
		}
	}
	for i := 0; i < len(e.Fields); {
		start, row := i, []discord.EmbedField{e.Fields[i]}
		for i++; row[0].Inline && i < len(e.Fields) && e.Fields[i].Inline && len(row) < 3; i++ {
			row = append(row, e.Fields[i])
		}
		add(func(gtx layout.Context) layout.Dimensions {
			var cells []layout.FlexChild
			for n, f := range row {
				cells = append(cells, layout.Flexed(1, column(start+n, f)))
			}
			return layout.Flex{Spacing: layout.SpaceEnd}.Layout(gtx, cells...)
		})
	}
	if e.Image != nil {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.viewable(gtx, m, string(e.Image.URL), string(e.Image.Proxy), int(e.Image.Width), int(e.Image.Height), func(gtx layout.Context) layout.Dimensions {
				return a.picture(gtx, string(e.Image.Proxy), int(e.Image.Width), int(e.Image.Height), gtx.Constraints.Max.X, gtx.Dp(300))
			})
		})
	} else if e.Thumbnail != nil && e.Type == discord.VideoEmbed {
		add(func(gtx layout.Context) layout.Dimensions { return a.videoPreview(gtx, string(e.URL), e.Thumbnail) })
	} else if e.Thumbnail != nil {
		add(func(gtx layout.Context) layout.Dimensions {
			if e.Thumbnail.Width >= 300 && (e.Type == discord.LinkEmbed || e.Type == discord.ArticleEmbed) {
				return a.picture(gtx, string(e.Thumbnail.Proxy), int(e.Thumbnail.Width), int(e.Thumbnail.Height), gtx.Dp(400), gtx.Dp(300))
			}
			return a.picture(gtx, string(e.Thumbnail.Proxy), int(e.Thumbnail.Width), int(e.Thumbnail.Height), gtx.Dp(120), gtx.Dp(80))
		})
	}
	var footer []string
	if e.Footer != nil && e.Footer.Text != "" {
		footer = append(footer, e.Footer.Text)
	}
	if e.Timestamp.IsValid() {
		footer = append(footer, e.Timestamp.Time().Local().Format("1/2/2006 3:04 PM"))
	}
	if len(footer) > 0 {
		add(func(gtx layout.Context) layout.Dimensions {
			text := func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, textColor, font.Normal, 2, strings.Join(footer, " • "))
			}
			if e.Footer == nil || e.Footer.ProxyIcon == "" {
				return text(gtx)
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.avatar(gtx, string(e.Footer.ProxyIcon), "", 20, 10)
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Flexed(1, text),
			)
		})
	}
	colored := e.Color > 0 && e.Color != discord.NullColor
	bar := rgb(0x1e2327)
	if colored {
		bar = rgb(uint32(e.Color))
	}
	return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		record := op.Record(gtx.Ops)
		dims := layout.Inset{Left: 16, Right: 16, Top: 4, Bottom: 14}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
		call := record.Stop()
		func() {
			defer clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(4)).Push(gtx.Ops).Pop()
			fill(gtx, rgb(0x242429), dims.Size, 0)
			fill(gtx, bar, image.Pt(gtx.Dp(4), dims.Size.Y), 0)
			call.Add(gtx.Ops)
		}()
		a.removeEmbeds(gtx, m, dims)
		return dims
	})
}

func (a *App) link(gtx layout.Context, m *message, url, text string) layout.Dimensions {
	if text == "" {
		return layout.Dimensions{}
	}
	if url == "" {
		return a.label(gtx, 14, brightColor, font.Bold, 2, text)
	}
	c := click(m.links, url)
	if c.Clicked(gtx) {
		openURL(url)
	}
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, linkColor, font.Bold, 2, text) })
}

func (a *App) attachment(gtx layout.Context, m *message, file discord.Attachment) layout.Dimensions {
	return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		still := strings.HasPrefix(file.ContentType, "image/")
		if strings.HasPrefix(file.ContentType, "video/") && file.Width > 0 && file.Height > 0 && !strings.HasPrefix(file.Filename, "SPOILER_") {
			return a.videoCard(gtx, file)
		}
		if !still || file.Width == 0 || file.Height == 0 || strings.HasPrefix(file.Filename, "SPOILER_") {
			if strings.HasPrefix(file.Filename, "SPOILER_") {
				return a.link(gtx, m, string(file.URL), "📎 "+file.Filename)
			}
			return a.fileCard(gtx, file)
		}
		w, h := float32(file.Width), float32(file.Height)
		scale := min(1, float32(min(gtx.Constraints.Max.X, gtx.Dp(400)))/w, float32(gtx.Dp(300))/h)
		size := image.Pt(max(int(w*scale), 1), max(int(h*scale), 1))
		c := click(m.links, string(file.URL))
		if c.Clicked(gtx) {
			a.viewAttachment(m, file)
			gtx.Execute(op.InvalidateCmd{})
		}
		gtx.Constraints = layout.Exact(size)
		defer func() { a.mediaPress(gtx, size, newMedia(string(file.URL), file.Filename)) }()
		return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			defer clip.UniformRRect(image.Rectangle{Max: size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
			if p := a.images.get(string(file.Proxy)); p.ready {
				widget.Image{Src: p.frame(gtx), Fit: widget.Contain}.Layout(gtx)
			} else {
				fill(gtx, sideColor, size, 0)
			}
			return layout.Dimensions{Size: size}
		})
	})
}

func (a *App) dateLine(gtx layout.Context, at time.Time) layout.Dimensions {
	return layout.Inset{Top: 16, Left: 16, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		rule := func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, dividerColor, size, 0)
			return layout.Dimensions{Size: size}
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, rule),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, mutedColor, font.Medium, 1, at.Format("January 2, 2006"))
				})
			}),
			layout.Flexed(1, rule),
		)
	})
}

func bareMedia(m discord.Message) bool {
	content := strings.TrimSpace(m.Content)
	return slices.ContainsFunc(m.Embeds, func(e discord.Embed) bool {
		return (e.Type == discord.GIFVEmbed || e.Type == discord.ImageEmbed) && e.Thumbnail != nil && string(e.URL) == content
	})
}

func (a *App) nameColor(m *message) color.NRGBA {
	if m.GuildID.IsValid() {
		if role := a.client.RoleLook(m.GuildID, m.Author.ID); role.Color != 0 {
			return rgb(role.Color)
		}
	}
	if s := a.client.Look(m.Author.ID).Style; s != nil && len(s.Colors) > 0 && !(m.GuildID.IsValid() && dark(s.Colors[0])) {
		return readable(s.Colors[0])
	}
	return brightColor
}

func (a *App) rule(height unit.Dp, c color.NRGBA) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(height))
			fill(gtx, c, size, 0)
			return layout.Dimensions{Size: size}
		})
	}
}
