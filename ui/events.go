package ui

import (
	"image"
	"io"
	"strconv"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type eventsPage struct {
	visible  bool
	records  []client.Event
	expanded int
	view     widget.List
	backdrop widget.Clickable
}

func (a *App) openEvents() {
	a.eventsPage.visible, a.eventsPage.expanded = true, -1
	a.eventsPage.view.Position = layout.Position{}
	a.loadEvents()
}

func (a *App) loadEvents() {
	c, guild, session := a.client, a.guild, a.session
	go func() {
		records, err := c.ScheduledEvents(guild)
		a.post(func() {
			if session != a.session || guild != a.guild {
				return
			}
			if err != nil {
				a.chatError = err.Error()
				return
			}
			a.eventsPage.records = records
		})
	}()
}

func eventLabel(status int) string {
	switch status {
	case 2:
		return "Active"
	case 3:
		return "Completed"
	case 4:
		return "Canceled"
	}
	return "Scheduled"
}

func (a *App) eventsView(gtx layout.Context) layout.Dimensions {
	if !a.eventsPage.visible {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	close := func() {
		a.eventsPage.visible = false
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.eventsPage.backdrop.Clicked(gtx) {
		close()
		return layout.Dimensions{}
	}
	a.eventsPage.backdrop.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		shade := rgb(0x000000)
		shade.A = 180
		fill(gtx, shade, size, 0)
		return layout.Dimensions{Size: size}
	})
	menu := &menuList{a: a, scope: "events/"}
	copyText := func(value string) func() {
		return func() {
			gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(value))})
		}
	}
	menu.parts = append(menu.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 18, brightColor, 700, 1, "Events")
		})
	}))
	if len(a.eventsPage.records) == 0 {
		menu.parts = append(menu.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, mutedColor, 400, 1, "No upcoming events.")
			})
		}))
	}
	c, guild := a.client, a.guild
	for i, e := range a.eventsPage.records {
		index, event := i, e
		sub := event.Start.Local().Format("Mon Jan 2, 3:04 PM") + " - " + eventLabel(event.Status)
		if event.UserCount > 0 {
			sub += " - " + strconv.Itoa(event.UserCount) + " interested"
		}
		menu.row(gtx, "event/"+event.ID, event.Name, sub, ">", false, func() {
			if a.eventsPage.expanded == index {
				a.eventsPage.expanded = -1
			} else {
				a.eventsPage.expanded = index
			}
		})
		if a.eventsPage.expanded != index {
			continue
		}
		if event.Status == 1 {
			menu.row(gtx, "start/"+event.ID, "Start Event", "", "", false, func() {
				a.async(func() error {
					if err := c.SetEventStatus(guild, event.ID, 2); err != nil {
						return err
					}
					a.loadEvents()
					return nil
				})
			})
		}
		menu.row(gtx, "link/"+event.ID, "Copy Event Link", "", "", false, copyText("https://discord.com/events/"+guild.String()+"/"+event.ID))
		menu.row(gtx, "id/"+event.ID, "Copy Event ID", "", "", false, copyText(event.ID))
		if event.Status == 1 {
			menu.row(gtx, "cancel/"+event.ID, "Cancel Event", "", "", true, func() {
				a.async(func() error {
					if err := c.SetEventStatus(guild, event.ID, 4); err != nil {
						return err
					}
					a.loadEvents()
					return nil
				})
			})
		}
	}
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(440), 0), Max: image.Pt(gtx.Dp(440), size.Y-gtx.Dp(80))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			a.eventsPage.view.Axis = layout.Vertical
			return material.List(a.theme, &a.eventsPage.view).Layout(gtx, len(menu.parts), func(gtx layout.Context, i int) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, menu.parts[i])
			})
		})
	})
	call := record.Stop()
	defer op.Offset(size.Sub(dims.Size).Div(2)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}


