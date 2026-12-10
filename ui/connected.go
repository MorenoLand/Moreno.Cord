package ui

import (
	"gioui.org/font"
	"gioui.org/layout"

	"morenocord/client"
)

func (a *App) loadLinked(page int) {
	c, session := a.client, a.session
	fetch := map[int]func() ([]client.Linked, error){pageApps: c.AuthorizedApps, pageDevices: c.Sessions, pageConnections: c.Connections}[page]
	if fetch == nil {
		return
	}
	a.linked, a.linkedPage = nil, page
	a.async(func() error {
		list, err := fetch()
		a.post(func() {
			if session == a.session && a.linkedPage == page {
				a.linked = list
				if err != nil {
					a.note = err.Error()
				}
			}
		})
		return nil
	})
}

func (a *App) linkedRows(gtx layout.Context, add func(layout.Widget)) {
	action := map[int]string{pageApps: "Deauthorize", pageConnections: "Disconnect"}[a.page]
	for _, item := range a.linked {
		click := a.part("linked/" + item.ID)
		if action != "" && click.Clicked(gtx) {
			c, id, page := a.client, item.ID, a.page
			remove := map[int]func(string) error{pageApps: c.Deauthorize, pageConnections: c.Disconnect}[page]
			name := item.Name
			a.post(func() {
				a.dialog(action+" "+name, []client.Component{{Type: 10, Content: action + " " + name + "?"}}, func(map[string]string) {
					a.async(func() error {
						err := remove(id)
						a.post(func() { a.loadLinked(page) })
						return err
					})
				})
			})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, item.Name, item.Detail, textColor) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if action == "" {
						return layout.Dimensions{}
					}
					return a.button(gtx, click, action)
				}),
			)
		})
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, mutedColor, font.Normal, 2, a.note)
	})
}

func (a *App) toggleRow(gtx layout.Context, key, label string, on bool, flip func()) layout.Widget {
	click := a.part("toggle/" + key)
	if click.Clicked(gtx) {
		flip()
	}
	state := "Off"
	if on {
		state = "On"
	}
	return a.settingRow(label, "", click, state)
}
