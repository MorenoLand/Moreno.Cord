package ui

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/skip2/go-qrcode"

	"morenocord/client"
)

type login struct {
	modules [][]bool
	cancel  context.CancelFunc

	scanned, scannedAvatar      string
	eyeClick, register, restart widget.Clickable
	showPassword                bool

	email, password, code widget.Editor
	signClick             widget.Clickable
	mfa                   client.Ticket
	signing               bool
}

func (a *App) startQR() {
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel, a.modules, a.scanned = cancel, nil, ""
	update := func(f func()) {
		a.post(func() {
			if ctx.Err() == nil {
				f()
			}
		})
	}
	go func() {
		for ctx.Err() == nil {
			token, err := client.QRLogin(ctx, func(url string) {
				if code, err := qrcode.New(url, qrcode.Medium); err == nil {
					modules := code.Bitmap()
					update(func() { a.modules, a.scanned = modules, "" })
				}
			}, func(name, avatar string) {
				update(func() { a.modules, a.scanned, a.scannedAvatar = nil, name, avatar })
			}, a.solveCaptcha)
			if err == nil {
				update(func() { a.connect(token) })
				return
			}
			update(func() { a.modules, a.status = nil, err.Error() })
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
			}
		}
	}()
}

func (a *App) signIn() {
	login, password, code, mfa := strings.TrimSpace(a.email.Text()), a.password.Text(), strings.TrimSpace(a.code.Text()), a.mfa
	if a.signing || mfa.Ticket == "" && (login == "" || password == "") || mfa.Ticket != "" && code == "" {
		return
	}
	a.signing, a.status = true, ""
	go func() {
		var token string
		var next client.Ticket
		var err error
		if mfa.Ticket != "" {
			token, err = client.LoginCode(context.Background(), mfa, code, a.solveCaptcha)
		} else {
			token, next, err = client.Login(context.Background(), login, password, a.solveCaptcha)
		}
		a.post(func() {
			a.signing = false
			switch {
			case err != nil:
				a.status = err.Error()
			case token != "":
				a.mfa = client.Ticket{}
				a.password.SetText("")
				a.code.SetText("")
				a.connect(token)
			default:
				a.mfa = next
			}
		})
	}()
}

func (a *App) loginForm(gtx layout.Context) layout.Dimensions {
	a.email.SingleLine, a.password.SingleLine, a.code.SingleLine = true, true, true
	a.email.Submit, a.password.Submit, a.code.Submit, a.password.Mask = true, true, true, '•'
	order := []*widget.Editor{&a.email, &a.password}
	if a.mfa.Ticket != "" {
		order = []*widget.Editor{&a.code}
	}
	for _, e := range []*widget.Editor{&a.email, &a.password, &a.code} {
		for {
			event, ok := e.Update(gtx)
			if !ok {
				break
			}
			if _, ok := event.(widget.SubmitEvent); ok {
				a.signIn()
			}
		}
		if text := e.Text(); strings.ContainsRune(text, '\t') {
			e.SetText(strings.ReplaceAll(text, "\t", ""))
			e.SetCaret(len(e.Text()), len(e.Text()))
			if at := slices.Index(order, e); at >= 0 {
				gtx.Execute(key.FocusCmd{Tag: order[(at+1)%len(order)]})
			}
		}
	}
	if a.signClick.Clicked(gtx) {
		a.signIn()
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	label := func(text string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, rgb(0xb5bac1), font.SemiBold, 1, text)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, alertColor, font.SemiBold, 1, " *")
					}),
				)
			})
		})
	}
	box := func(e *widget.Editor, hint string, eye bool) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			focus := a.part(fmt.Sprintf("login/%p", e))
			if focus.Clicked(gtx) {
				gtx.Execute(key.FocusCmd{Tag: e})
			}
			return focus.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				pointer.CursorText.Add(gtx.Ops)
				return background(gtx, railColor, 3, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))
					return layout.Inset{Left: 10, Right: 10}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min.Y = gtx.Dp(40)
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								editor := material.Editor(a.theme, e, hint)
								editor.HintColor, editor.TextSize, editor.Color = mutedColor, 16, textColor
								row := gtx.Dp(40)
								gtx.Constraints.Min.Y = 0
								record := op.Record(gtx.Ops)
								dims := editor.Layout(gtx)
								call := record.Stop()
								shift := op.Offset(image.Pt(0, (row-dims.Size.Y)/2)).Push(gtx.Ops)
								call.Add(gtx.Ops)
								shift.Pop()
								return layout.Dimensions{Size: image.Pt(dims.Size.X, row)}
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !eye {
									return layout.Dimensions{}
								}
								if a.eyeClick.Clicked(gtx) {
									a.showPassword = !a.showPassword
									gtx.Execute(op.InvalidateCmd{})
								}
								name := "EyeIcon"
								if a.showPassword {
									name = "EyeSlashIcon"
								}
								return clickable(gtx, &a.eyeClick, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, name, 20, mutedColor) })
							}),
						)
					})
				})
			})
		})
	}
	a.password.Mask = '•'
	if a.showPassword {
		a.password.Mask = 0
	}
	fields := []layout.FlexChild{label("Email or Phone Number"), box(&a.email, "", false), layout.Rigid(layout.Spacer{Height: 20}.Layout), label("Password"), box(&a.password, "", true)}
	if a.mfa.Ticket != "" {
		fields = []layout.FlexChild{label("Enter Discord Auth/Backup Code"), box(&a.code, "6-digit authentication code/8-digit backup code", false)}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, append(fields, layout.Rigid(layout.Spacer{Height: 20}.Layout), layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.loginButton(gtx, &a.signClick, "Log In") }))...)
}

func (a *App) loginButton(gtx layout.Context, c *widget.Clickable, text string) layout.Dimensions {
	return clickable(gtx, c, func(gtx layout.Context) layout.Dimensions {
		bg := accentColor
		if c.Hovered() {
			bg = rgb(0x4752c4)
		}
		return background(gtx, bg, 3, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, gtx.Dp(44))
			return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.label(gtx, 16, brightColor, font.Medium, 1, text)
			})
		})
	})
}

func (a *App) stopQR() {
	if a.cancel != nil {
		a.cancel()
		a.cancel, a.modules = nil, nil
	}
}

const loginLogo = "https://discord.com/assets/bbbc3d376d38e7bc.svg"

func (a *App) loginBackdrop(gtx layout.Context) {
	size := gtx.Constraints.Max
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Stop2: f32.Pt(float32(size.X), float32(size.Y)), Color1: rgb(0x1c0a78), Color2: rgb(0x0a8cff)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	seed := uint32(7)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	seconds := float64(gtx.Now.UnixMilli()%3600000) / 1000
	for range 90 {
		x0, y, side := next(size.X), next(size.Y), gtx.Dp(unit.Dp(2+next(3)))
		phase, speed := float64(next(628))/100, float64(2+next(5))
		x := (x0 + int(seconds*speed*float64(gtx.Metric.PxPerDp))) % size.X
		c := rgb(0xb9a8ff)
		c.A = uint8(float64(70+next(120)) * (0.6 + 0.4*math.Sin(seconds*0.9+phase)))
		shift := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
		fill(gtx, c, image.Pt(side, side), 0)
		shift.Pop()
	}
	for range 10 {
		at, arm := image.Pt(next(size.X), next(size.Y)), gtx.Dp(unit.Dp(6+next(6)))
		phase := float64(next(628)) / 100
		pulse := 0.65 + 0.35*math.Sin(seconds*0.7+phase)
		arm = int(float64(arm) * pulse)
		c := rgb(0x8f7dff)
		c.A = uint8(170 * pulse)
		shift := op.Offset(at).Push(gtx.Ops)
		fill(gtx, c, image.Pt(2*arm, gtx.Dp(2)), 0)
		off := op.Offset(image.Pt(arm-gtx.Dp(1), -arm+gtx.Dp(1))).Push(gtx.Ops)
		fill(gtx, c, image.Pt(gtx.Dp(2), 2*arm), 0)
		off.Pop()
		shift.Pop()
	}
	if a.focused && !a.prefs.NoAnimate {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(80 * time.Millisecond)})
	}
}

func (a *App) loginView(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	if a.register.Clicked(gtx) {
		openURL("https://discord.com/register")
	}
	if a.restart.Clicked(gtx) {
		a.startQR()
	}
	if p := a.images.get(loginLogo); p.ready {
		func() {
			defer op.Offset(image.Pt(gtx.Dp(48), gtx.Dp(16))).Push(gtx.Ops).Pop()
			local := gtx
			local.Constraints = layout.Exact(image.Pt(gtx.Dp(130), gtx.Dp(36)))
			widget.Image{Src: p.frame(local), Fit: widget.Contain, Position: layout.W}.Layout(local)
		}()
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		wide := size.X >= gtx.Dp(830)
		width := min(gtx.Dp(784), size.X-gtx.Dp(32))
		if !wide {
			width = min(gtx.Dp(480), size.X-gtx.Dp(32))
		}
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y)}
		return background(gtx, rgb(0x2b2d31), 5, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(32).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				left := func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(a.centered(24, brightColor, font.SemiBold, "Welcome back!")),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(a.centered(16, mutedColor, font.Normal, "We’re so excited to see you again!")),
						layout.Rigid(layout.Spacer{Height: 20}.Layout),
						layout.Rigid(a.loginForm),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if a.status == "" {
								return layout.Dimensions{}
							}
							return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 13, alertColor, font.Normal, 3, a.status)
							})
						}),
						layout.Rigid(layout.Spacer{Height: 8}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return layout.Flex{}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return a.label(gtx, 14, mutedColor, font.Normal, 1, "Need an account? ")
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									return clickable(gtx, &a.register, func(gtx layout.Context) layout.Dimensions {
										return a.label(gtx, 14, linkColor, font.Normal, 1, "Register")
									})
								}),
							)
						}),
					)
				}
				if !wide {
					return left(gtx)
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, left),
					layout.Rigid(layout.Spacer{Width: 32}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = gtx.Dp(240)
						gtx.Constraints.Min.X = gtx.Dp(240)
						return a.qrColumn(gtx)
					}),
				)
			})
		})
	})
}

func (a *App) centered(size unit.Sp, c color.NRGBA, weight font.Weight, s string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		l := material.Label(a.theme, size, s)
		l.Color, l.Alignment, l.Font.Weight = c, text.Middle, weight
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return l.Layout(gtx)
	}
}

func (a *App) qrColumn(gtx layout.Context) layout.Dimensions {
	if a.scanned != "" {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				side := gtx.Dp(120)
				dims := a.avatar(gtx, a.scannedAvatar, a.scanned, 120, 60)
				defer op.Offset(image.Pt(side-gtx.Dp(36), side-gtx.Dp(44))).Push(gtx.Ops).Pop()
				fill(gtx, rgb(0x2b2d31), image.Pt(gtx.Dp(44), gtx.Dp(44)), gtx.Dp(12))
				defer op.Offset(image.Pt(gtx.Dp(4), gtx.Dp(4))).Push(gtx.Ops).Pop()
				fill(gtx, rgb(0x23a55a), image.Pt(gtx.Dp(36), gtx.Dp(36)), gtx.Dp(9))
				defer op.Offset(image.Pt(gtx.Dp(8), gtx.Dp(8))).Push(gtx.Ops).Pop()
				glyph(gtx, "PhoneIcon", 20, brightColor)
				return dims
			}),
			layout.Rigid(layout.Spacer{Height: 24}.Layout),
			layout.Rigid(a.centered(24, brightColor, font.SemiBold, "Check your phone!")),
			layout.Rigid(layout.Spacer{Height: 8}.Layout),
			layout.Rigid(a.centered(16, mutedColor, font.Normal, "Logging in as "+a.scanned)),
			layout.Rigid(layout.Spacer{Height: 20}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, &a.restart, func(gtx layout.Context) layout.Dimensions {
					return a.label(gtx, 14, linkColor, font.Normal, 1, "Not me, start over")
				})
			}),
		)
	}
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(a.qrView),
		layout.Rigid(layout.Spacer{Height: 32}.Layout),
		layout.Rigid(a.centered(24, brightColor, font.SemiBold, "Log in with QR Code")),
		layout.Rigid(layout.Spacer{Height: 8}.Layout),
		layout.Rigid(a.centered(16, mutedColor, font.Normal, "Scan this with the Discord mobile app to log in instantly.")),
	)
}

func (a *App) qrView(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(176), gtx.Dp(176))
	pad := gtx.Dp(8)
	tile := size.Add(image.Pt(2*pad, 2*pad))
	if a.modules == nil {
		return layout.Dimensions{Size: tile}
	}
	fill(gtx, rgb(0xffffff), tile, gtx.Dp(4))
	n := len(a.modules)
	module := max(size.X/n, 1)
	margin := pad + (size.X-module*n)/2
	for y, row := range a.modules {
		for x, dark := range row {
			if dark {
				at := image.Pt(margin+x*module, margin+y*module)
				paint.FillShape(gtx.Ops, rgb(0x000000), clip.Rect{Min: at, Max: at.Add(image.Pt(module, module))}.Op())
			}
		}
	}
	return layout.Dimensions{Size: tile}
}
