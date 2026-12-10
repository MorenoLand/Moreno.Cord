package ui

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
)

type replyJump struct {
	seeking, flash discord.MessageID
	flashUntil     time.Time
	detached       bool
}

func (a *App) seek(id discord.MessageID) {
	a.seeking = id
	if a.index(id) >= 0 {
		a.seekStep()
		return
	}
	c, channel, session := a.client, a.channel, a.session
	a.fetching = true
	go func() {
		found, err := c.Around(channel, id)
		a.post(func() {
			if session != a.session || channel != a.channel || a.seeking != id {
				return
			}
			a.fetching = false
			if err != nil {
				a.chatError, a.seeking = err.Error(), 0
				return
			}
			a.messages, a.firstNew, a.complete, a.detached = nil, 0, false, true
			for _, m := range found {
				a.messages = append(a.messages, a.wrap(m))
			}
			a.seekStep()
		})
	}()
}

func (a *App) seekStep() {
	if i := a.index(a.seeking); a.seeking.IsValid() && i >= 0 {
		a.list.ScrollTo(max(i-2, 0))
		a.list.Position.BeforeEnd = true
		a.flash, a.flashUntil = a.seeking, time.Now().Add(2*time.Second)
	}
	a.seeking = 0
}

func (a *App) jumpTop() {
	c, channel, session := a.client, a.channel, a.session
	if !channel.IsValid() {
		return
	}
	a.fetching = true
	go func() {
		found, err := c.After(channel, 0)
		a.post(func() {
			if session != a.session || channel != a.channel {
				return
			}
			a.fetching = false
			if err != nil {
				a.chatError = err.Error()
				return
			}
			a.messages, a.firstNew, a.complete = nil, 0, len(found) < 50
			a.detached = len(found) >= 50
			for _, m := range found {
				a.messages = append(a.messages, a.wrap(m))
			}
			a.list.Position = layout.Position{}
			a.list.Position.BeforeEnd = false
		})
	}()
}

func (a *App) fetchNewer() {
	if !a.detached || a.fetching || len(a.messages) == 0 {
		return
	}
	c, channel, session, last := a.client, a.channel, a.session, a.messages[len(a.messages)-1].ID
	a.fetching = true
	go func() {
		found, err := c.After(channel, last)
		a.post(func() {
			if session != a.session || channel != a.channel || !a.detached {
				return
			}
			a.fetching = false
			if err != nil {
				a.chatError = err.Error()
				return
			}
			for _, m := range found {
				if a.index(m.ID) < 0 {
					a.messages = append(a.messages, a.wrap(m))
				}
			}
			a.detached = len(found) >= 50
		})
	}()
}

func (a *App) flashed(gtx layout.Context, m *message, w layout.Widget) layout.Dimensions {
	if m.ID != a.flash || !gtx.Now.Before(a.flashUntil) {
		return w(gtx)
	}
	record := op.Record(gtx.Ops)
	dims := w(gtx)
	call := record.Stop()
	tint := accentColor
	tint.A = 45
	fill(gtx, tint, image.Pt(gtx.Constraints.Max.X, dims.Size.Y), 0)
	call.Add(gtx.Ops)
	gtx.Execute(op.InvalidateCmd{At: a.flashUntil})
	return dims
}
