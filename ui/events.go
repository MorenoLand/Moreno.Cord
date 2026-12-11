package ui

import (
	"errors"
	"fmt"
	"image"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
	"github.com/diamondburned/arikawa/v3/discord"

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

func eventEnd(e client.Event) time.Time {
	if e.End.IsZero() {
		return e.Start.Add(time.Hour)
	}
	return e.End
}

func (a *App) editEvent(e client.Event) {
	c, guild := a.client, a.guild
	const day, clock = "2006-01-02", "15:04"
	external := e.Type == 3
	start, end := e.Start.Local(), eventEnd(e).Local()
	topic := input("name", "Event Topic", e.Name)
	topic.Placeholder = "What's your event?"
	about := input("description", "Description", e.Description)
	about.Style, about.Placeholder = 2, "Tell people a little more about your event. Markdown, new lines, and links are supported."
	fields := []client.Component{topic, input("startDate", "Start Date", start.Format(day)), input("startTime", "Start Time", start.Format(clock))}
	if external || !e.End.IsZero() {
		fields = append(fields, input("endDate", "End Date", end.Format(day)), input("endTime", "End Time", end.Format(clock)))
	}
	a.dialog("Edit Event", append(fields, about), func(v map[string]string) {
		parse := func(date, hour string) (time.Time, error) {
			return time.ParseInLocation(day+" "+clock, strings.TrimSpace(v[date])+" "+strings.TrimSpace(v[hour]), time.Local)
		}
		begin, err := parse("startDate", "startTime")
		var finish time.Time
		if err == nil && (external || !e.End.IsZero()) {
			finish, err = parse("endDate", "endTime")
		}
		if err != nil {
			a.chatError = err.Error()
			return
		}
		name := strings.TrimSpace(v["name"])
		a.async(func() error {
			if err := c.UpdateEvent(guild, e.ID, name, v["description"], begin, finish, external); err != nil {
				return err
			}
			a.post(a.loadEvents)
			return nil
		})
	})
	a.submitText = "Save Changes"
}

func eventICS(e client.Event, guild discord.GuildID) string {
	end := eventEnd(e)
	escape := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", "\n", "\\n").Replace
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Moreno.Cord//EN\r\nBEGIN:VEVENT\r\n")
	fmt.Fprintf(&b, "UID:%s@discord.com\r\n", e.ID)
	fmt.Fprintf(&b, "DTSTAMP:%s\r\n", time.Now().UTC().Format("20060102T150405Z"))
	fmt.Fprintf(&b, "DTSTART:%s\r\nDTEND:%s\r\n", e.Start.UTC().Format("20060102T150405Z"), end.UTC().Format("20060102T150405Z"))
	fmt.Fprintf(&b, "SUMMARY:%s\r\n", escape(e.Name))
	if e.Description != "" {
		fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", escape(e.Description))
	}
	fmt.Fprintf(&b, "URL:https://discord.com/events/%s/%s\r\n", guild.String(), e.ID)
	b.WriteString("END:VEVENT\r\nEND:VCALENDAR\r\n")
	return b.String()
}

func calendarURL(kind string, e client.Event) string {
	end := eventEnd(e)
	v := url.Values{}
	switch kind {
	case "google":
		v.Set("action", "TEMPLATE")
		v.Set("text", e.Name)
		v.Set("dates", e.Start.UTC().Format("20060102T150405Z")+"/"+end.UTC().Format("20060102T150405Z"))
		v.Set("details", e.Description)
		return "https://calendar.google.com/calendar/render?" + v.Encode()
	case "yahoo":
		v.Set("v", "60")
		v.Set("title", e.Name)
		v.Set("st", e.Start.UTC().Format("20060102T150405Z"))
		v.Set("et", end.UTC().Format("20060102T150405Z"))
		v.Set("desc", e.Description)
		return "https://calendar.yahoo.com/?" + v.Encode()
	}
	v.Set("path", "/calendar/action/compose")
	v.Set("rru", "addevent")
	v.Set("subject", e.Name)
	v.Set("startdt", e.Start.UTC().Format("2006-01-02T15:04:05Z"))
	v.Set("enddt", end.UTC().Format("2006-01-02T15:04:05Z"))
	v.Set("body", e.Description)
	return "https://outlook.live.com/calendar/0/deeplink/compose?" + v.Encode()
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
	c, guild := a.client, a.guild
	can, me := c.GuildPermissions(guild), discord.UserID(0)
	if self, err := c.Cabinet.Me(); err == nil {
		me = self.ID
	}
	for i, e := range a.eventsPage.records {
		index, event := i, e
		sub := event.Start.Local().Format("Mon Jan 2, 3:04 PM") + " - " + eventLabel(event.Status)
		if event.UserCount > 0 {
			sub += " - " + strconv.Itoa(event.UserCount)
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
		manage := can.Has(discord.PermissionManageEvents) || event.CreatorID == me && can&(1<<44) != 0
		if manage && event.Status == 1 {
			menu.row(gtx, "start/"+event.ID, "Start Event", "", "", false, func() {
				a.async(func() error {
					if err := c.SetEventStatus(guild, event.ID, 2); err != nil {
						return err
					}
					a.post(a.loadEvents)
					return nil
				})
			})
		}
		if manage && event.Status == 4 {
			menu.row(gtx, "restore/"+event.ID, "Restore Event", "", "", false, func() {
				a.async(func() error {
					if err := c.SetEventStatus(guild, event.ID, 1); err != nil {
						return err
					}
					a.post(a.loadEvents)
					return nil
				})
			})
		}
		if manage && event.Status < 3 {
			menu.row(gtx, "edit/"+event.ID, "Edit Event", "", "", false, func() { a.post(func() { a.editEvent(event) }) })
		}
		menu.row(gtx, "link/"+event.ID, "Copy Event Link", "", "", false, copyText("https://discord.com/events/"+guild.String()+"/"+event.ID))
		menu.row(gtx, "id/"+event.ID, "Copy Event ID", "", "", false, copyText(event.ID))
		if event.CreatorID.IsValid() {
			creator := event.CreatorID
			menu.row(gtx, "profile/"+event.ID, "View Profile", "", "", false, func() { a.post(func() { a.openFullProfile(creator) }) })
		}
		menu.parts = append(menu.parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, mutedColor, 600, 1, "Add to Calendar")
			})
		}))
		menu.row(gtx, "google/"+event.ID, "Add to Google Calendar", "", "", false, func() { openURL(calendarURL("google", event)) })
		menu.row(gtx, "yahoo/"+event.ID, "Add to Yahoo", "", "", false, func() { openURL(calendarURL("yahoo", event)) })
		menu.row(gtx, "outlook/"+event.ID, "Add to Outlook", "", "", false, func() { openURL(calendarURL("outlook", event)) })
		menu.row(gtx, "ics/"+event.ID, "Download ICS file", "", "", false, func() {
			go func() {
				w, err := a.explorer.CreateFile(strings.ReplaceAll(event.Name, " ", "_") + ".ics")
				if err == nil {
					_, err = io.WriteString(w, eventICS(event, guild))
					err = errors.Join(err, w.Close())
				}
				if err != nil && !errors.Is(err, explorer.ErrUserDecline) {
					a.post(func() { a.chatError = err.Error() })
				}
			}()
		})
		if manage && event.Status == 1 {
			menu.row(gtx, "cancel/"+event.ID, "Cancel Event", "", "", true, func() {
				eventID := event.ID
				a.post(func() {
					a.dialog("Cancel Event?", []client.Component{{Type: 10, Content: "Are you sure you want to cancel this event?"}}, func(map[string]string) {
						a.async(func() error {
							if err := c.SetEventStatus(guild, eventID, 4); err != nil {
								return err
							}
							a.post(a.loadEvents)
							return nil
						})
					})
					a.submitText = "Cancel this Event"
				})
			})
		}
		menu.row(gtx, "report/"+event.ID, "Report Event", "", "", true, func() { a.startReportEvent(event.ID, guild) })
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
