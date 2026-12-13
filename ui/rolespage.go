package ui

import (
	"image"
	"image/color"
	"io"
	"slices"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type roleDraft struct {
	color          discord.Color
	hoist, mention bool
	perms          uint64
}

type roleState struct {
	roleEdit                                       discord.RoleID
	roleEditing                                    bool
	roleTab                                        string
	roleCounts                                     map[discord.RoleID]int
	roleSearch, permSearch, roleName, memberSearch widget.Editor
	roleNav                                        widget.List
	roleBar                                        layout.Widget
	roleHex                                        widget.Editor
	roleHexOpen                                    bool
	draft                                          roleDraft
}

var rolePalette = []uint32{0x1abc9c, 0x2ecc71, 0x3498db, 0x9b59b6, 0xe91e63, 0xf1c40f, 0xe67e22, 0xe74c3c, 0x95a5a6, 0x607d8b, 0x11806a, 0x1f8b4c, 0x206694, 0x71368a, 0xad1457, 0xc27c0e, 0xa84300, 0x992d22, 0x979c9f, 0x546e7a}

func (a *App) loadRoleCounts() {
	c, guild := a.client, a.settingsGuild
	a.async(func() error {
		counts, err := c.RoleCounts(guild)
		a.post(func() {
			if guild == a.settingsGuild {
				a.roleCounts = counts
			}
		})
		return err
	})
}

func (a *App) openRole(r discord.Role) {
	a.roleEdit, a.roleEditing, a.roleTab = r.ID, true, "Display"
	a.roleName.SingleLine = true
	a.roleName.SetText(r.Name)
	a.draft = roleDraft{r.Color, r.Hoist, r.Mentionable, uint64(r.Permissions)}
	a.serverBody.Position = layout.Position{}
}

func (a *App) rolesSorted(guild discord.GuildID) []discord.Role {
	roles, _ := a.client.Cabinet.Roles(guild)
	roles = slices.Clone(roles)
	slices.SortStableFunc(roles, func(x, y discord.Role) int { return y.Position - x.Position })
	return slices.DeleteFunc(roles, func(r discord.Role) bool { return r.ID == discord.RoleID(guild) })
}

func (a *App) searchBox(gtx layout.Context, editor *widget.Editor, hint string) layout.Dimensions {
	editor.SingleLine = true
	return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MagnifyingGlassIcon", 18, mutedColor) })
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					ed := material.Editor(a.theme, editor, hint)
					ed.Color, ed.HintColor, ed.TextSize = textColor, mutedColor, 14
					return ed.Layout(gtx)
				}),
			)
		})
	})
}

func (a *App) roleGlyph(gtx layout.Context, r discord.Role, size unit.Dp) layout.Dimensions {
	switch {
	case r.Icon != "":
		return a.avatar(gtx, client.RoleIconURL(r), "", size, 4)
	case r.UnicodeEmoji != "":
		gtx.Constraints.Min = image.Point{}
		return a.label(gtx, 18, textColor, font.Normal, 1, r.UnicodeEmoji)
	}
	return glyph(gtx, "ShieldIcon", size, mutedColor)
}

func (a *App) editButton(gtx layout.Context, click *widget.Clickable, name string) layout.Dimensions {
	return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		bg := rgb(0x2e2e33)
		if click.Hovered() {
			bg = rgb(0x3a3a40)
		}
		return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Pt(gtx.Dp(40), gtx.Dp(40))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, textColor) })
		})
	})
}

func (a *App) rolesPage(gtx layout.Context, guild discord.GuildID, add func(layout.Widget), gap func(int)) {
	a.roleBar = nil
	rule := func(gtx layout.Context) layout.Dimensions {
		s := image.Pt(gtx.Constraints.Max.X, 1)
		fill(gtx, menuEdge, s, 0)
		return layout.Dimensions{Size: s}
	}
	if a.roleEditing {
		a.roleEditor(gtx, guild, add, gap, rule)
		return
	}
	c := a.client
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, textColor, font.Normal, 2, "Use roles to group your server members and assign permissions.")
	})
	gap(16)
	everyone, err := c.Cabinet.Role(guild, discord.RoleID(guild))
	if err == nil {
		def := a.part("roles/default")
		if def.Clicked(gtx) {
			a.openRole(*everyone)
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, def, func(gtx layout.Context) layout.Dimensions {
				return framed(gtx, menuEdge, rgb(0x222226), func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "GroupIcon", 24, mutedColor) })
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 16, brightColor, font.Bold, 1, "Default Permissions")
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 12, mutedColor, font.Normal, 1, "@everyone • applies to all server members")
									}),
								)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ArrowSmallRightIcon", 24, mutedColor) }),
						)
					})
				})
			})
		})
	}
	gap(32)
	create := a.part("roles/create")
	if create.Clicked(gtx) {
		a.async(func() error {
			err := c.CreateRole(guild)
			a.post(a.loadRoleCounts)
			return err
		})
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.searchBox(gtx, &a.roleSearch, "Search Roles") }),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.button(gtx, create, "Create Role")
			}),
		)
	})
	gap(8)
	help := a.part("roles/help")
	if help.Clicked(gtx) {
		openURL("https://support.discord.com/hc/articles/206029707")
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return a.flow(gtx, 13, 14, 0, []span{{text: "Members use the color of the highest role they have on this list. Drag roles to reorder them. ", color: textColor, system: true}, {text: "Need help with permissions?", url: "https://support.discord.com/hc/articles/206029707", color: linkColor, system: true}}, map[int]*widget.Clickable{1: help}, openURL)
	})
	gap(24)
	query, all := strings.ToLower(a.roleSearch.Text()), a.rolesSorted(guild)
	roles := slices.DeleteFunc(slices.Clone(all), func(r discord.Role) bool { return !strings.Contains(strings.ToLower(r.Name), query) })
	add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, textColor, font.Bold, 1, "Roles – "+strconv.Itoa(len(all)))
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Dp(130)
				return a.label(gtx, 14, textColor, font.Bold, 1, "Members")
			}),
			layout.Rigid(layout.Spacer{Width: 108}.Layout),
		)
	})
	gap(8)
	add(rule)
	for _, r := range roles {
		row, edit, more := a.part("roles/row/"+r.ID.String()), a.part("roles/edit/"+r.ID.String()), a.part("roles/more/"+r.ID.String())
		if row.Clicked(gtx) || edit.Clicked(gtx) {
			a.openRole(r)
		}
		if more.Clicked(gtx) {
			a.menu, a.menuAt = &target{role: r.ID}, a.mouse
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, row, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.roleGlyph(gtx, r, 24) })
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, textColor, font.Medium, 1, r.Name) }),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if !r.Managed {
												return layout.Dimensions{}
											}
											return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "LockIcon", 14, mutedColor) })
										}),
									)
								})
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Dp(130)
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 14, textColor, font.Normal, 1, strconv.Itoa(a.roleCounts[r.ID]))
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Left: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "UserIcon", 16, mutedColor) })
									}),
								)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.editButton(gtx, edit, "PencilIcon") }),
							layout.Rigid(layout.Spacer{Width: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.editButton(gtx, more, "MoreHorizontalIcon") }),
						)
					})
				}),
				layout.Rigid(rule),
			)
		})
	}
}

func (a *App) roleEditor(gtx layout.Context, guild discord.GuildID, add func(layout.Widget), gap func(int), rule layout.Widget) {
	c := a.client
	role, err := c.Cabinet.Role(guild, a.roleEdit)
	if err != nil {
		a.roleEditing = false
		return
	}
	members, _ := c.Cabinet.Members(guild)
	var holders []discord.Member
	for _, m := range members {
		if slices.Contains(m.RoleIDs, role.ID) {
			holders = append(holders, m)
		}
	}
	count := max(a.roleCounts[role.ID], len(holders))
	tabs := []string{"Display", "Permissions", "Links", "Manage Members (" + strconv.Itoa(count) + ")"}
	keys := []string{"Display", "Permissions", "Links", "Members"}
	more := a.part("roles/editmore")
	if more.Clicked(gtx) {
		a.menu, a.menuAt = &target{role: role.ID}, a.mouse
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, a.text(20, true, "Edit Role — "+role.Name)),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, more, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MoreHorizontalIcon", 24, textColor) })
			}),
		)
	})
	gap(16)
	add(func(gtx layout.Context) layout.Dimensions {
		items := make([]layout.FlexChild, 0, len(tabs)*2)
		for i, t := range tabs {
			click := a.part("roles/tab/" + keys[i])
			if click.Clicked(gtx) {
				a.roleTab = keys[i]
			}
			on := a.roleTab == keys[i]
			items = append(items, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							col := textColor
							if on {
								col = rgb(0x99adff)
							}
							return layout.Inset{Bottom: 10, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, col, font.Medium, 1, t) })
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							s := image.Pt(gtx.Constraints.Min.X, gtx.Dp(2))
							if on {
								fill(gtx, rgb(0x5966f2), s, 0)
							}
							return layout.Dimensions{Size: s}
						}),
					)
				})
			}))
		}
		return layout.Flex{}.Layout(gtx, items...)
	})
	add(rule)
	gap(16)
	switch a.roleTab {
	case "Permissions":
		a.rolePermissions(gtx, add, gap)
	case "Links":
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 4, "Linking a connection or app requires members to connect their accounts before being added to the role.")
		})
	case "Members":
		a.roleMembers(gtx, guild, role, holders, add, gap)
	default:
		a.roleDisplay(gtx, guild, role, add, gap, rule)
	}
	a.dirtyBar(guild, role)
}

func (a *App) roleDisplay(gtx layout.Context, guild discord.GuildID, role *discord.Role, add func(layout.Widget), gap func(int), rule layout.Widget) {
	c := a.client
	add(a.text(14, true, "Role name"))
	gap(8)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.field(gtx, material.Editor(a.theme, &a.roleName, ""))
	})
	gap(16)
	add(rule)
	gap(16)
	add(a.roleStyles(gtx, *role))
	gap(12)
	boost := a.part("roles/unlock")
	if boost.Clicked(gtx) {
		a.settingsGuild = 0
		a.openBoosts()
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return background(gtx, rgb(0x222226), 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, brightColor, font.Bold, 2, "Make certain roles magical")
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 12, mutedColor, font.Normal, 2, "Unlock new role styles with Boosting.")
							}),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, boost, func(gtx layout.Context) layout.Dimensions {
							return background(gtx, rgb(0xffffff), 8, func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, rgb(0x060607), font.Medium, 1, "Unlock with Boosting")
								})
							})
						})
					}),
				)
			})
		})
	})
	gap(16)
	add(a.text(14, true, "Role color"))
	gap(4)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, mutedColor, font.Normal, 3, "Members use the color of the highest role they have on the roles list.")
	})
	gap(8)
	swatch := func(key string, col uint32, selected bool, pick func()) layout.FlexChild {
		click := a.part("roles/color/" + key)
		if click.Clicked(gtx) {
			pick()
		}
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(30), gtx.Dp(30))
					fill(gtx, rgb(col), size, 15)
					if selected {
						fill(gtx, color.NRGBA{A: 90}, image.Pt(gtx.Dp(10), gtx.Dp(10)), 5)
					}
					return layout.Dimensions{Size: size}
				})
			})
		})
	}
	hexClick := a.part("roles/hexopen")
	if hexClick.Clicked(gtx) {
		a.roleHexOpen = !a.roleHexOpen
		a.roleHex.SetText(strconv.FormatUint(uint64(a.draft.color), 16))
	}
	if a.roleHexOpen {
		if v, err := strconv.ParseUint(strings.TrimPrefix(a.roleHex.Text(), "#"), 16, 32); err == nil && v <= 0xffffff && discord.Color(v) != a.draft.color {
			a.draft.color = discord.Color(v)
		}
	}
	add(func(gtx layout.Context) layout.Dimensions {
		custom := rgb(uint32(a.draft.color))
		if a.draft.color == 0 {
			custom = rgb(0x99aab5)
		}
		big := func(col color.NRGBA, click *widget.Clickable, pencil bool) layout.FlexChild {
			return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Dp(62), gtx.Dp(48))
						fill(gtx, col, size, 4)
						if pencil {
							off := op.Offset(image.Pt(size.X-gtx.Dp(22), gtx.Dp(4))).Push(gtx.Ops)
							glyph(gtx, "PencilIcon", 14, brightColor)
							off.Pop()
						}
						return layout.Dimensions{Size: size}
					})
				})
			})
		}
		reset := a.part("roles/color/default")
		if reset.Clicked(gtx) {
			a.draft.color = 0
		}
		return layout.Flex{}.Layout(gtx, big(rgb(0x99aab5), reset, false), big(custom, hexClick, true))
	})
	add(func(gtx layout.Context) layout.Dimensions {
		if !a.roleHexOpen {
			return layout.Dimensions{}
		}
		a.roleHex.SingleLine = true
		return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.field(gtx, material.Editor(a.theme, &a.roleHex, "RRGGBB"))
		})
	})
	add(func(gtx layout.Context) layout.Dimensions {
		row := []layout.FlexChild{}
		for _, p := range rolePalette[:10] {
			row = append(row, swatch(strconv.FormatUint(uint64(p), 16), p, uint32(a.draft.color) == p, func() { a.draft.color = discord.Color(p) }))
		}
		return layout.Flex{}.Layout(gtx, row...)
	})
	add(func(gtx layout.Context) layout.Dimensions {
		row := []layout.FlexChild{}
		for _, p := range rolePalette[10:] {
			row = append(row, swatch(strconv.FormatUint(uint64(p), 16), p, uint32(a.draft.color) == p, func() { a.draft.color = discord.Color(p) }))
		}
		return layout.Flex{}.Layout(gtx, row...)
	})
	gap(16)
	add(a.text(14, true, "Role icon"))
	gap(4)
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, mutedColor, font.Normal, 4, "Upload an image under 256kb or pick a custom emoji from this server. We recommend at least 64x64 pixels. Members will see the icon for their highest role if they have multiple roles.")
	})
	gap(12)
	choose, remove := a.part("roles/icon/choose"), a.part("roles/icon/remove")
	if choose.Clicked(gtx) {
		id := role.ID
		go func() {
			file, err := a.explorer.ChooseFile(".png", ".jpg", ".jpeg", ".gif")
			if err != nil {
				return
			}
			defer file.Close()
			data, err := io.ReadAll(io.LimitReader(file, 256<<10))
			if err == nil {
				err = c.EditRole(guild, id, map[string]any{"icon": client.DataURL(data)})
			}
			a.post(func() {
				if err != nil {
					a.chatError = err.Error()
				}
			})
		}()
	}
	if remove.Clicked(gtx) {
		id := role.ID
		a.async(func() error { return c.EditRole(guild, id, map[string]any{"icon": nil, "unicode_emoji": nil}) })
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return background(gtx, rgb(0x1a1a1e), 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Pt(gtx.Dp(80), gtx.Dp(80))
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.roleGlyph(gtx, *role, 40) })
				})
			}),
			layout.Rigid(layout.Spacer{Width: 16}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.button(gtx, choose, "Choose Image")
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				b := material.Button(a.theme, remove, "Remove Icon")
				b.Background, b.Color = activeColor, alertColor
				return b.Layout(gtx)
			}),
		)
	})
	gap(16)
	add(a.rolePreview(*role))
	gap(24)
	add(rule)
	gap(16)
	add(a.switchRow(gtx, "role/hoist", "Display role members separately from online members", "", a.draft.hoist, func() { a.draft.hoist = !a.draft.hoist }))
	gap(16)
	add(rule)
	gap(16)
	add(a.switchRow(gtx, "role/mention", "Allow anyone to @mention this role", "Note: Members with the “Mention @everyone, @here, and All Roles” permission will always be able to ping this role.", a.draft.mention, func() { a.draft.mention = !a.draft.mention }))
	gap(40)
}

func (a *App) rolePermissions(gtx layout.Context, add func(layout.Widget), gap func(int)) {
	add(func(gtx layout.Context) layout.Dimensions {
		return a.searchBox(gtx, &a.permSearch, "Search permissions")
	})
	gap(16)
	query := strings.ToLower(a.permSearch.Text())
	for gi, g := range permGroups {
		var shown []perm
		for _, p := range g.list {
			if strings.Contains(strings.ToLower(p.name), query) || strings.Contains(strings.ToLower(p.desc), query) {
				shown = append(shown, p)
			}
		}
		if len(shown) == 0 {
			continue
		}
		clear := a.part("roles/clear")
		if gi == 0 && clear.Clicked(gtx) {
			a.draft.perms = 0
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, a.text(20, true, g.title)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if gi != 0 {
						return layout.Dimensions{}
					}
					return clickable(gtx, clear, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, rgb(0x99adff), font.Medium, 1, "Clear permissions")
					})
				}),
			)
		})
		gap(8)
		for i, p := range shown {
			add(a.switchRow(gtx, "perm/"+strconv.Itoa(int(p.bit)), p.name, p.desc, a.draft.perms&(1<<p.bit) != 0, func() { a.draft.perms ^= 1 << p.bit }))
			gap(12)
			if i < len(shown)-1 {
				add(func(gtx layout.Context) layout.Dimensions {
					s := image.Pt(gtx.Constraints.Max.X, 1)
					fill(gtx, menuEdge, s, 0)
					return layout.Dimensions{Size: s}
				})
				gap(12)
			}
		}
		gap(24)
	}
}

func (a *App) roleMembers(gtx layout.Context, guild discord.GuildID, role *discord.Role, holders []discord.Member, add func(layout.Widget), gap func(int)) {
	c := a.client
	add(func(gtx layout.Context) layout.Dimensions { return a.searchBox(gtx, &a.memberSearch, "Search Members") })
	gap(16)
	query := strings.ToLower(a.memberSearch.Text())
	for _, m := range holders {
		name := c.Name(m.User)
		if !strings.Contains(strings.ToLower(name+m.User.Username), query) {
			continue
		}
		remove := a.part("roles/member/" + m.User.ID.String())
		if remove.Clicked(gtx) {
			uid, rid := m.User.ID, role.ID
			confirm := func() { a.async(func() error { return c.SetRole(guild, uid, rid, false) }) }
			if a.shift {
				confirm()
			} else {
				a.post(func() {
					a.dialog("Remove member", []client.Component{{Type: 10, Content: "Remove " + name + " from role " + role.Name + "?\n\nHold shift when removing members to skip this modal."}}, func(map[string]string) { confirm() })
					a.submitText = "Remove"
				})
			}
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.avatar(gtx, client.AvatarURL(m.User), name, 24, 12)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Bold, 1, name) }),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, mutedColor, font.Normal, 1, m.User.Username)
								})
							}),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, remove, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 20, mutedColor) })
					}),
				)
			})
		})
	}
}

func (a *App) dirtyBar(guild discord.GuildID, role *discord.Role) {
	name := a.roleName.Text()
	if name == role.Name && a.draft == (roleDraft{role.Color, role.Hoist, role.Mentionable, uint64(role.Permissions)}) {
		return
	}
	save, reset, c, id, draft := a.part("roles/save"), a.part("roles/reset"), a.client, role.ID, a.draft
	a.roleBar = func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) && name != "" {
			a.async(func() error {
				return c.EditRole(guild, id, map[string]any{"name": name, "color": int(draft.color), "hoist": draft.hoist, "mentionable": draft.mention, "permissions": strconv.FormatUint(draft.perms, 10)})
			})
		}
		if reset.Clicked(gtx) {
			a.roleName.SetText(role.Name)
			a.draft = roleDraft{role.Color, role.Hoist, role.Mentionable, uint64(role.Permissions)}
		}
		return background(gtx, rgb(0x111214), 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, brightColor, font.Medium, 2, "Careful — you have unsaved changes!")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, reset, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 8, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, brightColor, font.Medium, 1, "Reset")
							})
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						b := material.Button(a.theme, save, "Save Changes")
						b.Background = rgb(0x248046)
						return b.Layout(gtx)
					}),
				)
			})
		})
	}
}

func (a *App) roleColumn(gtx layout.Context, guild discord.GuildID) layout.Dimensions {
	c := a.client
	roles := a.rolesSorted(guild)
	if every, err := c.Cabinet.Role(guild, discord.RoleID(guild)); err == nil {
		roles = append(roles, *every)
	}
	back, create := a.part("roles/back"), a.part("roles/new")
	if back.Clicked(gtx) {
		a.roleEditing = false
		a.loadRoleCounts()
	}
	if create.Clicked(gtx) {
		a.async(func() error { return c.CreateRole(guild) })
	}
	a.roleNav.Axis = layout.Vertical
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 12, Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, back, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ArrowLargeLeftIcon", 20, textColor) })
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, brightColor, font.Bold, 1, "Back") }),
							)
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, create, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PlusLargeIcon", 20, textColor) })
					}),
				)
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(a.theme, &a.roleNav).Layout(gtx, len(roles), func(gtx layout.Context, i int) layout.Dimensions {
				r := roles[i]
				click := a.part("roles/pick/" + r.ID.String())
				if click.Clicked(gtx) && r.ID != a.roleEdit {
					a.openRole(r)
				}
				return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, click, r.ID == a.roleEdit, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								col := rgb(0x99aab5)
								if r.Color != 0 {
									col = rgb(uint32(r.Color))
								}
								return layout.Inset{Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return dot(gtx, col, 12) })
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !r.Managed {
									return layout.Dimensions{}
								}
								return layout.Inset{Right: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "LockIcon", 14, mutedColor) })
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								name := r.Name
								if r.ID == discord.RoleID(guild) {
									name = "@everyone"
								}
								return a.label(gtx, 14, textColor, font.Medium, 1, name)
							}),
						)
					})
				})
			})
		}),
	)
}

var _ unit.Dp

func (a *App) roleName2(r discord.Role) color.NRGBA {
	if r.Color == 0 {
		return rgb(0x99aab5)
	}
	return rgb(uint32(r.Color))
}

func (a *App) roleStyles(gtx layout.Context, r discord.Role) layout.Widget {
	url := ""
	if me, err := a.client.Cabinet.Me(); err == nil {
		url = client.AvatarURL(*me)
	}
	card := func(name string, on bool) layout.FlexChild {
		return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				edge := rgb(0x2e2e33)
				if on {
					edge = rgb(0x5966f2)
				}
				return framed(gtx, edge, rgb(0x1a1a1e), func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, url, "W", 32, 16) })
									}),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										col := a.roleName2(r)
										if !on {
											col.A = 110
										}
										return a.label(gtx, 14, col, font.Medium, 2, "Wumpus "+r.UnicodeEmoji+"\nrocks are really old")
									}),
								)
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return background(gtx, rgb(0x222226), 0, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Inset{Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Medium, 1, name) })
								})
							})
						}),
					)
				})
			})
		})
	}
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.text(14, true, "Role Style")),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx, card("Solid", true), card("Gradient", false), card("Holographic", false))
			}),
		)
	}
}

func (a *App) rolePreview(r discord.Role) layout.Widget {
	url, name := "", "Wumpus"
	if me, err := a.client.Cabinet.Me(); err == nil {
		url = client.AvatarURL(*me)
	}
	themes := []struct{ bg, text, time color.NRGBA }{
		{rgb(0x2b2b30), rgb(0xefeff1), rgb(0x96979e)},
		{rgb(0x1a1a1e), rgb(0xefeff1), rgb(0x96979e)},
		{rgb(0x000000), rgb(0xefeff1), rgb(0x96979e)},
		{rgb(0xffffff), rgb(0x060607), rgb(0x5b5d66)},
	}
	return func(gtx layout.Context) layout.Dimensions {
		rows := make([]layout.FlexChild, 0, len(themes))
		for _, th := range themes {
			rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return background(gtx, th.bg, 0, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, url, "W", 40, 20) })
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 16, a.roleName2(r), font.Medium, 1, name+" "+r.UnicodeEmoji)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
													return a.label(gtx, 12, th.time, font.Normal, 1, "6:57 AM")
												})
											}),
										)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 16, th.text, font.Normal, 1, "rocks are really old")
									}),
								)
							}),
						)
					})
				})
			}))
		}
		return framed(gtx, menuEdge, rgb(0x1a1a1e), func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		})
	}
}
