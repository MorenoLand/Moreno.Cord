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
	"gioui.org/op/clip"
	"github.com/diamondburned/arikawa/v3/discord"
)

type safetyNotice struct {
	icon, header, body, theme, link string
	ctas                            []string
	stamp                           float64
}

func safetyFields(e discord.Embed) map[string]string {
	out := map[string]string{}
	for _, f := range e.Fields {
		out[f.Name] = f.Value
	}
	return out
}

func parseSafety(e discord.Embed) (safetyNotice, bool) {
	f := safetyFields(e)
	switch string(e.Type) {
	case "safety_policy_notice":
		stamp, err := strconv.ParseFloat(f["incident_time"], 64)
		if f["classification_id"] == "" || err != nil {
			return safetyNotice{}, false
		}
		return safetyNotice{icon: "danger", header: "You broke Discord's community guidelines", body: "We've taken action that affects your account.", stamp: stamp}, true
	case "safety_system_notification":
		stamp, _ := strconv.ParseFloat(f["timestamp"], 64)
		n := safetyNotice{icon: f["icon_type"], header: f["header"], body: f["body"], theme: f["theme"], link: f["learn_more_link"], stamp: stamp}
		for _, c := range strings.Split(f["ctas"], ",") {
			if c != "" {
				n.ctas = append(n.ctas, c)
			}
		}
		return n, true
	}
	return safetyNotice{}, false
}

func daysAgo(stamp float64) string {
	switch days := int(time.Since(time.Unix(int64(stamp), 0)).Hours() / 24); days {
	case 0:
		return "Today"
	case 1:
		return "Yesterday"
	default:
		return strconv.Itoa(days) + " days ago"
	}
}

func (a *App) safetyCard(gtx layout.Context, n safetyNotice) layout.Dimensions {
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(432))
	gtx.Constraints.Min = image.Point{X: gtx.Constraints.Max.X}
	link := a.part("safety/" + n.link)
	if link.Clicked(gtx) && n.link != "" {
		a.follow(n.link)
	}
	hasLink := n.link != "" && slices.Contains(n.ctas, "learn_more_link")
	record := op.Record(gtx.Ops)
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								switch n.icon {
								case "danger":
									return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "WarningIcon", 20, rgb(0xf87e7a)) })
								case "default":
									return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "AnnouncementsIcon", 20, linkColor) })
								}
								return layout.Dimensions{}
							}),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, brightColor, font.SemiBold, 2, n.header) }),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, mutedColor, font.Medium, 1, daysAgo(n.stamp)) })
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, mutedColor, font.Normal, 0, n.body) })
					}),
				)
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if !hasLink {
				return layout.Dimensions{}
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			bg := rgb(0x2c2c31)
			if n.theme == "danger" {
				bg = rgb(0x3a1d22)
			}
			return background(gtx, bg, 0, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Inset{Left: 16, Right: 16, Top: 10, Bottom: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, link, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, linkColor, font.SemiBold, 1, "Learn More") })
				})
			})
		}),
	)
	call := record.Stop()
	fill(gtx, rgb(0x242429), dims.Size, gtx.Dp(8))
	defer clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	outline(gtx, image.Rectangle{Max: dims.Size}, gtx.Dp(8))
	return dims
}
