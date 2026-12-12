package ui

import (
	"image"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/unit"
)

const verifyHelp, verifySupport = "https://support.discord.com/hc/en-us/articles/6181726888215", "https://support.discord.com/hc/en-us/requests/new?platform=desktop"

func (a *App) verifying() bool {
	if a.client == nil {
		return false
	}
	switch a.client.RequiredAction() {
	case "REQUIRE_VERIFIED_EMAIL", "REQUIRE_REVERIFIED_EMAIL":
		return true
	}
	return false
}

func (a *App) verifyView(gtx layout.Context) layout.Dimensions {
	help, send, support, out := a.part("verify/help"), a.part("verify/send"), a.part("verify/support"), a.part("verify/out")
	if help.Clicked(gtx) {
		openURL(verifyHelp)
	}
	if support.Clicked(gtx) {
		openURL(verifySupport)
	}
	if out.Clicked(gtx) {
		a.logout("")
		return layout.Dimensions{}
	}
	if send.Clicked(gtx) && !a.verifySending {
		a.verifySending, a.verifyNote = true, ""
		go func() {
			email, err := a.client.ResendVerification()
			a.verifySending = false
			a.verifyNote = "There was an error sending you a verification email. Try again later or contact support."
			if err == nil {
				a.verifyNote = "We have sent you a new verification email to " + email + ", please check both your inbox and spam folder."
			}
			a.window.Invalidate()
		}()
	}
	text := "Re-verify by Email"
	if a.client.RequiredAction() == "REQUIRE_VERIFIED_EMAIL" {
		text = "Verify by Email"
	}
	gap := func(h unit.Dp) layout.FlexChild { return layout.Rigid(layout.Spacer{Height: h}.Layout) }
	center := func(w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Center.Layout(gtx, w)
		})
	}
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			center(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 24, textColor, font.Medium, 1, "Verification Required")
			}),
			gap(4),
			center(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 16, textColor, font.Normal, 1, "We need to confirm your identity to ensure your account stays secure.")
			}),
			center(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 16, textColor, font.Normal, 1, "Please verify your account to continue using Discord. ")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, help, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 16, linkColor, font.Normal, 1, "Learn more.")
						})
					}),
				)
			}),
			gap(16),
			center(func(gtx layout.Context) layout.Dimensions {
				return clickable(gtx, send, func(gtx layout.Context) layout.Dimensions {
					size := image.Pt(gtx.Dp(160), gtx.Dp(40))
					fill(gtx, accentColor, size, gtx.Dp(8))
					gtx.Constraints.Min = size
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 15, rgb(0xffffff), font.Medium, 1, text)
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if a.verifyNote == "" {
					return layout.Dimensions{}
				}
				return layout.Inset{Top: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(480))
					return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, mutedColor, font.Normal, 3, a.verifyNote)
					})
				})
			}),
			gap(16),
			center(func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 14, mutedColor, font.Normal, 1, "Think you\u2019re seeing this by mistake?")
			}),
			gap(8),
			center(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, support, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, linkColor, font.SemiBold, 1, "Support")
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Left: 8, Right: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, mutedColor, font.Normal, 1, "\u2022")
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, out, func(gtx layout.Context) layout.Dimensions {
							return a.label(gtx, 14, linkColor, font.SemiBold, 1, "Log Out")
						})
					}),
				)
			}),
		)
	})
}
