package ui

import (
	"image"
	"io"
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
)

type memberMenu struct {
	menuMember     discord.UserID
	menuName       string
	memberAt       image.Point
	memberShade    widget.Clickable
	memberContexts map[discord.UserID]*discord.UserID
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
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.menuMember, a.menuName, a.memberAt = id, name, a.mouse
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
	item := func(label string, danger bool, run func(gtx layout.Context)) {
		click := a.part("member/" + label)
		if click.Clicked(gtx) {
			a.menuMember = 0
			run(gtx)
			gtx.Execute(op.InvalidateCmd{})
		}
		color := textColor
		if danger {
			color = alertColor
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, color, font.Medium, 1, label) })
			})
		}))
	}
	item("Profile", false, func(layout.Context) { a.post(func() { a.showProfile(id) }) })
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
		item("Call", false, func(layout.Context) {
			c := a.client
			a.async(func() error {
				channel, err := c.DirectMessage(id)
				if err == nil {
					a.post(func() { a.direct(id); a.joinCall(channel, name, true) })
				}
				return err
			})
		})
	}
	if other && a.guild.IsValid() {
		item("Moderate "+strings.TrimSpace(name), true, func(layout.Context) { a.post(func() { a.moderate(id, name) }) })
	}
	item("Copy User ID", false, func(gtx layout.Context) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(id.String()))})
	})
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(220), 0), Max: image.Pt(gtx.Dp(220), size.Y)}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	defer op.Offset(image.Pt(max(min(a.memberAt.X, size.X-dims.Size.X-8), 0), max(min(a.memberAt.Y, size.Y-dims.Size.Y-8), 0))).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}
