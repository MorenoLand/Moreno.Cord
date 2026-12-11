package ui

import (
	"context"
	"image"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/skip2/go-qrcode"

	"morenocord/client"
)

type login struct {
	modules [][]bool
	hint    string
	cancel  context.CancelFunc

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
	a.cancel, a.modules, a.hint = cancel, nil, "Loading…"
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
					update(func() { a.modules, a.hint = modules, "Scan with the Discord mobile app" })
				}
			}, func(name string) {
				update(func() { a.modules, a.hint = nil, "Confirm on your phone, "+name })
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
	}
	if a.signClick.Clicked(gtx) {
		a.signIn()
	}
	gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(320))
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	field := func(label string, e *widget.Editor) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return a.field(gtx, material.Editor(a.theme, e, label))
			})
		})
	}
	fields := []layout.FlexChild{field("Email or Phone Number", &a.email), field("Password", &a.password)}
	if a.mfa.Ticket != "" {
		fields = []layout.FlexChild{field("Enter code", &a.code)}
	}
	return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, append(fields, layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.button(gtx, &a.signClick, "Log In") }))...)
}

func (a *App) stopQR() {
	if a.cancel != nil {
		a.cancel()
		a.cancel, a.modules = nil, nil
	}
}

func (a *App) loginView(gtx layout.Context) layout.Dimensions {
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min = image.Point{}
		column := func(gtx layout.Context, children ...layout.FlexChild) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx, children...)
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(360))
				return column(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 24, brightColor, font.Bold, 1, "Welcome back!")
					}),
					layout.Rigid(layout.Spacer{Height: 20}.Layout),
					layout.Rigid(a.loginForm),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 13, alertColor, font.Normal, 3, a.status)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Width: 48}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(260))
				return column(gtx,
					layout.Rigid(a.qrView),
					layout.Rigid(layout.Spacer{Height: 16}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Label(a.theme, 15, a.hint)
						l.Color, l.Alignment, l.Font.Weight = textColor, text.Middle, font.Medium
						return l.Layout(gtx)
					}),
				)
			}),
		)
	})
}

func (a *App) qrView(gtx layout.Context) layout.Dimensions {
	size := image.Pt(gtx.Dp(260), gtx.Dp(260))
	if a.modules == nil {
		return layout.Dimensions{Size: size}
	}
	fill(gtx, rgb(0xffffff), size, gtx.Dp(8))
	n := len(a.modules)
	module := size.X / n
	margin := (size.X - module*n) / 2
	for y, row := range a.modules {
		for x, dark := range row {
			if dark {
				at := image.Pt(margin+x*module, margin+y*module)
				paint.FillShape(gtx.Ops, rgb(0x000000), clip.Rect{Min: at, Max: at.Add(image.Pt(module, module))}.Op())
			}
		}
	}
	return layout.Dimensions{Size: size}
}
