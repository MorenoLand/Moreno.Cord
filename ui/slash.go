package ui

import (
	"fmt"
	"image"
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

type slash struct {
	commands       []client.Command
	commandChannel discord.ChannelID
	command        *client.Command
	commandList    widget.List
	commandApp     string
	autoKey        string
	autoNonce      string
	suggestions    []client.Suggestion
	choiceAt       int
	choiceMoved    bool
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
					if list == nil {
						time.AfterFunc(5*time.Second, func() {
							a.post(func() {
								if channel == a.commandChannel && a.commands == nil {
									a.commandChannel = 0
								}
							})
						})
					}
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
	text := "/" + cmd.Name
	if len(cmd.Options) > 0 && cmd.Options[0].Required {
		text += optionGap + cmd.Options[0].Name + ":" + optionGap
	} else {
		text += " "
	}
	a.composer.SetText(text)
	end := a.composer.Len()
	a.composer.SetCaret(end, end)
}

func (a *App) runCommand() bool {
	if found := a.matches(); len(found) > 0 {
		order := a.pickerOrder(found)
		a.chooseCommand(order[min(a.choiceAt, len(order)-1)])
		a.choiceAt = 0
		return true
	}
	if !a.typedCommand() {
		return false
	}
	c, cmd, channel, guild := a.client, *a.command, a.channel, a.guild
	input := strings.TrimPrefix(a.composer.Text(), "/"+cmd.Name)
	a.composer.SetText("")
	if a.prefs.Used == nil {
		a.prefs.Used = map[string]int{}
	}
	a.prefs.Used[cmd.App+"/"+cmd.Name]++
	a.prefs.save()
	a.command, a.chatError = nil, ""
	a.async(func() error { return c.RunCommand(cmd, channel, guild, input) })
	return true
}

func (a *App) commandView(gtx layout.Context) layout.Dimensions {
	found := a.matches()
	hint := a.typedCommand() && len(a.command.Options) > 0
	if hint {
		a.autocomplete()
	}
	if len(found) == 0 && (!hint || len(a.choiceItems()) == 0 && len(a.missingOptions()) == 0) {
		return layout.Dimensions{}
	}
	a.commandList.Axis = layout.Vertical
	width := gtx.Constraints.Max.X
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Dp(420))}
	record := op.Record(gtx.Ops)
	dims := background(local, sideColor, 8, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			if hint {
				return a.optionHints(gtx)
			}
			return a.commandPicker(gtx, found)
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

func (a *App) autocomplete() {
	if len(a.command.Options) == 0 {
		return
	}
	current, ok := a.currentOption()
	if !ok {
		return
	}
	name, value := current.option.Name, strings.TrimSpace(a.composer.Text()[current.value:current.end])
	auto := false
	for _, o := range a.command.Options {
		auto = auto || o.Name == name && o.Auto
	}
	key := a.command.App + "/" + a.command.Name + "/" + name + "/" + value
	if !auto {
		a.suggestions, a.autoKey = nil, ""
		return
	}
	if key == a.autoKey {
		return
	}
	a.autoKey, a.suggestions = key, nil
	a.autoNonce = strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10)
	c, cmd, channel, guild, nonce := a.client, *a.command, a.channel, a.guild, a.autoNonce
	c.OnSuggestions(func(got string, choices []client.Suggestion) {
		a.post(func() {
			if got == a.autoNonce {
				a.suggestions = choices
			}
		})
	})
	a.async(func() error { return c.Autocomplete(cmd, channel, guild, name, value, nonce) })
}

func (a *App) fillOption(name string, value any) {
	text := a.composer.Text()
	if i := strings.LastIndex(text, " "+name+":"); i >= 0 {
		text = text[:i]
	} else if len(a.command.Options) > 0 && a.command.Options[0].Name == name {
		text = "/" + a.command.Name
	}
	a.composer.SetText(strings.TrimRight(text, " ") + optionGap + name + ":" + optionGap + fmt.Sprint(value) + " ")
	a.composer.SetCaret(a.composer.Len(), a.composer.Len())
	a.focus, a.suggestions = true, nil
}

func (a *App) optionHints(gtx layout.Context) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	var parts []layout.FlexChild
	add := func(id, label, info string, selected bool, run func()) {
		click := a.part("choice/" + id)
		if click.Clicked(gtx) {
			run()
			gtx.Execute(op.InvalidateCmd{})
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, selected, func(gtx layout.Context) layout.Dimensions {
				if info == "" {
					return a.label(gtx, 14, textColor, font.Normal, 1, label)
				}
				return a.twoLines(gtx, label, info, brightColor)
			})
		}))
	}
	if choices := a.choiceItems(); len(choices) > 0 {
		for i, c := range choices {
			add(c.option+"/"+c.label, c.label, "", i == min(a.choiceAt, len(choices)-1), func() { a.fillOption(c.option, c.value) })
		}
	} else {
		missing := a.missingOptions()
		for _, o := range missing[:min(len(missing), 8)] {
			add("option/"+o.Name, o.Name, o.Info, false, func() { a.addOption(o.Name) })
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
}

func (a *App) commandPicker(gtx layout.Context, found []client.Command) layout.Dimensions {
	var apps []client.Command
	groups := map[string][]client.Command{}
	for _, cmd := range found {
		if groups[cmd.App] == nil {
			apps = append(apps, cmd)
		}
		groups[cmd.App] = append(groups[cmd.App], cmd)
	}
	frequent := a.frequentCommands(found)
	order := a.pickerOrder(found)
	selected := order[min(a.choiceAt, len(order)-1)]
	index, chosen := 0, min(a.choiceAt, len(order)-1)
	var rows []layout.Widget
	starts := map[string]int{}
	section := func(key, title, icon string, list []client.Command) {
		if len(list) == 0 {
			return
		}
		starts[key] = len(rows)
		rows = append(rows, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8, Bottom: 4, Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if key == "" {
							return glyph(gtx, "ClockIcon", 16, mutedColor)
						}
						return a.avatar(gtx, icon, title, 16, 8)
					}),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, textColor, font.Medium, 1, title) }),
				)
			})
		})
		for _, cmd := range list {
			on := index == chosen && cmd.Name == selected.Name
			if on && a.choiceMoved {
				a.choiceMoved = false
				if first := a.commandList.Position.First; len(rows) <= first || len(rows) >= first+a.commandList.Position.Count-1 {
					a.commandList.Position = layout.Position{First: max(len(rows)-1, 0), BeforeEnd: true}
				}
			}
			index++
			rows = append(rows, func(gtx layout.Context) layout.Dimensions { return a.commandRow(gtx, key, cmd, on) })
		}
	}
	section("", "Frequently Used", "", frequent)
	for _, app := range apps {
		section(app.App, app.App, app.Icon, groups[app.App])
	}
	rail := []layout.FlexChild{}
	jump := func(key string, icon layout.Widget) {
		click := a.part("rail/" + key)
		if click.Clicked(gtx) {
			a.commandList.Position = layout.Position{First: starts[key], BeforeEnd: true}
			gtx.Execute(op.InvalidateCmd{})
		}
		rail = append(rail, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return clickable(gtx, click, icon) })
		}))
	}
	if len(frequent) > 0 {
		jump("", func(gtx layout.Context) layout.Dimensions {
			size := image.Pt(gtx.Dp(32), gtx.Dp(32))
			fill(gtx, activeColor, size, size.X/2)
			defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
			glyph(gtx, "ClockIcon", 20, brightColor)
			return layout.Dimensions{Size: size}
		})
	}
	for _, app := range apps[:min(len(apps), 8)] {
		jump(app.App, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, app.Icon, app.App, 32, 16) })
	}
	height := gtx.Constraints.Max.Y
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, railColor, 8, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = height
					return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rail...)
					})
				})
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = height
			list := material.List(a.theme, &a.commandList)
			list.AnchorStrategy = material.Overlay
			return list.Layout(gtx, len(rows), func(gtx layout.Context, i int) layout.Dimensions { return rows[i](gtx) })
		}),
	)
}

func (a *App) commandRow(gtx layout.Context, section string, cmd client.Command, on bool) layout.Dimensions {
	click := a.part("command/" + section + "/" + cmd.App + "/" + cmd.Name)
	if click.Clicked(gtx) {
		a.chooseCommand(cmd)
		gtx.Execute(op.InvalidateCmd{})
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return a.row(gtx, click, on, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if section != "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, cmd.Icon, cmd.App, 32, 16) })
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 14, brightColor, font.Medium, 1, "/"+cmd.Name)
						})}
						for _, o := range cmd.Options {
							if !on || !o.Required {
								continue
							}
							parts = append(parts, layout.Rigid(layout.Spacer{Width: 8}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min = image.Point{}
								return background(gtx, railColor, 4, func(gtx layout.Context) layout.Dimensions {
									return layout.Inset{Left: 6, Right: 6, Top: 1, Bottom: 1}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 14, textColor, font.Normal, 1, o.Name)
									})
								})
							}))
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 12, mutedColor, font.Normal, 1, cmd.Info)
					}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 12, mutedColor, font.Normal, 1, cmd.App)
			}),
		)
	})
}
