package ui

import (
	"fmt"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

func (a *App) playingCard(gtx layout.Context, act discord.Activity) layout.Dimensions {
	lines := []string{act.Name, act.Details, act.State}
	if act.Timestamps != nil && act.Timestamps.Start > 0 {
		d := time.Since(time.UnixMilli(int64(act.Timestamps.Start)))
		clock := fmt.Sprintf("%d:%02d elapsed", int(d.Minutes())%60, int(d.Seconds())%60)
		if d >= time.Hour {
			clock = fmt.Sprintf("%d:%s", int(d.Hours()), fmt.Sprintf("%02d:%02d elapsed", int(d.Minutes())%60, int(d.Seconds())%60))
		}
		lines = append(lines, clock)
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	}
	art := client.ActivityImage(act)
	if art == "" {
		art = a.client.AppIcon(act.AppID)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, textColor, font.Medium, 1, "Playing")
		}),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.avatar(gtx, art, act.Name, 60, 8)
				}),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					var parts []layout.FlexChild
					for i, line := range lines {
						if line != "" {
							weight := font.Normal
							if i == 0 {
								weight = font.Bold
							}
							parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, weight, 1, line) }))
						}
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
				}),
			)
		}),
	)
}
