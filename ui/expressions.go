package ui

import (
	"image"
	"image/color"
	"io"
	"regexp"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

var unsafeName = regexp.MustCompile(`\W`)

func isExpression(tab string) bool { return tab == "Emoji" || tab == "Stickers" || tab == "Soundboard" }

func (a *App) loadExpressions() {
	c, guild, page := a.client, a.settingsGuild, a.serverTab
	a.async(func() error {
		list, err := c.Expressions(guild, page)
		a.post(func() {
			if guild == a.settingsGuild && page == a.serverTab {
				a.expr = list
			}
		})
		return err
	})
}

func (a *App) uploadExpression(guild discord.GuildID, page string) {
	c, kinds := a.client, map[string][]string{"Emoji": {".png", ".jpg", ".jpeg", ".gif"}, "Stickers": {".png", ".apng", ".gif", ".jpg", ".jpeg"}, "Soundboard": {".mp3", ".ogg", ".wav"}}[page]
	go func() {
		file, err := a.explorer.ChooseFile(kinds...)
		if err != nil {
			return
		}
		defer file.Close()
		name := "upload"
		if n, ok := file.(interface{ Name() string }); ok {
			base := n.Name()
			base = base[strings.LastIndexAny(base, `\/`)+1:]
			name = unsafeName.ReplaceAllString(strings.TrimSuffix(base, base[strings.LastIndex(base, "."):]), "_")
		}
		data, err := io.ReadAll(io.LimitReader(file, 8<<20))
		if err == nil {
			switch page {
			case "Emoji":
				err = c.UploadEmoji(guild, name, data)
			case "Stickers":
				err = c.UploadSticker(guild, name, data)
			default:
				err = c.UploadSound(guild, name, data)
			}
		}
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
			}
			a.loadExpressions()
		})
	}()
}

func (a *App) expressionPage(gtx layout.Context, guild discord.GuildID, g *discord.Guild, add func(layout.Widget), gap func(int)) {
	page, c := a.serverTab, a.client
	upload := a.part("expr/upload")
	if upload.Clicked(gtx) {
		a.uploadExpression(guild, page)
	}
	button := func(label string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return a.button(gtx, upload, label)
		}
	}
	rule := func(gtx layout.Context) layout.Dimensions {
		s := image.Pt(gtx.Constraints.Max.X, 1)
		fill(gtx, menuEdge, s, 0)
		return layout.Dimensions{Size: s}
	}
	user := func(gtx layout.Context, e client.Expression) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, e.UserImage, e.User, 20, 10) })
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Normal, 1, e.User) }),
		)
	}
	remove := func(e client.Expression, hovered func() bool) layout.Widget {
		click := a.part("expr/remove/" + e.ID)
		if click.Clicked(gtx) {
			a.async(func() error {
				err := c.DeleteExpression(guild, page, e.ID)
				a.post(a.loadExpressions)
				return err
			})
		}
		return func(gtx layout.Context) layout.Dimensions {
			if !hovered() && !click.Hovered() {
				return layout.Dimensions{}
			}
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 20, alertColor) })
		}
	}
	switch page {
	case "Emoji":
		limit := [4]int{50, 100, 150, 250}[min(int(g.NitroBoost), 3)]
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 3, "Add up to "+strconv.Itoa(limit)+" custom emoji that anyone can use in this server. Animated GIF emoji may be used by members with Discord Nitro.")
		})
		gap(16)
		add(button("Upload Emoji"))
		gap(24)
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, textColor, font.Normal, 3, "If you want to upload multiple emojis or skip the editor, drag and drop the file(s) onto this page. The emojis will be named using the file name.")
		})
		gap(16)
		add(rule)
		var still, moving []client.Expression
		for _, e := range a.expr {
			if e.Animated {
				moving = append(moving, e)
			} else {
				still = append(still, e)
			}
		}
		for i, set := range []struct {
			title string
			list  []client.Expression
		}{{"Emoji", still}, {"Animated Emoji", moving}} {
			if i == 1 && len(set.list) == 0 {
				continue
			}
			gap(28)
			add(a.text(20, true, set.title))
			gap(4)
			add(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, mutedColor, font.Normal, 1, strconv.Itoa(max(limit-len(set.list), 0))+" slots available")
			})
			gap(16)
			a.expressionTable(gtx, guild, set.list, add, user)
		}
		gap(40)
	case "Stickers":
		free := [4]int{5, 15, 30, 60}[min(int(g.NitroBoost), 3)]
		add(a.text(16, true, "Upload Instructions"))
		gap(8)
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 4, "Stickers can be static (JPG, PNG) or animated (APNG, GIF). Stickers must be exactly 320 x 320 pixels and no larger than 512KB. We will automatically resize static JPG, PNG and animated GIF stickers for you.")
		})
		gap(24)
		add(rule)
		gap(24)
		add(func(gtx layout.Context) layout.Dimensions {
			return framed(gtx, menuEdge, rgb(0x222226), func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return background(gtx, rgb(0x242429), 0, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
										return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 16, brightColor, font.Bold, 1, "Free Slots")
											}),
											layout.Rigid(func(gtx layout.Context) layout.Dimensions {
												return a.label(gtx, 12, mutedColor, font.Normal, 1, strconv.Itoa(max(free-len(a.expr), 0))+" of "+strconv.Itoa(free)+" slots available")
											}),
										)
									}),
									layout.Rigid(button("Upload Sticker")),
								)
							})
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							cells := make([]layout.FlexChild, 0, free*2)
							for i := 0; i < min(free, 5); i++ {
								var e *client.Expression
								if i < len(a.expr) {
									e = &a.expr[i]
								}
								cells = append(cells, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min.Y = gtx.Dp(140)
									return background(gtx, rgb(0x1c1c20), 8, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(140))
										if e == nil {
											return layout.Dimensions{Size: gtx.Constraints.Min}
										}
										return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, e.Image, "", 72, 0) }),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Normal, 1, e.Name) })
												}),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
														return a.label(gtx, 12, mutedColor, font.Normal, 1, e.User)
													})
												}),
											)
										})
									})
								}), layout.Rigid(layout.Spacer{Width: 8}.Layout))
							}
							return layout.Flex{}.Layout(gtx, cells[:len(cells)-1]...)
						})
					}),
				)
			})
		})
	default:
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 14, textColor, font.Normal, 3, "Upload custom sound reactions that anyone in this server can use. Nitro members will be able to access these sounds in any server on Discord.")
		})
		gap(40)
		if len(a.expr) == 0 {
			center := func(w layout.Widget) layout.Widget {
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Center.Layout(gtx, w)
				}
			}
			add(center(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 20, mutedColor, font.Bold, 1, "No Sounds")
			}))
			gap(8)
			add(center(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, mutedColor, font.Normal, 1, "Get the party started by uploading a sound")
			}))
			gap(24)
			add(center(button("Upload Sound")))
			return
		}
		add(button("Upload Sound"))
		gap(16)
		for _, e := range a.expr {
			row := a.part("expr/row/" + e.ID)
			add(func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, textColor, font.Medium, 1, e.Name) }),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return user(gtx, e) }),
							layout.Rigid(remove(e, row.Hovered)),
						)
					})
				})
			})
		}
	}
}

var _ = widget.Clickable{}

func (a *App) tableRow(gtx layout.Context, top, bottom bool, w layout.Widget) layout.Dimensions {
	return background(gtx, menuEdge, 0, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		in := layout.Inset{Left: 1, Right: 1}
		if top {
			in.Top = 1
		}
		if bottom {
			in.Bottom = 1
		}
		return in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, rgb(0x222226), 0, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return w(gtx)
			})
		})
	})
}

func (a *App) rowButton(gtx layout.Context, click *widget.Clickable, name, tip string, danger bool) layout.Dimensions {
	size := image.Pt(gtx.Dp(32), gtx.Dp(32))
	dims := clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
		bg, ic := rgb(0x2e2e33), textColor
		if click.Hovered() {
			bg = rgb(0x3a3a40)
			if danger {
				ic = alertColor
			}
		}
		fill(gtx, bg, size, 6)
		defer op.Offset(image.Pt(gtx.Dp(8), gtx.Dp(8))).Push(gtx.Ops).Pop()
		glyph(gtx, name, 16, ic)
		return layout.Dimensions{Size: size}
	})
	a.tip(gtx, click, size, tip, true)
	return dims
}

func (a *App) expressionTable(gtx layout.Context, guild discord.GuildID, list []client.Expression, add func(layout.Widget), user func(layout.Context, client.Expression) layout.Dimensions) {
	c := a.client
	add(func(gtx layout.Context) layout.Dimensions {
		return a.tableRow(gtx, true, len(list) == 0, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, rgb(0x242429), 0, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Top: 10, Bottom: 10, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Dp(50)
							return a.label(gtx, 14, brightColor, font.Bold, 1, "Image")
						}),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, brightColor, font.Bold, 1, "Name") }),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, brightColor, font.Bold, 1, "Uploaded By")
						}),
					)
				})
			})
		})
	})
	for i, e := range list {
		row, edit, del := a.part("expr/row/"+e.ID), a.part("expr/edit/"+e.ID), a.part("expr/del/"+e.ID)
		if edit.Clicked(gtx) {
			a.openEditEmoji(guild, e)
		}
		if del.Clicked(gtx) {
			id := e.ID
			a.async(func() error {
				err := c.DeleteExpression(guild, "Emoji", id)
				a.post(a.loadExpressions)
				return err
			})
		}
		last := i == len(list)-1
		add(func(gtx layout.Context) layout.Dimensions {
			return a.tableRow(gtx, false, last, func(gtx layout.Context) layout.Dimensions {
				return row.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					hover := row.Hovered() || edit.Hovered() || del.Hovered()
					bg := color.NRGBA{}
					if hover {
						bg = rgb(0x2b2b30)
					}
					return background(gtx, bg, 0, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Inset{Top: 16, Bottom: 16, Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Inset{Right: 18}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, e.Image, "", 32, 4) })
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 14, textColor, font.Normal, 1, ":"+e.Name+":")
										}),
										layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return user(gtx, e) }),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											if !hover {
												return layout.Dimensions{Size: image.Pt(gtx.Dp(72), gtx.Dp(32))}
											}
											return layout.Flex{}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return a.rowButton(gtx, edit, "PencilIcon", "Edit Emoji", false)
												}),
												layout.Rigid(layout.Spacer{Width: 8}.Layout),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return a.rowButton(gtx, del, "TrashIcon", "Delete Emoji", true)
												}),
											)
										}),
									)
								})
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if last {
									return layout.Dimensions{}
								}
								return layout.Inset{Left: 16, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									s := image.Pt(gtx.Constraints.Max.X, 1)
									fill(gtx, menuEdge, s, 0)
									return layout.Dimensions{Size: s}
								})
							}),
						)
					})
				})
			})
		})
	}
}
