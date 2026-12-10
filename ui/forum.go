package ui

import (
	"image"
	"slices"
	"strconv"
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

func (a *App) loadPosts() {
	c, id, session, byCreate := a.client, a.channel, a.session, a.byCreate
	a.async(func() error {
		posts, tags, err := c.Posts(id, byCreate)
		canSend := c.CanSend(id)
		a.post(func() {
			if session == a.session && id == a.channel {
				a.posts, a.tags, a.canSend = posts, tags, canSend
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
	bg := activeColor
	if selected {
		bg = accentColor
	}
	draw := func(gtx layout.Context) layout.Dimensions {
		return background(gtx, bg, 12, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4, Bottom: 4, Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, textColor, font.Medium, 1, text) })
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
			c, id := a.client, a.channel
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
		if strings.Contains(strings.ToLower(p.Name+" "+p.Preview), query) && (a.tagFilter == 0 || slices.ContainsFunc(p.Tags, func(t client.Tag) bool { return t.ID == a.tagFilter })) {
			shown = append(shown, p)
		}
	}
	rows := []layout.Widget{
		func(gtx layout.Context) layout.Dimensions {
			hint := "Search or create a post…"
			if a.composingPost {
				hint = "Post title"
			}
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.field(gtx, material.Editor(a.theme, &a.postTitle, hint))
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
	rows = append(rows, func(gtx layout.Context) layout.Dimensions {
		sort := "↕ Recent Activity"
		if a.byCreate {
			sort = "↕ Date Posted"
		}
		chips := []layout.Widget{func(gtx layout.Context) layout.Dimensions { return a.chip(gtx, &a.postSort, sort, false) }}
		for _, t := range a.tags {
			click := a.part("tag/" + t.ID.String())
			if click.Clicked(gtx) {
				if a.tagFilter == t.ID {
					a.tagFilter = 0
				} else {
					a.tagFilter = t.ID
				}
				gtx.Execute(op.InvalidateCmd{})
			}
			chips = append(chips, func(gtx layout.Context) layout.Dimensions {
				return a.chip(gtx, click, strings.TrimSpace(t.Emoji+" "+t.Name), a.tagFilter == t.ID)
			})
		}
		return layout.Inset{Top: 12, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return wrapWidgets(gtx, chips) })
	}, func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 13, alertColor, font.Normal, 2, a.chatError)
	})
	older := false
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
	return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return material.List(a.theme, &a.postList).Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
	})
}

func (a *App) postRow(gtx layout.Context, p client.Post) layout.Dimensions {
	c := click(a.postClicks, p.ID)
	if c.Clicked(gtx) {
		a.post(func() { a.openChannel(p.ID) })
	}
	bg := sideColor
	if c.Hovered() {
		bg = hoverColor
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
		add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 18, brightColor, font.Bold, 2, p.Name) })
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
			line := "💬 " + strconv.Itoa(p.Count) + "  ·  " + age(discord.Snowflake(p.ID).Time())
			if p.Reaction != "" {
				line = p.Reaction + " " + strconv.Itoa(p.Reactions) + "   " + line
			}
			return a.label(gtx, 12, mutedColor, font.Medium, 1, line)
		})
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	}
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			return background(gtx, bg, 10, func(gtx layout.Context) layout.Dimensions {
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
}
