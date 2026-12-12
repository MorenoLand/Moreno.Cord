package ui

import (
	"image"
	"regexp"
	"strings"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
)

func (a *App) startEdit(m *message) {
	a.cancelCompose()
	a.editing, a.editFocus, a.editPicking = m.ID, true, false
	a.editBox.Submit, a.editBox.SingleLine = true, false
	a.editBox.SetText(a.mentionsAsNames(m))
	a.editBox.SetCaret(a.editBox.Len(), a.editBox.Len())
}

var userMention = regexp.MustCompile(`<@!?(\d+)>`)

func (a *App) mentionsAsNames(m *message) string {
	return userMention.ReplaceAllStringFunc(m.Content, func(tag string) string {
		id, err := discord.ParseSnowflake(userMention.FindStringSubmatch(tag)[1])
		if err != nil {
			return tag
		}
		user := a.client.User(discord.UserID(id))
		if user.ID != discord.UserID(id) {
			return tag
		}
		name := a.client.AuthorName(m.GuildID, user)
		if a.mentioned == nil {
			a.mentioned = map[string]discord.UserID{}
		}
		a.mentioned[name] = user.ID
		return "@" + name
	})
}

func (a *App) saveEdit(m *message) {
	content := a.outgoing(strings.TrimSpace(a.resolveMentions(a.editBox.Text())))
	c, channel, id := a.client, m.ChannelID, m.ID
	if a.overLimit(content) {
		return
	}
	a.editing, a.editPicking, a.focus = 0, false, true
	switch {
	case content == "" && len(m.Attachments) == 0:
		a.requestDelete(m)
	case content != m.Content:
		a.async(func() error { _, err := c.EditText(channel, id, content); return err })
	}
}

func (a *App) editView(gtx layout.Context, m *message) layout.Dimensions {
	cancel, save, emoji := a.part("edit/cancel"), a.part("edit/save"), a.part("edit/emoji")
	for {
		e, ok := gtx.Event(key.Filter{Focus: &a.editBox, Name: key.NameEscape})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			a.editing, a.focus = 0, true
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	a.mentionKeys(gtx)
	for {
		e, ok := a.editBox.Update(gtx)
		if !ok {
			break
		}
		if _, ok := e.(widget.SubmitEvent); ok {
			a.saveEdit(m)
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if save.Clicked(gtx) {
		a.saveEdit(m)
		gtx.Execute(op.InvalidateCmd{})
	}
	if cancel.Clicked(gtx) {
		a.editing, a.focus = 0, true
		gtx.Execute(op.InvalidateCmd{})
	}
	if emoji.Clicked(gtx) {
		a.editPicking = !a.editPicking
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.editFocus {
		a.editFocus = false
		gtx.Execute(key.FocusCmd{Tag: &a.editBox})
	}
	words := func(c *widget.Clickable, value string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			if c == nil {
				return a.label(gtx, 12, textColor, font.Normal, 1, value)
			}
			return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 12, linkColor, font.Normal, 1, value) })
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(a.mentionView),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 4, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return framed(gtx, menuEdge, inputColor, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Left: 15, Right: 8, Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								editor := material.Editor(a.theme, &a.editBox, "")
								editor.TextSize, editor.Color = 15, textColor
								gtx.Constraints.Max.Y = gtx.Dp(300)
								return a.composerText(gtx, editor)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								dims := a.glyphButton(gtx, emoji, "ReactionIcon", "Emoji", a.editPicking)
								if a.editPicking {
									record := op.Record(gtx.Ops)
									size := a.emojiPickerAt(gtx, func(c choice) { a.editBox.Insert(string(c.API)); a.editPicking, a.editFocus = false, true })
									call := record.Stop()
									deferred := op.Record(gtx.Ops)
									offset := op.Offset(image.Pt(dims.Size.X-size.Size.X, -size.Size.Y)).Push(gtx.Ops)
									call.Add(gtx.Ops)
									offset.Pop()
									op.Defer(gtx.Ops, deferred.Stop())
								}
								return dims
							}),
						)
					})
				})
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{}.Layout(gtx, words(nil, "escape to "), words(cancel, "cancel"), words(nil, " • enter to "), words(save, "save"))
		}),
	)
}
