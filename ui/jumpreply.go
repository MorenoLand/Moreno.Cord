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
	seekPages      int
}

func (a *App) seek(id discord.MessageID) {
	a.seeking, a.seekPages = id, 0
	a.seekStep()
}

func (a *App) seekStep() {
	if !a.seeking.IsValid() {
		return
	}
	if i := a.index(a.seeking); i >= 0 {
		a.list.ScrollTo(max(i-2, 0))
		a.list.Position.BeforeEnd = true
		a.flash, a.flashUntil, a.seeking = a.seeking, time.Now().Add(2*time.Second), 0
		return
	}
	if a.complete || a.seekPages >= 40 || len(a.messages) == 0 || a.messages[0].ID < a.seeking {
		a.seeking = 0
		return
	}
	if !a.fetching {
		a.seekPages++
		a.fetch(a.messages[0].ID)
	}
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
