package ui

import (
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

func (a *App) roleMenuView(gtx layout.Context, t target) layout.Dimensions {
	size, guild := gtx.Constraints.Max, a.settingsGuild
	if a.menuShade.Clicked(gtx) {
		a.menu = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	role, err := a.client.Cabinet.Role(guild, t.role)
	if err != nil {
		return layout.Dimensions{Size: size}
	}
	r, c := *role, a.client
	main := &menuList{a: a, scope: "rolemenu/"}
	if !r.Managed && r.ID != discord.RoleID(guild) {
		main.row(gtx, "duplicate", "Duplicate Role", "", "", false, func() {
			a.menu = nil
			a.async(func() error {
				err := c.DuplicateRole(guild, r)
				a.post(a.loadRoleCounts)
				return err
			})
		})
	}
	main.row(gtx, "id", "Copy Role ID", "", "", false, func() {
		a.menu = nil
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(r.ID.String()))})
	})
	if !r.Managed && r.ID != discord.RoleID(guild) {
		main.row(gtx, "delete", "Delete Role", "", "", true, func() {
			a.menu = nil
			a.post(func() {
				a.dialog("Delete Role", []client.Component{{Type: 10, Content: "Are you sure you want to delete the " + r.Name + " role? This action cannot be undone."}}, func(map[string]string) {
					a.async(func() error {
						err := c.DeleteRole(guild, r.ID)
						a.post(func() {
							if a.roleEdit == r.ID {
								a.roleEditing = false
							}
							a.loadRoleCounts()
						})
						return err
					})
				})
				a.submitText = "Delete"
			})
		})
	}
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}
