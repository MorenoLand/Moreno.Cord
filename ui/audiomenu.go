package ui

import (
	"image"
	"slices"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/voice"
)

const (
	audioInput = iota + 1
	audioOutput
)

const profileIsolation = "Voice Isolation"

var inputProfiles = []string{profileIsolation, "Studio", "Custom"}

type audioMenu struct {
	audioKind  int
	audioAt    image.Point
	audioPick  bool
	audioMode  bool
	audioLevel widget.Float
}

func (a *App) splitButton(c *widget.Clickable, name, key string, kind int, off bool) layout.FlexChild {
	return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		more := a.part(key)
		if more.Clicked(gtx) {
			a.audioKind, a.audioAt, a.audioPick, a.audioMode = kind, a.mouse, false, false
			level := 100 - a.prefs.InCut
			if kind == audioOutput {
				level = 100 - a.prefs.OutCut
			}
			a.audioLevel.Value = float32(level) / 100
			go func() {
				inputs, outputs := voice.Devices()
				a.post(func() { a.inputs, a.outputs = inputs, outputs })
			}()
			gtx.Execute(op.InvalidateCmd{})
		}
		size, side, gap := image.Pt(gtx.Dp(32), gtx.Dp(32)), image.Pt(gtx.Dp(16), gtx.Dp(32)), gtx.Dp(2)
		color := mutedColor
		if off {
			color = alertColor
		}
		backing := func(hovered bool, box image.Point) {
			switch {
			case off && hovered:
				tint := alertColor
				tint.A = 90
				fill(gtx, tint, box, gtx.Dp(8))
			case off:
				tint := alertColor
				tint.A = 50
				fill(gtx, tint, box, gtx.Dp(8))
			case hovered:
				fill(gtx, rgb(0x2e2e33), box, gtx.Dp(8))
			}
		}
		toggle, label := "Mute", "Unmute"
		if kind == audioOutput {
			toggle, label = "Deafen", "Undeafen"
		}
		if off {
			toggle = label
		}
		option := "Input Options"
		if kind == audioOutput {
			option = "Output Options"
		}
		backing(c.Hovered(), size)
		clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
			if c.Hovered() {
				color = brightColor
				if off {
					color = alertColor
				}
			}
			defer op.Offset(image.Pt(gtx.Dp(6), gtx.Dp(6))).Push(gtx.Ops).Pop()
			glyph(gtx, name, 20, color)
			return layout.Dimensions{Size: size}
		})
		a.tip(gtx, c, size, toggle, false)
		shift := op.Offset(image.Pt(size.X+gap, 0)).Push(gtx.Ops)
		backing(more.Hovered(), side)
		clickable(gtx, more, func(gtx layout.Context) layout.Dimensions {
			arrow := "ChevronSmallDownIcon"
			if a.audioKind == kind {
				arrow = "ChevronSmallUpIcon"
			}
			tint := mutedColor
			if off {
				tint = alertColor
			}
			if more.Hovered() && !off {
				tint = brightColor
			}
			defer op.Offset(image.Pt(gtx.Dp(1), gtx.Dp(9))).Push(gtx.Ops).Pop()
			glyph(gtx, arrow, 14, tint)
			return layout.Dimensions{Size: side}
		})
		a.tip(gtx, more, side, option, false)
		shift.Pop()
		return layout.Dimensions{Size: image.Pt(size.X+gap+side.X, size.Y)}
	})
}

func (a *App) setDevice(kind int, name string) {
	if kind == audioInput {
		a.prefs.Input = name
	} else {
		a.prefs.Output = name
	}
	a.prefs.save()
	if call, input, output := a.call, a.prefs.Input, a.prefs.Output; call != nil {
		a.async(func() error { return call.SetDevices(input, output) })
	}
}

func (a *App) audioMenuView(gtx layout.Context) layout.Dimensions {
	kind := a.audioKind
	if kind == 0 {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	shade, box := a.part("audio/shade"), a.part("audio/box")
	box.Clicked(gtx)
	if shade.Clicked(gtx) {
		a.audioKind = 0
		a.prefs.save()
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	title, current, names := "Input", a.prefs.Input, a.inputs
	if kind == audioOutput {
		title, current, names = "Output", a.prefs.Output, a.outputs
	}
	if a.audioLevel.Update(gtx) {
		level := int(a.audioLevel.Value*100 + 0.5)
		if kind == audioInput {
			a.prefs.InCut = 100 - level
		} else {
			a.prefs.OutCut = 100 - level
		}
		if a.call != nil {
			a.call.SetVolume(100-a.prefs.InCut, 100-a.prefs.OutCut)
		}
	}
	device, settings := a.part("audio/device"), a.part("audio/settings")
	if device.Clicked(gtx) {
		a.audioPick, a.audioMode = !a.audioPick, false
		gtx.Execute(op.InvalidateCmd{})
	}
	if settings.Clicked(gtx) {
		a.audioKind = 0
		a.post(func() { a.openSettings(pageVoice) })
	}
	mode := a.part("audio/profile")
	if mode.Clicked(gtx) {
		a.audioMode, a.audioPick = !a.audioMode, false
		gtx.Execute(op.InvalidateCmd{})
	}
	profile := a.prefs.InProfile
	if profile == "" {
		profile = "Custom"
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	shown := current
	if shown == "" {
		shown = "System Default"
	}
	row := func(c *widget.Clickable, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, c, false, w)
		})
	}
	line := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			s := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, menuLine, s, 0)
			return layout.Dimensions{Size: s}
		})
	})
	panel := func(width int, parts []layout.FlexChild) (layout.Dimensions, op.CallOp) {
		record := op.Record(gtx.Ops)
		local := gtx
		local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
		dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
			return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
			})
		})
		return dims, record.Stop()
	}
	parts := []layout.FlexChild{
		row(device, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.twoLines(gtx, title+" Device", shown, brightColor)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChevronSmallRightIcon", 18, mutedColor) }),
			)
		}),
		line,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Left: 10, Right: 10, Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, brightColor, font.Medium, 1, title+" Volume")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.slider(gtx, &a.audioLevel) }),
				)
			})
		}),
		line,
		row(settings, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "SettingsIcon", 18, textColor) }),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Medium, 1, "Voice Settings")
				}),
			)
		}),
	}
	if kind == audioInput {
		parts = slices.Insert(parts, 1, row(mode, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.twoLines(gtx, "Input Profile", profile, brightColor)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ChevronSmallRightIcon", 18, mutedColor) }),
			)
		}))
	}
	dims, call := panel(gtx.Dp(232), parts)
	at := image.Pt(max(min(a.audioAt.X-dims.Size.X/2, size.X-dims.Size.X), gtx.Dp(8)), max(a.audioAt.Y-dims.Size.Y-gtx.Dp(24), 0))
	offset := op.Offset(at).Push(gtx.Ops)
	box.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: dims.Size}
	})
	call.Add(gtx.Ops)
	offset.Pop()
	if !a.audioPick && !a.audioMode {
		return layout.Dimensions{Size: size}
	}
	var choices []layout.FlexChild
	options, selected := append([]string{""}, names...), current
	if a.audioMode {
		options, selected = inputProfiles, profile
	}
	for _, name := range options {
		click := a.part("audio/choice/" + name)
		if click.Clicked(gtx) {
			if a.audioMode {
				a.prefs.InProfile = name
				a.prefs.save()
				if a.call != nil {
					a.call.SetIsolation(name == profileIsolation)
				}
			} else {
				a.setDevice(kind, name)
			}
			a.audioPick, a.audioMode = false, false
			gtx.Execute(op.InvalidateCmd{})
		}
		label := name
		if label == "" {
			label = "System Default"
		}
		choices = append(choices, row(click, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, textColor, font.Medium, 1, label)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return a.label(gtx, 16, accentColor, font.Normal, 1, radioMark(name == selected))
				}),
			)
		}))
	}
	sideDims, sideCall := panel(gtx.Dp(320), choices)
	defer op.Offset(image.Pt(min(at.X+dims.Size.X+gtx.Dp(4), size.X-sideDims.Size.X), max(min(at.Y, size.Y-sideDims.Size.Y), 0))).Push(gtx.Ops).Pop()
	box2 := a.part("audio/side")
	box2.Clicked(gtx)
	box2.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: sideDims.Size}
	})
	sideCall.Add(gtx.Ops)
	return layout.Dimensions{Size: size}
}

func (a *App) slider(gtx layout.Context, value *widget.Float) layout.Dimensions {
	style := material.Slider(a.theme, value)
	style.Color = accentColor
	return style.Layout(gtx)
}
