package ui

import (
	"image"
	"io"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/clipboard"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) loadPosts() {
	c, id, session, byCreate := a.client, a.forumID, a.session, a.byCreate
	a.async(func() error {
		posts, tags, err := c.Posts(id, byCreate)
		canSend := c.CanSend(id)
		a.post(func() {
			if session == a.session && id == a.forumID {
				a.refresh()
				if a.posts, a.tags = posts, tags; a.forum {
					a.canSend = canSend
				}
			}
		})
		return err
	})
}

func age(t time.Time) string {
	d := time.Since(t)
	switch {
	case d >= 24*time.Hour:
		return strconv.Itoa(int(d.Hours()/24)) + "d ago"
	case d >= time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h ago"
	}
	return strconv.Itoa(max(int(d.Minutes()), 1)) + "m ago"
}

func (a *App) chip(gtx layout.Context, c *widget.Clickable, text string, selected bool) layout.Dimensions {
	bg := rgb(0x313236)
	if c != nil {
		bg = rgb(0x3e3f44)
	}
	if selected {
		bg = accentColor
	}
	draw := func(gtx layout.Context) layout.Dimensions {
		return background(gtx, bg, 8, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4, Bottom: 4, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Medium, 1, text) })
		})
	}
	return layout.Inset{Right: 8, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		if c == nil {
			return draw(gtx)
		}
		return clickable(gtx, c, draw)
	})
}

func (a *App) forumView(gtx layout.Context) layout.Dimensions {
	if a.postNew.Clicked(gtx) && a.canSend {
		a.composingPost = !a.composingPost
		a.postTitle.SetText(a.postTitle.Text())
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.postSort.Clicked(gtx) {
		a.byCreate = !a.byCreate
		a.post(a.loadPosts)
	}
	if a.postClick.Clicked(gtx) && a.canSend {
		title, body := strings.TrimSpace(a.postTitle.Text()), strings.TrimSpace(a.postBody.Text())
		if title != "" && body != "" {
			c, id := a.client, a.forumID
			a.postTitle.SetText("")
			a.postBody.SetText("")
			a.composingPost = false
			a.post(func() { a.enter(func() (discordChannel, error) { return c.NewPost(id, title, body) }) })
		}
	}
	query := ""
	if !a.composingPost {
		query = strings.ToLower(a.postTitle.Text())
	}
	var shown []client.Post
	for _, p := range a.posts {
		tagged := len(a.tagFilters) == 0
		if !tagged {
			found := 0
			for _, t := range p.Tags {
				if a.tagFilters[t.ID] {
					found++
				}
			}
			if a.matchAll {
				tagged = found == len(a.tagFilters)
			} else {
				tagged = found > 0
			}
		}
		if strings.Contains(strings.ToLower(p.Name+" "+p.Preview), query) && tagged {
			shown = append(shown, p)
		}
	}
	rows := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			hint := "Search or create a post..."
			if a.composingPost {
				hint = "Post title"
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return framed(gtx, rgb(0x37383f), rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 14, Right: 10, Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "MagnifyingGlassIcon", 22, mutedColor) }),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							editor := material.Editor(a.theme, &a.postTitle, hint)
							editor.HintColor, editor.TextSize = mutedColor, 16
							return editor.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							label := "New Post"
							if a.composingPost {
								label = "Cancel"
							}
							gtx.Constraints.Min.X = 0
							return a.button(gtx, &a.postNew, label)
						}),
					)
				})
			})
		},
	}
	if a.composingPost {
		rows = append(rows,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.postBody, "Post message"))
				})
			},
			func(gtx layout.Context) layout.Dimensions { return a.button(gtx, &a.postClick, "Post") },
		)
	}
	rows = append(rows, a.forumFilters, func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, alertColor, font.Normal, 2, a.chatError)
	})
	older := false
	if a.gallery {
		columns := max((gtx.Constraints.Max.X-gtx.Dp(32))/gtx.Dp(250), 1)
		for i := 0; i < len(shown); i += columns {
			chunk := shown[i:min(i+columns, len(shown))]
			rows = append(rows, func(gtx layout.Context) layout.Dimensions {
				var line []layout.FlexChild
				for _, p := range chunk {
					p := p
					line = append(line, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.postCard(gtx, p) }))
				}
				for len(line) < columns {
					line = append(line, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }))
				}
				return layout.Flex{}.Layout(gtx, line...)
			})
		}
	} else {
		for _, p := range shown {
			if p.Old && !older {
				older = true
				rows = append(rows, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, mutedColor, font.Medium, 1, "Older Posts")
					})
				})
			}
			rows = append(rows, func(gtx layout.Context) layout.Dimensions { return a.postRow(gtx, p) })
		}
	}
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.theme, &a.postList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
	})
}

func (a *App) forumFilters(gtx layout.Context) layout.Dimensions {
	all := a.part("tags/all")
	if a.postSort.Clicked(gtx) {
		a.sortOpen = !a.sortOpen
		gtx.Execute(op.InvalidateCmd{})
	}
	if all.Clicked(gtx) {
		a.allTags = !a.allTags
		gtx.Execute(op.InvalidateCmd{})
	}
	header := func(text string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 4, Right: 8, Top: 8, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, mutedColor, font.Bold, 1, text)
			})
		}
	}
	toggle := func(key, label string, on bool, run func()) layout.Widget {
		click := a.part("sort/" + key)
		if click.Clicked(gtx) {
			run()
			a.sortOpen = false
			gtx.Execute(op.InvalidateCmd{})
		}
		return func(gtx layout.Context) layout.Dimensions { return a.chip(gtx, click, label, on) }
	}
	chips := []layout.Widget{func(gtx layout.Context) layout.Dimensions {
		return a.chip(gtx, &a.postSort, "Sort & View ▾", a.sortOpen)
	}}
	if a.sortOpen {
		chips = append(chips,
			header("Sort By"),
			toggle("recent", "Recently Active", !a.byCreate, func() { a.byCreate = false; a.post(a.loadPosts) }),
			toggle("posted", "Date Posted", a.byCreate, func() { a.byCreate = true; a.post(a.loadPosts) }),
			header("View as"),
			toggle("list", "List", !a.gallery, func() { a.gallery = false }),
			toggle("gallery", "Gallery", a.gallery, func() { a.gallery = true }),
		)
		if len(a.tags) > 0 {
			chips = append(chips,
				header("Tag Matching"),
				toggle("some", "Match Some", !a.matchAll, func() { a.matchAll = false }),
				toggle("allmatch", "Match All", a.matchAll, func() { a.matchAll = true }),
			)
		}
		reset := a.part("sort/reset")
		if reset.Clicked(gtx) {
			a.byCreate, a.gallery, a.matchAll, a.allTags, a.sortOpen = false, false, false, false, false
			a.tagFilters = nil
			a.post(a.loadPosts)
			gtx.Execute(op.InvalidateCmd{})
		}
		chips = append(chips, func(gtx layout.Context) layout.Dimensions { return a.chip(gtx, reset, "Reset to default", false) })
	}
	var tags []layout.Widget
	width := gtx.Dp(190)
	for _, t := range a.tags {
		click := a.part("tag/" + t.ID.String())
		if click.Clicked(gtx) {
			if a.tagFilters == nil {
				a.tagFilters = map[discord.TagID]bool{}
			}
			if a.tagFilters[t.ID] {
				delete(a.tagFilters, t.ID)
			} else {
				a.tagFilters[t.ID] = true
			}
			gtx.Execute(op.InvalidateCmd{})
		}
		width += gtx.Dp(unit.Dp(36 + 7*len([]rune(t.Name))))
		if a.allTags || width < gtx.Constraints.Max.X || a.tagFilters[t.ID] {
			tags = append(tags, func(gtx layout.Context) layout.Dimensions {
				return a.chip(gtx, click, strings.TrimSpace(t.Emoji+" "+t.Name), a.tagFilters[t.ID])
			})
		}
	}
	if len(a.tags) > 0 {
		tags = append(tags, func(gtx layout.Context) layout.Dimensions { return a.chip(gtx, all, "All ▾", a.allTags) })
	}
	return layout.Inset{Top: 12, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return wrapWidgets(gtx, append(chips, tags...)) })
}

func (a *App) postRow(gtx layout.Context, p client.Post) layout.Dimensions {
	c := click(a.postClicks, p.ID)
	react := a.part("post/react/" + p.ID.String())
	reacting := react.Clicked(gtx)
	if reacting {
		a.reactPost(p)
		gtx.Execute(op.InvalidateCmd{})
	}
	if c.Clicked(gtx) && !reacting {
		p.Unread = false
		a.post(func() { a.openChannel(p.ID) })
	}
	bg, edge, title := rgb(0x222327), rgb(0x37383f), mutedColor
	if p.Unread {
		title = brightColor
	}
	if c.Hovered() || p.ID == a.channel {
		bg, edge = rgb(0x2a2b30), rgb(0x50515a)
	}
	body := func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		add := func(w layout.Widget) {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return layout.Inset{Bottom: 4}.Layout(gtx, w) }))
		}
		if len(p.Tags) > 0 {
			add(func(gtx layout.Context) layout.Dimensions {
				var chips []layout.Widget
				for _, t := range p.Tags {
					chips = append(chips, func(gtx layout.Context) layout.Dimensions {
						return a.chip(gtx, nil, strings.TrimSpace(t.Emoji+" "+t.Name), false)
					})
				}
				return wrapWidgets(gtx, chips)
			})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 17, title, font.SemiBold, 2, p.Name) }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !p.Unread {
						return layout.Dimensions{}
					}
					return background(gtx, accentColor, 8, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 6, Right: 6, Top: 1, Bottom: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 11, brightColor, font.Bold, 1, "NEW")
						})
					})
				}),
			)
		})
		if p.Author != "" {
			add(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.userName(gtx, p.AuthorID, p.Author+":", 14, brightColor, true, true)
					}),
					layout.Rigid(layout.Spacer{Width: 5}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Normal, 1, p.Preview)
					}),
				)
			})
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, react, func(gtx layout.Context) layout.Dimensions { return a.postReaction(gtx, p) })
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChatIcon", 15, textColor) }),
				layout.Rigid(layout.Spacer{Width: 5}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, textColor, font.Medium, 1, strconv.Itoa(p.Count))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, mutedColor, font.Normal, 1, "  ·  "+age(discord.Snowflake(p.ID).Time()))
				}),
			)
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	}
	open := target{channel: p.ID, name: p.Name, thread: true, post: true}
	return a.secondary(gtx, a.part("post/menu/"+p.ID.String()), open, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, edge, 16, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, bg, 15, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.UniformInset(14).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{}.Layout(gtx,
									layout.Flexed(1, body),
									layout.Rigid(func(gtx layout.Context) layout.Dimensions {
										if p.Image == "" {
											return layout.Dimensions{}
										}
										return layout.Inset{Left: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, p.Image, "", 72, 8) })
									}),
								)
							})
						})
					})
				})
			})
		})
	})
}

func (a *App) postCard(gtx layout.Context, p client.Post) layout.Dimensions {
	c := click(a.postClicks, p.ID)
	if c.Clicked(gtx) {
		p.Unread = false
		a.post(func() { a.openChannel(p.ID) })
	}
	bg, edge, title := rgb(0x222327), rgb(0x37383f), mutedColor
	if p.Unread {
		title = brightColor
	}
	if c.Hovered() || p.ID == a.channel {
		bg, edge = rgb(0x2a2b30), rgb(0x50515a)
	}
	body := func(gtx layout.Context) layout.Dimensions {
		var parts []layout.FlexChild
		if p.Image != "" {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, p.Image, "", 96, 8) })
			}))
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 15, title, font.SemiBold, 2, p.Name)
		}))
		if len(p.Tags) > 0 {
			parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var chips []layout.Widget
				for _, t := range p.Tags {
					chips = append(chips, func(gtx layout.Context) layout.Dimensions {
						return a.chip(gtx, nil, strings.TrimSpace(t.Emoji+" "+t.Name), false)
					})
				}
				return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return wrapWidgets(gtx, chips) })
			}))
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			count := layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChatIcon", 14, mutedColor) }),
				layout.Rigid(layout.Spacer{Width: 5}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, mutedColor, font.Medium, 1, strconv.Itoa(p.Count))
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 12, mutedColor, font.Normal, 1, age(discord.Snowflake(p.ID).Time()))
				}),
			)
			return layout.Inset{Top: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return count })
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	}
	open := target{channel: p.ID, name: p.Name, thread: true, post: true}
	return a.secondary(gtx, a.part("post/menu/"+p.ID.String()), open, func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Right: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, edge, 16, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return background(gtx, bg, 15, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.UniformInset(12).Layout(gtx, body)
						})
					})
				})
			})
		})
	})
}

func (a *App) threadSide(gtx layout.Context, hint string) layout.Dimensions {
	closing := a.part("thread/close")
	if closing.Clicked(gtx) {
		parent := a.split
		a.post(func() { a.openChannel(parent) })
	}
	full := gtx.Constraints.Max.X
	width := full * 45 / 100
	if a.prefs.ThreadWidth > 0 {
		width = gtx.Dp(unit.Dp(a.prefs.ThreadWidth))
	}
	for {
		e, ok := a.threadDrag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		switch e.Kind {
		case pointer.Press:
			a.threadAnchor = e.Position.X
		case pointer.Drag:
			a.prefs.ThreadWidth = int(float32(width-int(e.Position.X-a.threadAnchor)) / gtx.Metric.PxPerDp)
			gtx.Execute(op.InvalidateCmd{})
		case pointer.Release, pointer.Cancel:
			a.prefs.save()
		}
	}
	width = min(max(width, gtx.Dp(320)), max(full-gtx.Dp(360), gtx.Dp(320)))
	defer func() {
		defer clip.Rect{Max: image.Pt(gtx.Dp(8), gtx.Constraints.Max.Y)}.Push(gtx.Ops).Pop()
		defer pointer.PassOp{}.Push(gtx.Ops).Pop()
		pointer.CursorColResize.Add(gtx.Ops)
		a.threadDrag.Add(gtx.Ops)
	}()
	gtx.Constraints = layout.Exact(image.Pt(width, gtx.Constraints.Max.Y))
	fill(gtx, chatColor, gtx.Constraints.Max, 0)
	fill(gtx, dividerColor, image.Pt(1, gtx.Constraints.Max.Y), 0)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 16, Right: 8, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				more := a.part("thread/more")
				if more.Clicked(gtx) {
					a.menu, a.menuAt = &target{channel: a.channel, name: a.channelName, thread: true, post: true, more: true}, a.mouse
					gtx.Execute(op.InvalidateCmd{})
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, brightColor, font.Bold, 1, a.channelName)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.glyphButton(gtx, more, "MoreHorizontalIcon", "More", false)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.glyphButton(gtx, closing, "XSmallIcon", "Close", false)
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, dividerColor, size, 0)
			return layout.Dimensions{Size: size}
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.timeline(gtx, hint) }),
	)
}

func (a *App) reactPost(p client.Post) {
	if p.Emoji == "" {
		a.openReactor(a.wrap(discord.Message{ID: discord.MessageID(p.ID), ChannelID: p.ID}))
		return
	}
	c, id := a.client, p.ID
	for i := range a.posts {
		if post := &a.posts[i]; post.ID == id {
			if post.Mine = !post.Mine; post.Mine {
				post.Reactions++
			} else {
				post.Reactions--
			}
		}
	}
	a.async(func() error { return c.ToggleReaction(id, discord.MessageID(id), p.Emoji, p.Mine) })
}

func (a *App) postReaction(gtx layout.Context, p client.Post) layout.Dimensions {
	edge := activeColor
	if p.Mine {
		edge = accentColor
	}
	gtx.Constraints.Min = image.Point{}
	return background(gtx, edge, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, activeColor, 7, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 7, Right: 7, Top: 3, Bottom: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					if p.Reaction == "" {
						return glyph(gtx, "ReactionIcon", 16, textColor)
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.reactionIcon(gtx, reactionPick{api: discord.APIEmoji(p.Reaction), image: p.EmojiImage}, 16)
						}),
						layout.Rigid(layout.Spacer{Width: 5}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if p.Reactions == 0 {
								return layout.Dimensions{}
							}
							return a.label(gtx, 12, textColor, font.Medium, 1, strconv.Itoa(p.Reactions))
						}),
					)
				})
			})
		})
	})
}

func (a *App) postHeader(gtx layout.Context) layout.Dimensions {
	var post client.Post
	for _, p := range a.posts {
		if p.ID == a.channel {
			post = p
		}
	}
	return layout.Inset{Left: 16, Right: 16, Top: 16, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChatIcon", 40, mutedColor) }),
			layout.Rigid(layout.Spacer{Height: 12}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 24, brightColor, font.Bold, 3, a.channelName)
			}),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				var chips []layout.Widget
				for _, t := range post.Tags {
					chips = append(chips, func(gtx layout.Context) layout.Dimensions {
						return a.chip(gtx, nil, strings.TrimSpace(t.Emoji+" "+t.Name), false)
					})
				}
				return wrapWidgets(gtx, chips)
			}),
		)
	})
}

func (a *App) postActions(gtx layout.Context) layout.Dimensions {
	id, c := a.channel, a.client
	react, follow, link := a.part("thread/react"), a.part("thread/follow"), a.part("thread/link")
	if react.Clicked(gtx) {
		a.openReactor(a.wrap(discord.Message{ID: discord.MessageID(id), ChannelID: id}))
		gtx.Execute(op.InvalidateCmd{})
	}
	following := c.Joined(id)
	if follow.Clicked(gtx) {
		a.async(func() error {
			err := c.JoinThread(id, !following)
			a.post(a.refresh)
			return err
		})
	}
	if link.Clicked(gtx) {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader("https://discord.com/channels/" + a.guild.String() + "/" + id.String()))})
	}
	text := "Follow"
	if following {
		text = "Following"
	}
	pill := func(click *widget.Clickable, icon, label string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 10, Right: 10, Top: 7, Bottom: 7}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, icon, 18, textColor) })}
							if label != "" {
								parts = append(parts, layout.Rigid(layout.Spacer{Width: 6}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return a.label(gtx, 14, textColor, font.Medium, 1, label)
								}))
							}
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
						})
					})
				})
			})
		})
	}
	var post client.Post
	for _, p := range a.posts {
		if p.ID == id {
			post = p
		}
	}
	first := a.part("thread/default")
	if post.Emoji != "" && first.Clicked(gtx) {
		a.reactPost(post)
		gtx.Execute(op.InvalidateCmd{})
	}
	return layout.Inset{Left: 16, Right: 8, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if post.Emoji == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, first, func(gtx layout.Context) layout.Dimensions { return a.defaultReaction(gtx, post) })
				})
			}),
			pill(react, "ReactionIcon", "React to Post"),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
			}),
			pill(follow, "BellIcon", text), pill(link, "LinkIcon", ""))
	})
}

func (a *App) startConversation(gtx layout.Context) layout.Dimensions {
	ch, err := a.client.Cabinet.Channel(a.channel)
	me, meErr := a.client.Cabinet.Me()
	if len(a.messages) != 1 || a.composer.Len() > 0 || err != nil || meErr != nil || ch.OwnerID == me.ID {
		return layout.Dimensions{}
	}
	return layout.Inset{Left: 16, Right: 16, Top: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return background(gtx, activeColor, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.avatar(gtx, twemoji("\U0001F44B"), "", 32, 0)
					}),
					layout.Rigid(layout.Spacer{Width: 16}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 16, brightColor, font.SemiBold, 1, "Start the conversation!")
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Normal, 2, "Be the first to share what you think!")
							}),
						)
					}),
				)
			})
		})
	})
}

func (a *App) defaultReaction(gtx layout.Context, p client.Post) layout.Dimensions {
	edge := activeColor
	if p.Mine {
		edge = accentColor
	}
	gtx.Constraints.Min = image.Pt(gtx.Dp(32), gtx.Dp(32))
	return background(gtx, edge, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(1).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, activeColor, 7, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Pt(gtx.Dp(30), gtx.Dp(30))
				gtx.Constraints.Max.Y = gtx.Constraints.Min.Y
				if p.Reactions == 0 {
					gtx.Constraints.Max.X = gtx.Constraints.Min.X
				}
				return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					pad := unit.Dp(0)
					if p.Reactions > 0 {
						pad = 7
					}
					return layout.Inset{Left: pad, Right: pad}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.reactionIcon(gtx, reactionPick{api: discord.APIEmoji(p.Reaction), image: p.EmojiImage}, 18)
						})}
						if p.Reactions > 0 {
							parts = append(parts, layout.Rigid(layout.Spacer{Width: 5}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Medium, 1, strconv.Itoa(p.Reactions))
							}))
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
					})
				})
			})
		})
	})
}

func (a *App) retag(thread discord.Channel) {
	for i := range a.posts {
		post := &a.posts[i]
		if post.ID != thread.ID {
			continue
		}
		var tags []client.Tag
		for _, id := range thread.AppliedTags {
			for _, t := range a.tags {
				if t.ID == id {
					tags = append(tags, t)
				}
			}
		}
		post.Tags, post.Name = tags, thread.Name
	}
	if thread.ID == a.channel {
		a.channelName = thread.Name
	}
}
