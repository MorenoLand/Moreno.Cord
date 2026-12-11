package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"morenocord/client"
)

var iconAccount, iconTick = icon(icons.ActionAccountCircle), icon(icons.ActionCheckCircle)

type accountsUI struct {
	managing, adding, switchOpen, addFocus bool
	accountMenu                            string
}

func (a *App) switchAccount(id string) {
	token := client.AccountToken(id)
	if _, active := client.Accounts(); token == "" || id == active {
		return
	}
	a.dropSession("")
	client.SetActiveAccount(id)
	a.connect(token)
}

func (a *App) addAccount() {
	a.adding, a.addFocus, a.status, a.mfa = true, true, "", client.Ticket{}
	a.email.SetText("")
	a.password.SetText("")
	a.startQR()
}

func (a *App) cancelAdd() {
	a.adding = false
	a.stopQR()
	if a.client != nil {
		return
	}
	if token := client.SavedToken(); token != "" {
		a.connect(token)
	}
}

func (a *App) manageView(gtx layout.Context) layout.Dimensions {
	if !a.managing {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box, closer, add := a.part("accounts/shade"), a.part("accounts/box"), a.part("accounts/close"), a.part("accounts/add")
	box.Clicked(gtx)
	if shade.Clicked(gtx) || closer.Clicked(gtx) {
		a.managing, a.accountMenu = false, ""
		gtx.Execute(op.InvalidateCmd{})
	}
	if add.Clicked(gtx) {
		a.managing, a.accountMenu = false, ""
		a.post(a.addAccount)
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	list, active := client.Accounts()
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Max.X = min(gtx.Dp(480), size.X)
		gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					var rows []layout.FlexChild
					for i, acc := range list {
						id := acc.ID
						switchClick, more, out := a.part("accounts/switch/"+id), a.part("accounts/more/"+id), a.part("accounts/out/"+id)
						if switchClick.Clicked(gtx) {
							a.managing = false
							a.post(func() { a.switchAccount(id) })
						}
						if more.Clicked(gtx) {
							a.accountMenu = map[bool]string{true: "", false: id}[a.accountMenu == id]
						}
						if out.Clicked(gtx) {
							a.accountMenu, a.managing = "", false
							if id == active {
								a.post(func() { a.logout("") })
							} else {
								client.ForgetAccount(id)
							}
						}
						if i > 0 {
							rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								line := image.Pt(gtx.Constraints.Max.X, 1)
								fill(gtx, dividerColor, line, 0)
								return layout.Dimensions{Size: line}
							}))
						}
						rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 12, Bottom: 12, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, acc.Avatar, acc.Name, 40, 20) }),
									layout.Rigid(layout.Spacer{Width: 16}.Layout),
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 16, brightColor, font.Bold, 1, acc.Name)
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												if id != active {
													return layout.Dimensions{}
												}
												return a.label(gtx, 14, rgb(0x23a55a), font.Medium, 1, "Active account")
											}),
										)
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if id == active {
											return layout.Dimensions{}
										}
										return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return clickable(gtx, switchClick, func(gtx layout.Context) layout.Dimensions {
												bg := rgb(0x3b3b41)
												if switchClick.Hovered() {
													bg = rgb(0x46464d)
												}
												return background(gtx, bg, 4, func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Top: 8, Bottom: 8, Left: 20, Right: 20}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
														return a.label(gtx, 14, brightColor, font.Medium, 1, "Switch")
													})
												})
											})
										})
									}),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										dims := clickable(gtx, more, func(gtx layout.Context) layout.Dimensions {
											tint := mutedColor
											if more.Hovered() || a.accountMenu == id {
												tint = brightColor
											}
											return layout.UniformInset(4).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MoreHorizontalIcon", 24, tint) })
										})
										if a.accountMenu == id {
											deferred := op.Record(gtx.Ops)
											offset := op.Offset(image.Pt(0, dims.Size.Y+gtx.Dp(4))).Push(gtx.Ops)
											local := gtx
											local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(200), gtx.Dp(100))}
											framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
												return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
													gtx.Constraints.Min.X = gtx.Dp(120)
													return a.row(gtx, out, false, func(gtx layout.Context) layout.Dimensions {
														return a.label(gtx, 14, alertColor, font.Medium, 1, "Log out")
													})
												})
											})
											offset.Pop()
											op.Defer(gtx.Ops, deferred.Stop())
										}
										return dims
									}),
								)
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx, layout.Flexed(1, a.text(24, true, "Manage Accounts")), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 28, mutedColor) })
							}))
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(a.text(15, false, "Switch accounts, sign in, sign out, go wild.")),
						layout.Rigid(layout.Spacer{Height: 20}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
							})
						}),
						layout.Rigid(layout.Spacer{Height: 16}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return clickable(gtx, add, func(gtx layout.Context) layout.Dimensions {
								bg := activeColor
								if add.Hovered() {
									bg = rgb(0x36363c)
								}
								return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Inset{Top: 12, Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											gtx.Constraints.Min = image.Point{}
											return a.label(gtx, 15, brightColor, font.Medium, 1, "Add an account")
										})
									})
								})
							})
						}),
					)
				})
			})
		})
	})
}

func (a *App) addView(gtx layout.Context) layout.Dimensions {
	if !a.adding || a.client == nil {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box, closer, back, next := a.part("addaccount/shade"), a.part("addaccount/box"), a.part("addaccount/close"), a.part("addaccount/back"), a.part("addaccount/next")
	box.Clicked(gtx)
	if shade.Clicked(gtx) || closer.Clicked(gtx) || back.Clicked(gtx) {
		a.post(a.cancelAdd)
		gtx.Execute(op.InvalidateCmd{})
	}
	if next.Clicked(gtx) {
		a.signIn()
	}
	if a.addFocus {
		a.addFocus = false
		gtx.Execute(key.FocusCmd{Tag: &a.email})
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		dim := railColor
		dim.A = 200
		fill(gtx, dim, size, 0)
		return layout.Dimensions{Size: size}
	})
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		wide := size.X >= gtx.Dp(700)
		width := min(gtx.Dp(680), size.X-gtx.Dp(32))
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
		return box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, rgb(0x2b2d31), 8, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					form := func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(360))
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return a.loginFields(gtx)
					}
					content := form
					if wide {
						content = func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(form),
								layout.Rigid(layout.Spacer{Width: 32}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Max.X, gtx.Constraints.Min.X = gtx.Dp(240), gtx.Dp(240)
									return a.qrColumn(gtx)
								}),
							)
						}
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 24, brightColor, font.SemiBold, 1, "Add Account")
										}),
										layout.Rigid(layout.Spacer{Height: 8}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 15, mutedColor, font.Normal, 2, "Logging in to another account will let you easily switch between accounts on this device.")
										}),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, closer, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 28, mutedColor) })
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 24}.Layout),
						layout.Rigid(content),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if a.status == "" {
								return layout.Dimensions{}
							}
							return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 13, alertColor, font.Normal, 3, a.status)
							})
						}),
						layout.Rigid(layout.Spacer{Height: 24}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, back, func(gtx layout.Context) layout.Dimensions {
										bg := rgb(0x2b2d31)
										if back.Hovered() {
											bg = activeColor
										}
										return background(gtx, bg, 3, func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 14, brightColor, font.Medium, 1, "Back")
											})
										})
									})
								}),
								layout.Flexed(1, layout.Spacer{}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, next, func(gtx layout.Context) layout.Dimensions {
										bg := accentColor
										if next.Hovered() {
											bg = rgb(0x4752c4)
										}
										return background(gtx, bg, 3, func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Top: 10, Bottom: 10, Left: 24, Right: 24}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 14, brightColor, font.Medium, 1, "Continue")
											})
										})
									})
								}),
							)
						}),
					)
				})
			})
		})
	})
}
