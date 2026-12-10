package ui

import (
	"time"

	"gioui.org/layout"

	"morenocord/client"
)

func morning(days int) time.Time {
	y, m, d := time.Now().Date()
	return time.Date(y, m, d+days, 9, 0, 0, 0, time.Local)
}

func (a *App) remind(m *message, due time.Time) {
	c := a.client
	a.message = nil
	a.async(func() error { return c.Remind(m.ChannelID, m.ID, due) })
}

func (a *App) reminderRows(gtx layout.Context, list *menuList, m *message) {
	now := time.Now()
	later, label := 0, "Today at 9:00am"
	if now.Hour() >= 9 {
		later, label = 1, "Tomorrow at 9:00am"
	}
	monday := (8 - int(now.Weekday())) % 7
	if monday == 0 && now.Hour() >= 9 {
		monday = 7
	}
	for _, choice := range []struct {
		label string
		due   time.Time
	}{{"in 30m", now.Add(30 * time.Minute)}, {"in 1h", now.Add(time.Hour)}, {"in 4h", now.Add(4 * time.Hour)}, {label, morning(later)}, {"Monday at 9:00am", morning(monday)}} {
		list.row(gtx, choice.label, choice.label, "", "", false, func() { a.remind(m, choice.due) })
	}
	list.row(gtx, "custom", "Custom...", "", "", false, func() {
		a.message = nil
		a.post(func() {
			a.dialog("Create Reminder", []client.Component{input("due", "Date and time (YYYY-MM-DD HH:MM)", now.Add(time.Hour).Format("2006-01-02 15:04"))}, func(v map[string]string) {
				due, err := time.ParseInLocation("2006-01-02 15:04", v["due"], time.Local)
				if err != nil || due.Before(time.Now()) {
					a.chatError = "Reminder time must be a future date as YYYY-MM-DD HH:MM"
					return
				}
				a.remind(m, due)
			})
		})
	})
}

func (a *App) appRows(gtx layout.Context, list *menuList, m *message) {
	c := a.client
	for _, cmd := range a.appCommands {
		list.row(gtx, cmd.App+"/"+cmd.Name, cmd.Name, cmd.App, "", false, func() {
			a.message = nil
			a.async(func() error { return c.RunMessageCommand(cmd, m.ChannelID, m.GuildID, m.ID) })
		})
	}
}
