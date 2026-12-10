package ui

import (
	"image"
	"strconv"
	"time"

	"gioui.org/font"
	"gioui.org/layout"

	"morenocord/client"
)

type activityFeed struct {
	feed     []client.FeedEntry
	feedAt   time.Time
	feedMore bool
}

func (a *App) feedView(gtx layout.Context) layout.Dimensions {
	if !a.guild.IsValid() {
		return layout.Dimensions{}
	}
	if time.Since(a.feedAt) > 5*time.Minute {
		a.feedAt = gtx.Now
		c := a.client
		a.async(func() error {
			list, err := c.Feed()
			a.post(func() {
				if err == nil {
					a.feed = list
				}
			})
			return nil
		})
	}
	var shown []client.FeedEntry
	for _, e := range a.feed {
		if _, err := a.client.Cabinet.Member(a.guild, e.Author); err == nil {
			shown = append(shown, e)
		}
	}
	if len(shown) == 0 {
		return layout.Dimensions{}
	}
	more := a.part("feed/more")
	if more.Clicked(gtx) {
		a.feedMore = !a.feedMore
	}
	parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return clickable(gtx, more, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 16, Left: 12, Right: 12, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 12, mutedColor, font.Bold, 1, "Activity — "+strconv.Itoa(len(shown)))
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 12, mutedColor, font.Bold, 1, "›")
					}),
				)
			})
		})
	})}
	count := 3
	if a.feedMore {
		count = len(shown)
	}
	for _, e := range shown[:min(count, len(shown))] {
		user := a.client.User(e.Author)
		name := a.client.Name(user)
		click := a.part("feed/" + e.Author.String() + e.Title)
		if click.Clicked(gtx) {
			a.post(func() { a.showProfile(e.Author) })
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 8, Right: 8, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
					return framed(gtx, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
						return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
												layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, client.AvatarURL(user), name, 16, 8) }),
												layout.Rigid(layout.Spacer{Width: 6}.Layout),
												layout.Rigid(func(gtx layout.Context) layout.Dimensions {
													return a.userName(gtx, e.Author, name, 14, mutedColor, true, false)
												}),
											)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 14, brightColor, font.Medium, 1, e.Title)
										}),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											return a.label(gtx, 12, mutedColor, font.Normal, 1, e.Detail)
										}),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, e.Image, "", 48, 6) }),
							)
						})
					})
				})
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}
