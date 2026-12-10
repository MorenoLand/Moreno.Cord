package ui

import (
	"fmt"
	"image"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type slash struct {
	commands       []client.Command
	commandChannel discord.ChannelID
	command        *client.Command
	commandList    widget.List
	commandClicks  map[string]*widget.Clickable
}

func (a *App) typedCommand() bool {
	return a.command != nil && strings.HasPrefix(a.composer.Text()+" ", "/"+a.command.Name+" ")
}

func (a *App) matches() (found []client.Command) {
	text := a.composer.Text()
	if !strings.HasPrefix(text, "/") || strings.Contains(text, "\n") || a.typedCommand() {
		return nil
	}
	if a.commandChannel != a.channel {
		a.commandChannel, a.commands = a.channel, nil
		c, channel, guild := a.client, a.channel, a.guild
		go func() {
			list := c.Commands(channel, guild)
			a.post(func() {
				if channel == a.commandChannel {
					a.commands = list
				}
			})
		}()
	}
	query := strings.ToLower(text[1:])
	for _, cmd := range a.commands {
		if strings.HasPrefix(cmd.Name, query) {
			found = append(found, cmd)
		}
	}
	return found
}

func (a *App) chooseCommand(cmd client.Command) {
	a.command, a.focus = &cmd, true
	a.composer.SetText("/" + cmd.Name + " ")
	end := a.composer.Len()
	a.composer.SetCaret(end, end)
}

func (a *App) runCommand() bool {
	if found := a.matches(); len(found) > 0 {
		a.chooseCommand(found[0])
		return true
	}
	if !a.typedCommand() {
		return false
	}
	c, cmd, channel, guild := a.client, *a.command, a.channel, a.guild
	input := strings.TrimPrefix(a.composer.Text(), "/"+cmd.Name)
	a.composer.SetText("")
	a.command, a.chatError = nil, ""
	a.async(func() error { return c.RunCommand(cmd, channel, guild, input) })
	return true
}

func (a *App) commandView(gtx layout.Context) layout.Dimensions {
	found := a.matches()
	hint := a.typedCommand() && len(a.command.Options) > 0
	if len(found) == 0 && !hint {
		return layout.Dimensions{}
	}
	if a.commandClicks == nil {
		a.commandClicks = map[string]*widget.Clickable{}
	}
	a.commandList.Axis = layout.Vertical
	width := gtx.Constraints.Max.X
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Dp(360))}
	record := op.Record(gtx.Ops)
	dims := background(local, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if hint {
				var options []string
				for _, o := range a.command.Options {
					text := o.Name + ": " + o.Info
					if o.Required {
						text += " (required)"
					}
					options = append(options, text)
				}
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 13, mutedColor, font.Normal, 12, strings.Join(options, "\n"))
				})}
				for _, o := range a.command.Options {
					if strings.Contains(a.composer.Text(), " "+o.Name+":") {
						continue
					}
					for _, choice := range o.Choices[:min(len(o.Choices), 8)] {
						click := a.part("choice/" + o.Name + "/" + choice.Name)
						if click.Clicked(gtx) {
							a.composer.SetText(strings.TrimRight(a.composer.Text(), " ") + " " + o.Name + ":" + fmt.Sprint(choice.Value) + " ")
							a.composer.SetCaret(a.composer.Len(), a.composer.Len())
							a.focus = true
							gtx.Execute(op.InvalidateCmd{})
						}
						parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, textColor, font.Normal, 1, o.Name+": "+choice.Name)
							})
						}))
					}
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
			}
			return material.List(a.theme, &a.commandList).Layout(gtx, len(found), func(gtx layout.Context, i int) layout.Dimensions {
				cmd := found[i]
				key := cmd.App + "/" + cmd.Name
				if a.commandClicks[key] == nil {
					a.commandClicks[key] = new(widget.Clickable)
				}
				if a.commandClicks[key].Clicked(gtx) {
					a.chooseCommand(cmd)
					gtx.Execute(op.InvalidateCmd{})
				}
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return a.row(gtx, a.commandClicks[key], false, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, cmd.Icon, cmd.App, 32, 16) }),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.twoLines(gtx, "/"+cmd.Name, cmd.Info, brightColor)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 12, mutedColor, font.Normal, 1, cmd.App)
						}),
					)
				})
			})
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(0, -dims.Size.Y-gtx.Dp(8))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
	return layout.Dimensions{Size: image.Pt(width, 0)}
}
