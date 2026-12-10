package ui

import (
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type statusForm struct {
	statusEditing, statusPicking, statusClearing bool
	statusText                                   widget.Editor
	statusShade, statusBody                      widget.Clickable
	statusEmoji                                  choice
	statusAfter                                  int
}

var clearAfter = []struct {
	label string
	after time.Duration
}{{"24 hours", 24 * time.Hour}, {"4 hours", 4 * time.Hour}, {"1 hour", time.Hour}, {"30 minutes", 30 * time.Minute}, {"Don't clear", 0}}

func clearTime(at time.Time) string {
	if at.YearDay() != time.Now().YearDay() {
		return "tomorrow at " + at.Format("3:04 PM")
	}
	return at.Format("3:04 PM")
}

func (a *App) statusDialog() {
	a.closeOverlay()
	a.statusEditing, a.statusPicking, a.statusClearing, a.statusAfter, a.statusEmoji = true, false, false, 0, choice{}
	a.statusText.SingleLine = true
	a.statusText.SetText(a.account.Custom)
}

func (a *App) saveStatus() {
	c, text, after, emoji := a.client, strings.TrimSpace(a.statusText.Text()), clearAfter[a.statusAfter].after, string(a.statusEmoji.API)
	a.statusEditing, a.account.Custom = false, text
	var expires time.Time
	if after > 0 {
		expires = time.Now().Add(after)
	}
	a.async(func() error { return c.SetCustomStatus(text, emoji, expires) })
}

func (a *App) statusView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if !a.statusEditing {
		return layout.Dimensions{}
	}
	closing, save, emoji, clearing := a.part("statusmodal/close"), a.part("statusmodal/save"), a.part("statusmodal/emoji"), a.part("statusmodal/clear")
	if a.statusShade.Clicked(gtx) || closing.Clicked(gtx) {
		a.statusEditing = false
		gtx.Execute(op.InvalidateCmd{})
	}
	if save.Clicked(gtx) {
		a.saveStatus()
		gtx.Execute(op.InvalidateCmd{})
	}
	if emoji.Clicked(gtx) {
		a.statusPicking, a.statusClearing = !a.statusPicking, false
		gtx.Execute(op.InvalidateCmd{})
	}
	if clearing.Clicked(gtx) {
		a.statusClearing, a.statusPicking = !a.statusClearing, false
		gtx.Execute(op.InvalidateCmd{})
	}
	a.statusShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 170}, size, 0)
		return layout.Dimensions{Size: size}
	})
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Min: image.Pt(gtx.Dp(480), 0), Max: image.Pt(gtx.Dp(480), size.Y)}
		return a.statusBody.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 20, brightColor, font.Bold, 1, "Set your status")
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, closing, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 24, mutedColor, font.Normal, 1, "×") })
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 18}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Center.Layout(gtx, a.statusPreview) }),
						layout.Rigid(layout.Spacer{Height: 24}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, brightColor, font.Medium, 1, "Status")
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return framed(gtx, menuEdge, chatColor, func(gtx layout.Context) layout.Dimensions {
								return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return clickable(gtx, emoji, func(gtx layout.Context) layout.Dimensions {
												if a.statusEmoji.URL != "" {
													return a.avatar(gtx, a.statusEmoji.URL, "", 24, 0)
												}
												if a.statusEmoji.Text != "" {
													gtx.Constraints.Min = image.Point{}
													return a.label(gtx, 18, brightColor, font.Normal, 1, a.statusEmoji.Text)
												}
												return glyph(gtx, "ReactionIcon", 24, mutedColor)
											})
										}),
										layout.Rigid(layout.Spacer{Width: 12}.Layout),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											editor := material.Editor(a.theme, &a.statusText, "What have you been listening to?")
											editor.HintColor, editor.TextSize = mutedColor, 15
											return editor.Layout(gtx)
										}),
									)
								})
							})
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !a.statusPicking {
								return layout.Dimensions{}
							}
							gtx.Constraints.Max.Y = gtx.Dp(260)
							return a.emojiPicker(gtx, false, func(c choice) { a.statusEmoji, a.statusPicking = c, false })
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !a.statusClearing {
								return layout.Dimensions{}
							}
							var options []layout.FlexChild
							for i, option := range clearAfter {
								click := a.part("statusmodal/after/" + option.label)
								if click.Clicked(gtx) {
									a.statusAfter, a.statusClearing = i, false
									gtx.Execute(op.InvalidateCmd{})
								}
								label := option.label
								if option.after > 0 {
									label += " (" + clearTime(time.Now().Add(option.after)) + ")"
								}
								options = append(options, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return a.row(gtx, click, i == a.statusAfter, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, textColor, font.Normal, 1, label) })
								}))
							}
							return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Axis: layout.Vertical}.Layout(gtx, options...)
							})
						}),
						layout.Rigid(layout.Spacer{Height: 28}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							summary := "Don't clear"
							if after := clearAfter[a.statusAfter].after; after > 0 {
								summary = "Clear " + clearTime(time.Now().Add(after))
							}
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, clearing, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 15, textColor, font.Normal, 1, summary+"  ⌄")
									})
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									button := material.Button(a.theme, save, "Save")
									button.Inset = layout.Inset{Left: 32, Right: 32, Top: 12, Bottom: 12}
									return button.Layout(gtx)
								}),
							)
						}),
					)
				})
			})
		})
	})
}

func (a *App) statusPreview(gtx layout.Context) layout.Dimensions {
	var me discord.UserID
	if u, err := a.client.Cabinet.Me(); err == nil {
		me = u.ID
	}
	account, look := a.account, a.client.Look(me)
	edge, bg := borderColor, sideColor
	if len(account.Details.Colors) == 2 {
		edge, bg = rgb(uint32(account.Details.Colors[0])), shaded(account.Details.Colors[1])
	}
	width := gtx.Dp(302)
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Dp(400))}
	return framed(gtx, edge, bg, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				area := image.Pt(width-gtx.Dp(4), gtx.Dp(105))
				fill(gtx, activeColor, area, 0)
				if url := client.BannerURL(me, account.User.Banner); url != "" {
					if p := a.images.get(url); p.ready {
						a.cover(gtx, p, area)
					}
				}
				offset := op.Offset(image.Pt(gtx.Dp(12), gtx.Dp(61))).Push(gtx.Ops)
				a.face(gtx, me, a.selfAvatar, a.selfName, 80, a.client.Status())
				offset.Pop()
				bubble := op.Offset(image.Pt(gtx.Dp(104), area.Y-gtx.Dp(6))).Push(gtx.Ops)
				local := gtx
				local.Constraints = layout.Constraints{Max: image.Pt(area.X-gtx.Dp(116), gtx.Dp(48))}
				background(local, chatColor, 14, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 12, Right: 12, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						text := a.statusText.Text()
						if text == "" {
							text = "What have you been listening to?"
						}
						return a.label(gtx, 13, textColor, font.Normal, 2, text)
					})
				})
				bubble.Pop()
				return layout.Dimensions{Size: image.Pt(area.X, area.Y+gtx.Dp(50))}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 16, Right: 16, Bottom: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					parts := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.userName(gtx, me, a.selfName, 18, brightColor, false, true)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return a.label(gtx, 14, textColor, font.Normal, 1, strings.TrimSuffix(account.User.Username+" • "+account.Details.Pronouns, " • "))
								}),
								layout.Rigid(layout.Spacer{Width: 8}.Layout),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									if look.Tag == "" {
										return layout.Dimensions{}
									}
									return a.tag(gtx, look.Badge, look.Tag)
								}),
							)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							var badges []layout.FlexChild
							shown := min(len(account.Badges), 6)
							for _, b := range account.Badges[:shown] {
								badges = append(badges, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, client.BadgeURL(b.Icon), "", 18, 0) })
								}))
							}
							return layout.Flex{}.Layout(gtx, badges...)
						}),
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				})
			}),
		)
	})
}
