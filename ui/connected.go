package ui

import (
	"gioui.org/layout"

	"morenocord/client"
)

func (a *App) loadLinked(page int) {
	c, session := a.client, a.session
	fetch := map[int]func() ([]client.Linked, error){pageAccount: c.Sessions, pageDevices: c.Sessions, pageApps: c.Connections}[page]
	if fetch == nil {
		return
	}
	a.linked, a.authorized, a.linkedPage = nil, nil, page
	a.async(func() error {
		list, err := fetch()
		var apps []client.Linked
		if page == pageApps && err == nil {
			apps, err = c.AuthorizedApps()
		}
		a.post(func() {
			if session == a.session && a.linkedPage == page {
				a.linked, a.authorized = list, apps
				if err != nil {
					a.note = err.Error()
				}
			}
		})
		return nil
	})
}

func (a *App) linkedRows(gtx layout.Context, add func(layout.Widget), kind int, list []client.Linked) {
	action := map[int]string{pageApps: "Deauthorize", pageConnections: "Disconnect"}[kind]
	for _, item := range list {
		click := a.part("linked/" + item.ID)
		if action != "" && click.Clicked(gtx) {
			c, id, page := a.client, item.ID, a.page
			from := kind
			remove := map[int]func(string) error{pageApps: c.Deauthorize, pageConnections: c.Disconnect}[from]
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
		add(a.card2(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.twoLines(gtx, item.Name, item.Detail, textColor) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if action == "" {
						return layout.Dimensions{}
					}
					return a.button(gtx, click, action)
				}),
			)
		}))
		if kind == pageConnections {
			add(a.switchRow(gtx, "shown/"+item.ID, "Display on profile", item.Name, item.Shown, func() {
				c, id, shown, page := a.client, item.ID, !item.Shown, a.page
				a.async(func() error {
					err := c.ShowConnection(id, shown)
					a.post(func() { a.loadLinked(page) })
					return err
				})
			}))
		}
	}
}
