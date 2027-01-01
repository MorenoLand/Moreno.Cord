package ui

import (
	"image"
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
)

func (a *App) toolbar(gtx layout.Context, m *message) layout.Dimensions {
	button := func(c *widget.Clickable, text string, draw layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(32), gtx.Dp(32))
			dims := clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				if c.Hovered() {
					fill(gtx, activeColor, size, gtx.Dp(6))
				}
				defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
				gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(20), gtx.Dp(20)))
				draw(gtx)
				return layout.Dimensions{Size: size}
			})
			a.tip(gtx, c, size, text, true)
			return dims
		})
	}
	icon := func(c *widget.Clickable, name, text string) layout.FlexChild {
		return button(c, text, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, mutedColor) })
	}
	var parts []layout.FlexChild
	if a.shift {
		c, channel, id := a.client, m.ChannelID, m.ID
		extra := func(key, name, text string, run func()) {
			click := a.part("shift/" + id.String() + "/" + key)
			if click.Clicked(gtx) {
				run()
			}
			parts = append(parts, icon(click, name, text))
		}
		copyText := func(value string) {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		}
		extra("id", "IdIcon", "Copy Message ID", func() { copyText(id.String()) })
		extra("link", "LinkIcon", "Copy Message Link", func() {
			guild := "@me"
			if m.GuildID.IsValid() {
				guild = m.GuildID.String()
			}
			copyText("https://discord.com/channels/" + guild + "/" + channel.String() + "/" + id.String())
		})
		extra("unread", "ChatMarkUnreadIcon", "Mark Unread", func() { a.async(func() error { return c.MarkUnread(channel, id) }) })
		if !m.GuildID.IsValid() || a.manages(m) {
			extra("pin", "PinIcon", "Pin Message", func() { a.requestPin(m) })
		}
	}
	picks := a.reactionPicks()
	if a.shift {
		picks = nil
	}
	for _, pick := range picks[:min(len(picks), 3)] {
		click := a.part("quick/" + m.ID.String() + "/" + string(pick.api))
		if click.Clicked(gtx) {
			emoji := pick.api
			a.post(func() { a.react(m, emoji) })
		}
		parts = append(parts, button(click, ":"+pick.name+":", func(gtx layout.Context) layout.Dimensions { return a.reactionIcon(gtx, pick, 20) }))
	}
	parts = append(parts,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(9), gtx.Dp(32))
			defer op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(6))).Push(gtx.Ops).Pop()
			fill(gtx, menuEdge, image.Pt(1, gtx.Dp(20)), 0)
			return layout.Dimensions{Size: size}
		}),
		icon(&m.actions[actReact], "ReactionIcon", "Add Reaction"),
	)
	if a.mine(m) {
		parts = append(parts, icon(&m.actions[actEdit], "PencilIcon", "Edit"))
	}
	forward := a.part("forward/" + m.ID.String())
	if forward.Clicked(gtx) {
		a.post(func() { a.forwardDialog(m) })
	}
	parts = append(parts, icon(&m.actions[actReply], "ArrowAngleLeftUpIcon", "Reply"), icon(forward, "ArrowAngleRightUpIcon", "Forward"))
	if a.publishable(m) {
		share := a.part("publish/" + m.ID.String())
		if share.Clicked(gtx) && !published(m) {
			a.post(func() { a.openPublish(m) })
		}
		text, tint := "Publish", mutedColor
		if published(m) {
			text, tint = "Published", menuEdge
		}
		parts = append(parts, button(share, text, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "AnnouncementsIcon", 20, tint) }))
	}
	trash := a.part("trash/" + m.ID.String())
	if trash.Clicked(gtx) {
		a.post(func() { a.requestDelete(m) })
	}
	switch {
	case !a.shift:
		parts = append(parts, icon(&m.actions[actMore], "MoreHorizontalIcon", "More"))
	case a.canDelete(m):
		parts = append(parts, button(trash, "Delete", func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "TrashIcon", 20, alertColor) }))
	}
	return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Flex{}.Layout(gtx, parts...) })
	})
}

func (a *App) floatingBar(gtx layout.Context, m *message, row image.Point) {
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &m.actions, Kinds: pointer.Enter | pointer.Leave | pointer.Scroll, ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Kind == pointer.Scroll {
			if length := a.list.Position.Length; length > 0 && len(a.messages) > 0 {
				a.list.ScrollBy(e.Scroll.Y * float32(len(a.messages)) / float32(length))
				gtx.Execute(op.InvalidateCmd{})
			}
		} else if ok {
			if m.overBar = e.Kind == pointer.Enter; m.overBar {
				a.barOwner = m.ID
			}
		}
	}
	if a.barOwner != m.ID {
		m.overBar = false
	}
	if a.searching || a.barOwner != m.ID || !m.hovered && !m.overBar || mobile() && a.drawerShift > 0 {
		return
	}
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(row.X, gtx.Dp(40))}
	record := op.Record(gtx.Ops)
	dims := a.toolbar(local, m)
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(row.X-dims.Size.X-gtx.Dp(48), -gtx.Dp(18))).Push(gtx.Ops)
	area := clip.Rect{Max: dims.Size}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.actions)
	call.Add(gtx.Ops)
	area.Pop()
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}
