package ui

import (
	"errors"
	"gioui.org/op/paint"
	"github.com/diamondburned/arikawa/v3/discord"
	"image"
	"io"
	"mime"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"

	"morenocord/client"
)

func (a *App) cancelCompose() {
	a.reply, a.editing, a.threading = nil, 0, 0
}

func (a *App) attach() {
	channel, session := a.channel, a.session
	go func() {
		readers, err := a.explorer.ChooseFiles()
		a.post(func() {
			for _, r := range readers {
				name := "file"
				if f, ok := r.(*os.File); ok {
					name = filepath.Base(f.Name())
				}
				if session == a.session && channel == a.channel && len(a.files) < 10 {
					a.files = append(a.files, client.File{Name: name, Reader: r})
				} else {
					r.Close()
				}
			}
			if err != nil && len(readers) == 0 && !errors.Is(err, explorer.ErrUserDecline) {
				a.chatError = err.Error()
			}
		})
	}()
}

func (a *App) drop(files []client.File) {
	room := 0
	if a.canSend {
		room = max(0, min(10-len(a.files), len(files)))
	}
	a.files = append(a.files, files[:room]...)
	closeFiles(files[room:])
}

func closeFiles(files []client.File) {
	for _, f := range files {
		if c, ok := f.Reader.(io.Closer); ok {
			c.Close()
		}
	}
}

func (a *App) submit() {
	content := a.outgoing(strings.TrimSpace(a.resolveMentions(a.composer.Text())))
	c, id := a.client, a.channel
	if (a.threading != 0 || a.canSend) && a.overLimit(content) {
		return
	}
	switch {
	case a.threading != 0:
		if content != "" {
			message := a.threading
			a.cancelCompose()
			a.composer.SetText("")
			a.enter(func() (discordChannel, error) { return c.NewThread(id, message, content) })
		}
	case a.canSend && (content != "" || len(a.files) > 0):
		a.send(content)
	}
}

func (a *App) enter(create func() (discordChannel, error)) {
	session, guild := a.session, a.guild
	a.async(func() error {
		id, err := create()
		a.post(func() {
			if err == nil && session == a.session && guild == a.guild {
				a.openChannel(id)
				a.refresh()
			}
		})
		return err
	})
}

func (a *App) send(content string) {
	c, id, session, files := a.client, a.channel, a.session, a.files
	a.applyPlugins()
	reply := discordMessage(0)
	if a.reply != nil {
		reply = a.reply.ID
	}
	quiet := a.quiet
	a.composer.SetText("")
	a.chatError, a.sentTyping, a.reply, a.files = "", time.Time{}, nil, nil
	a.list.Position.BeforeEnd = false
	if a.detached {
		a.post(func() { a.openChannel(a.channel) })
	}
	var progress *upload
	sending := files
	if len(files) > 0 {
		progress, sending = newUpload(id, content, files)
		a.uploads = append(a.uploads, progress)
	}
	go func() {
		err := c.Send(id, content, reply, sending, quiet)
		a.post(func() {
			a.uploads = slices.DeleteFunc(a.uploads, func(o *upload) bool { return o == progress })
			if err == nil || progress != nil && progress.cancelled.Load() {
				closeFiles(files)
				return
			}
			if session == a.session && id == a.channel {
				if refused(err) {
					closeFiles(files)
					a.clyde(id, content)
					return
				}
				a.limited(err)
				a.chatError, a.files = err.Error(), files
				a.composer.SetText(content)
			} else {
				closeFiles(files)
			}
		})
	}()
}

func (a *App) editLast() {
	for i := len(a.messages) - 1; i >= 0; i-- {
		if m := a.messages[i]; a.mine(m) && (m.Type == discord.DefaultMessage || m.Type == discord.InlinedReplyMessage) {
			a.startEdit(m)
			a.list.ScrollTo(i)
			return
		}
	}
}

func (a *App) composerView(gtx layout.Context, placeholder string) layout.Dimensions {
	a.commandKeys(gtx)
	if a.editing == 0 {
		a.mentionKeys(gtx)
	}
	a.pasted(gtx)
	for a.composer.Len() == 0 {
		e, ok := gtx.Event(key.Filter{Focus: &a.composer, Name: key.NameUpArrow})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			a.editLast()
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	for {
		e, ok := gtx.Event(key.Filter{Focus: &a.composer, Name: "V", Required: key.ModShortcut})
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press && a.canSend {
			a.paste(gtx)
		}
	}
	for {
		e, ok := a.composer.Update(gtx)
		if !ok {
			break
		}
		switch e.(type) {
		case widget.SubmitEvent:
			if !a.runCommand() {
				a.submit()
			}
		case widget.ChangeEvent:
			if a.composer.Len() > 0 && a.canSend && a.editing == 0 && a.threading == 0 && time.Since(a.sentTyping) > 8*time.Second && !a.plugin(pluginSilentTyping) {
				a.sentTyping = time.Now()
				c, id := a.client, a.channel
				go c.Typing(id)
			}
		}
	}
	if a.attachClick.Clicked(gtx) && a.canSend {
		a.composerMenu, a.menuAt = !a.composerMenu, a.mouse
		gtx.Execute(op.InvalidateCmd{})
	}
	if a.cancelClick.Clicked(gtx) {
		a.cancelCompose()
		closeFiles(a.files)
		a.files = nil
	}
	a.composer.ReadOnly = !a.canSend
	if a.focus && a.canSend {
		a.focus = false
		gtx.Execute(key.FocusCmd{Tag: &a.composer})
	}
	var parts []layout.FlexChild
	var context []string
	switch {
	case a.threading != 0:
		context = append(context, "Name the new thread")
	}
	if len(context) > 0 {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 13, mutedColor, font.Normal, 3, strings.Join(context, "   "))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.action(gtx, &a.cancelClick, "Cancel") }),
			)
		}))
	}
	parts = append(parts, layout.Rigid(a.commandView), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		if a.editing != 0 {
			return layout.Dimensions{}
		}
		return a.mentionView(gtx)
	}), layout.Rigid(a.attachedBar))
	if a.composing || a.launching {
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			record := op.Record(gtx.Ops)
			local := gtx
			local.Constraints = layout.Constraints{Max: image.Pt(gtx.Constraints.Max.X, gtx.Dp(420))}
			var dims layout.Dimensions
			if a.launching {
				dims = a.launcherPanel(local)
			} else {
				dims = a.emojiPickerAt(local, func(c choice) {
					a.insertEmoji(c.Text)
					a.composing, a.focus = a.keepPicking, true
					gtx.Execute(op.InvalidateCmd{})
				})
			}
			call := record.Stop()
			deferred := op.Record(gtx.Ops)
			shade, box := a.part("composer/shade"), a.part("composer/box")
			box.Clicked(gtx)
			if shade.Clicked(gtx) {
				a.composing, a.launching = false, false
				gtx.Execute(op.InvalidateCmd{})
			}
			full := image.Pt(1<<13, 1<<13)
			behind := op.Offset(image.Pt(-full.X/2, -full.Y/2)).Push(gtx.Ops)
			shaded := gtx
			shaded.Constraints = layout.Exact(full)
			shade.Layout(shaded, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: full} })
			behind.Pop()
			offset := op.Offset(image.Pt(gtx.Constraints.Max.X-dims.Size.X, -dims.Size.Y-gtx.Dp(8))).Push(gtx.Ops)
			covered := gtx
			covered.Constraints = layout.Exact(dims.Size)
			box.Layout(covered, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: dims.Size} })
			call.Add(gtx.Ops)
			offset.Pop()
			op.Defer(gtx.Ops, deferred.Stop())
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 0)}
		}))
	}
	parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return background(gtx, inputColor, 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			hint := placeholder
			if !a.canSend && !a.fetching {
				hint = "You can't send messages here"
			}
			editor := material.Editor(a.theme, &a.composer, "")
			editor.HintColor, editor.TextSize = mutedColor, 15
			row := func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.Y, gtx.Constraints.Min.Y = gtx.Dp(200), 0
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							if a.typedCommand() {
								return layout.Inset{Left: 6, Right: 6, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
									return a.avatar(gtx, a.command.Icon, a.command.App, 24, 12)
								})
							}
							return iconButton(gtx, &a.attachClick, iconAttach, image.Pt(gtx.Dp(36), gtx.Dp(36)), 22, inputColor, false)
						})
					}),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: 15, Bottom: 15, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							if a.composer.Len() == 0 {
								ghost := material.Label(a.theme, editor.TextSize, hint)
								ghost.Color, ghost.MaxLines = mutedColor, 1
								record := op.Record(gtx.Ops)
								ghost.Layout(gtx)
								call := record.Stop()
								defer func() {
									defer op.Offset(image.Pt(0, gtx.Dp(3))).Push(gtx.Ops).Pop()
									call.Add(gtx.Ops)
								}()
							}
							return a.textTarget(func(gtx layout.Context) layout.Dimensions { return a.composerText(gtx, editor) })(gtx)
						})
					}),
					layout.Rigid(a.composerButtons),
				)
			}
			row = a.counted(row)
			if len(a.files) == 0 {
				return row(gtx)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.Y = 0
					return layout.Inset{Left: 10, Right: 10, Top: 10, Bottom: 10}.Layout(gtx, a.attachments)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					line := image.Pt(gtx.Constraints.Max.X, 1)
					fill(gtx, dividerColor, line, 0)
					return layout.Dimensions{Size: line}
				}),
				layout.Rigid(row),
			)
		})
	}))
	return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
	})
}

func (a *App) emojiPickerAt(gtx layout.Context, pick func(choice)) layout.Dimensions {
	return a.emojiPicker(gtx, true, pick)
}

func (a *App) attachments(gtx layout.Context) layout.Dimensions {
	var cards []layout.FlexChild
	for i, f := range a.files {
		cards = append(cards, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			key := strconv.Itoa(i)
			spoiler, edit, remove := a.part("attachment/spoiler/"+key), a.part("attachment/edit/"+key), a.part("attachment/"+key)
			if spoiler.Clicked(gtx) && i < len(a.files) {
				a.files[i].Spoiler = !a.files[i].Spoiler
				gtx.Execute(op.InvalidateCmd{})
			}
			if edit.Clicked(gtx) {
				a.post(func() { a.editFile(i) })
			}
			if remove.Clicked(gtx) {
				a.post(func() {
					if i < len(a.files) {
						closeFiles(a.files[i : i+1])
						a.files = slices.Delete(a.files, i, i+1)
					}
				})
			}
			return layout.Inset{Right: 24, Top: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				side := gtx.Dp(200)
				gtx.Constraints = layout.Exact(image.Pt(side, side))
				dims := framed(gtx, menuEdge, rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(7).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								box := gtx.Constraints.Max
								gtx.Constraints = layout.Exact(box)
								if p := a.preview(f); p != nil && !f.Spoiler {
									widget.Image{Src: *p, Fit: widget.Contain, Position: layout.Center}.Layout(gtx)
								} else if f.Spoiler {
									fill(gtx, spoilerColor, box, gtx.Dp(8))
									layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints.Min = image.Point{}
										return a.label(gtx, 13, brightColor, font.Bold, 1, "SPOILER")
									})
								} else if p := a.images.get(fileIcon(f.Name, mime.TypeByExtension(filepath.Ext(f.Name)))); p.ready {
									layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
										gtx.Constraints = layout.Exact(image.Pt(gtx.Dp(72), gtx.Dp(96)))
										return widget.Image{Src: p.frame(gtx), Fit: widget.Contain, Position: layout.Center}.Layout(gtx)
									})
								}
								return layout.Dimensions{Size: box}
							}),
							layout.Rigid(layout.Spacer{Height: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return a.label(gtx, 14, textColor, font.Normal, 1, f.Name)
							}),
						)
					})
				})
				bar := gtx
				bar.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(120), gtx.Dp(40))}
				record := op.Record(gtx.Ops)
				size := framed(bar, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
					eye := "EyeIcon"
					if f.Spoiler {
						eye = "EyeSlashIcon"
					}
					icon := func(c *widget.Clickable, name, tip string) layout.FlexChild {
						return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.glyphButton(gtx, c, name, tip, false) })
					}
					return layout.Flex{}.Layout(gtx, icon(spoiler, eye, "Spoiler Attachment"), icon(edit, "PencilIcon", "Modify Attachment"), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, remove, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Top: 7, Bottom: 7, Left: 9, Right: 9}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "TrashIcon", 18, alertColor) })
						})
					}))
				})
				call := record.Stop()
				defer op.Offset(image.Pt(dims.Size.X-size.Size.X*3/4, -size.Size.Y/4)).Push(gtx.Ops).Pop()
				call.Add(gtx.Ops)
				return dims
			})
		}))
	}
	a.attachList.Axis = layout.Horizontal
	return a.attachList.Layout(gtx, len(cards), func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Flex{}.Layout(gtx, cards[i])
	})
}

func (a *App) editFile(i int) {
	if i >= len(a.files) {
		return
	}
	f := a.files[i]
	a.dialog("Modify Attachment", []client.Component{input("name", "Filename", f.Name), input("description", "Description (Alt Text)", f.Description)}, func(v map[string]string) {
		if i < len(a.files) && a.files[i].Reader == f.Reader {
			if v["name"] != "" {
				a.files[i].Name = v["name"]
			}
			a.files[i].Description = v["description"]
		}
	})
	a.submitText = "Save"
}

func (a *App) preview(f client.File) *paint.ImageOp {
	if p, ok := a.previews[f.Reader]; ok {
		return p
	}
	if a.previews == nil {
		a.previews = map[io.ReadCloser]*paint.ImageOp{}
	}
	a.previews[f.Reader] = nil
	if seeker, ok := f.Reader.(io.ReadSeeker); ok {
		img, _, err := image.Decode(seeker)
		seeker.Seek(0, io.SeekStart)
		if err == nil {
			op := paint.NewImageOp(img)
			a.previews[f.Reader] = &op
		}
	}
	return a.previews[f.Reader]
}
