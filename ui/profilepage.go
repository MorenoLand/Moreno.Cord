package ui

import (
	"encoding/base64"
	"image"
	"image/color"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
	"morenocord/client"
)

type profileState struct {
	profServer, profDraft            client.GuildProfile
	profLoaded, profPicking          bool
	profPickAt                       int
	profName, profDesc, profGameFind widget.Editor
	profTraits                       [5]widget.Editor
	profFound, profPlayed            []client.Game
	profKnown                        map[string]client.Game
	profTop                          []string
	profAsked                        string
	profBar                          layout.Widget
}

var bannerColors = []struct{ name, color string }{{"Soul", "#ff1c90"}, {"Volcano", "#e81d1e"}, {"Marsh", "#e86e1d"}, {"Thunder", "#e8c02f"}, {"Rising", "#71368a"}, {"Zephyr", "#029FFC"}, {"Cascade", "#4fe2ca"}, {"Earth", "#406601"}, {"Boulder", "#272727"}}

func (a *App) loadServerProfile() {
	c, guild := a.client, a.settingsGuild
	a.profLoaded, a.profBar, a.profPicking, a.profAsked = false, nil, false, ""
	a.profName.SingleLine, a.profName.MaxLen, a.profDesc.MaxLen, a.profGameFind.SingleLine = true, 100, 300, true
	for i := range a.profTraits {
		a.profTraits[i].SingleLine, a.profTraits[i].MaxLen = true, 24
	}
	a.async(func() error {
		p, err := c.GuildProfile(guild)
		top := c.TopGames(guild)
		known := map[string]client.Game{}
		for _, g := range c.GamesByID(slices.Concat(p.Games, top)) {
			known[g.ID] = g
		}
		a.post(func() {
			if guild != a.settingsGuild || a.serverTab != "Server Profile" || err != nil {
				return
			}
			traits := make([]client.ProfileTrait, 5)
			for _, t := range p.Traits {
				if t.Position >= 0 && t.Position < 5 {
					traits[t.Position] = t
				}
			}
			p.Traits = traits
			a.profServer, a.profKnown, a.profTop, a.profLoaded = p, known, top, true
			a.profDraft = p
			a.profDraft.Traits, a.profDraft.Games = slices.Clone(traits), slices.Clone(p.Games)
			a.profName.SetText(p.Name)
			a.profDesc.SetText(p.Description)
			for i, t := range traits {
				a.profTraits[i].SetText(t.Label)
			}
		})
		return err
	})
}

func (a *App) saveBar(save, reset *widget.Clickable, ok bool, onSave, onReset func()) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		if save.Clicked(gtx) && ok {
			onSave()
		}
		if reset.Clicked(gtx) {
			onReset()
		}
		return background(gtx, rgb(0x111214), 8, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.UniformInset(10).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, brightColor, font.Medium, 2, "Careful — you have unsaved changes!")
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, reset, func(gtx layout.Context) layout.Dimensions {
							return layout.Inset{Left: 8, Right: 16}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								return a.label(gtx, 14, brightColor, font.Medium, 1, "Reset")
							})
						})
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.button(gtx, save, "Save Changes")
					}),
				)
			})
		})
	}
}

func labToRGB(l, aa, bb float64) [3]float64 {
	y := (l + 16) / 116
	x, z := y+aa/500, y-bb/200
	f := func(t, n float64) float64 {
		if t*t*t > 0.008856 {
			return n * t * t * t
		}
		return n * (t - 16.0/116) / 7.787
	}
	X, Y, Z := f(x, 0.95047), f(y, 1), f(z, 1.08883)
	g := func(v float64) float64 {
		v = max(0, min(1, v))
		if v <= 0.0031308 {
			return 255 * 12.92 * v
		}
		return 255 * (1.055*math.Pow(v, 1/2.4) - 0.055)
	}
	return [3]float64{g(3.2404542*X - 1.5371385*Y - 0.4985314*Z), g(-0.969266*X + 1.8760108*Y + 0.041556*Z), g(0.0556434*X - 0.2040259*Y + 1.0572252*Z)}
}

func brighten(c [3]float64, amount float64) color.NRGBA {
	lin := func(v float64) float64 {
		v /= 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c[0]), lin(c[1]), lin(c[2])
	x, y, z := (0.4124564*r+0.3575761*g+0.1804375*b)/0.95047, 0.2126729*r+0.7151522*g+0.072175*b, (0.0193339*r+0.119192*g+0.9503041*b)/1.08883
	f := func(t float64) float64 {
		if t > 0.008856 {
			return math.Cbrt(t)
		}
		return 7.787*t + 16.0/116
	}
	fx, fy, fz := f(x), f(y), f(z)
	out := labToRGB(116*fy-16+18*amount, 500*(fx-fy), 200*(fy-fz))
	return color.NRGBA{uint8(math.Round(out[0])), uint8(math.Round(out[1])), uint8(math.Round(out[2])), 255}
}

func bannerPair(hex string) (color.NRGBA, color.NRGBA) {
	c, ok := hexRGB(hex)
	if !ok {
		c, _ = hexRGB("#2c2d32")
	}
	return color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255}, brighten(c, 1.75)
}

func gradientBox(gtx layout.Context, top, bottom color.NRGBA, size image.Point, radius int) {
	defer clip.UniformRRect(image.Rectangle{Max: size}, radius).Push(gtx.Ops).Pop()
	paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: top, Stop2: f32.Pt(0, float32(size.Y)), Color2: bottom}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

func (a *App) profileDirty() (map[string]any, bool) {
	s, d := a.profServer, a.profDraft
	change := map[string]any{}
	if name := a.profName.Text(); name != s.Name && name != "" {
		change["name"] = name
	}
	if desc := a.profDesc.Text(); desc != s.Description {
		change["description"] = desc
	}
	if d.Brand != s.Brand {
		change["brand_color_primary"], change["custom_banner"] = nilIf(d.Brand), nil
	}
	if d.Visibility != s.Visibility {
		change["visibility"] = d.Visibility
	}
	if !slices.Equal(d.Games, s.Games) {
		change["game_application_ids"] = d.Games
	}
	var traits []client.ProfileTrait
	for i := range d.Traits {
		t := d.Traits[i]
		t.Label, t.Position = a.profTraits[i].Text(), i
		if t.Label != "" {
			traits = append(traits, t)
		}
	}
	var before []client.ProfileTrait
	for i, t := range s.Traits {
		if t.Label != "" {
			t.Position = i
			before = append(before, t)
		}
	}
	if !slices.Equal(traits, before) {
		change["traits"] = traits
	}
	return change, len(change) > 0
}

func nilIf(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (a *App) emojiOf(t client.ProfileTrait) string {
	switch {
	case t.EmojiID != "":
		return emojiPicture(emojiInfo{id: t.EmojiID, name: t.EmojiName, animated: t.Animated})
	case t.EmojiName != "":
		return twemoji(t.EmojiName)
	}
	return ""
}

func (a *App) profilePage(gtx layout.Context, guild discord.GuildID, g *discord.Guild, add func(layout.Widget), gap func(int)) {
	a.profBar = nil
	if !a.profLoaded {
		return
	}
	d, c := &a.profDraft, a.client
	rule := func() {
		gap(24)
		add(func(gtx layout.Context) layout.Dimensions {
			s := image.Pt(gtx.Constraints.Max.X, 1)
			fill(gtx, menuEdge, s, 0)
			return layout.Dimensions{Size: s}
		})
		gap(24)
	}
	section := func(title, desc string) {
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Bold, 1, strings.ToUpper(title))
		})
		if desc != "" {
			gap(4)
			add(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 14, mutedColor, font.Normal, 4, desc) })
		}
		gap(8)
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return a.label(gtx, 14, textColor, font.Medium, 4, "Customize how your server appears in invite links and, if enabled, in Server Discovery and Announcement Channel messages")
	})
	gap(24)
	section("Name", "")
	add(func(gtx layout.Context) layout.Dimensions { return a.field(gtx, material.Editor(a.theme, &a.profName, "")) })
	rule()
	section("Icon", "We recommend an image of at least 512x512.")
	change, remove := a.part("profile/icon"), a.part("profile/noicon")
	if change.Clicked(gtx) {
		a.pickIcon(guild)
	}
	if remove.Clicked(gtx) {
		a.async(func() error { return c.ServerIcon(guild, nil) })
	}
	add(func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min = image.Point{}
				return a.button(gtx, change, "Change Server Icon")
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if g.Icon == "" {
					return layout.Dimensions{}
				}
				gtx.Constraints.Min = image.Point{}
				b := material.Button(a.theme, remove, "Remove Icon")
				b.Background, b.Color = activeColor, alertColor
				return b.Layout(gtx)
			}),
		)
	})
	rule()
	section("Banner", "")
	discoverable := slices.Contains(d.Features, "DISCOVERABLE")
	custom := discoverable && d.Banner != ""
	type swatch struct {
		key, hex string
		selected bool
		upload   bool
	}
	swatches := []swatch{{"default", "", !custom && d.Brand == "", false}}
	picked := false
	for _, b := range bannerColors {
		on := !custom && strings.EqualFold(d.Brand, b.color)
		picked = picked || on
		swatches = append(swatches, swatch{b.name, b.color, on, false})
	}
	swatches[0].selected = !custom && !picked
	if discoverable {
		swatches = append(swatches, swatch{"upload", "", custom, true})
	}
	add(func(gtx layout.Context) layout.Dimensions {
		width, gapPx := gtx.Constraints.Max.X, gtx.Dp(8)
		cols := max(1, (width+gapPx)/(gtx.Dp(100)+gapPx))
		cell := (width - gapPx*(cols-1)) / cols
		height := gtx.Dp(64)
		rows := (len(swatches) + cols - 1) / cols
		for i, s := range swatches {
			click := a.part("profile/banner/" + s.key)
			if click.Clicked(gtx) {
				if s.upload {
					a.pickBanner(guild)
				} else {
					d.Brand = s.hex
				}
			}
			func() {
				defer op.Offset(image.Pt(i%cols*(cell+gapPx), i/cols*(height+gapPx))).Push(gtx.Ops).Pop()
				size := image.Pt(cell, height)
				local := gtx
				local.Constraints = layout.Exact(size)
				clickable(local, click, func(gtx layout.Context) layout.Dimensions {
					top, bottom := bannerPair(s.hex)
					if s.upload {
						top, bottom = rgb(0x242429), rgb(0x242429)
					}
					gradientBox(gtx, top, bottom, size, gtx.Dp(8))
					outline(gtx, image.Rectangle{Max: size}, gtx.Dp(8))
					if s.upload {
						layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "PencilIcon", 20, brightColor) })
					}
					if s.selected {
						grow := gtx.Dp(4)
						defer op.Offset(image.Pt(-grow, -grow)).Push(gtx.Ops).Pop()
						r := image.Rectangle{Max: size.Add(image.Pt(2*grow, 2*grow))}
						paint.FillShape(gtx.Ops, accentColor, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
					}
					return layout.Dimensions{Size: size}
				})
			}()
		}
		return layout.Dimensions{Size: image.Pt(width, rows*height+(rows-1)*gapPx+gtx.Dp(4))}
	})
	rule()
	section("Traits", "Add up to 5 traits to show off your server’s interests and personality.")
	for i := range d.Traits {
		i := i
		pick, clear := a.part("profile/trait/emoji/"+strconv.Itoa(i)), a.part("profile/trait/clear/"+strconv.Itoa(i))
		if pick.Clicked(gtx) {
			a.profPicking, a.profPickAt = !a.profPicking || a.profPickAt != i, i
		}
		if clear.Clicked(gtx) {
			d.Traits[i] = client.ProfileTrait{}
			a.profTraits[i].SetText("")
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return background(gtx, railColor, 6, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Inset{Left: 10, Right: 10, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								dims := clickable(gtx, pick, func(gtx layout.Context) layout.Dimensions {
									size := image.Pt(gtx.Dp(28), gtx.Dp(28))
									gtx.Constraints = layout.Exact(size)
									if url := a.emojiOf(d.Traits[i]); url != "" {
										return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, url, "", 22, 0) })
									}
									return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "ReactionPlusIcon", 22, mutedColor) })
								})
								if a.profPicking && a.profPickAt == i {
									record := op.Record(gtx.Ops)
									size := a.emojiPickerAt(gtx, func(ch choice) {
										t := client.ProfileTrait{EmojiName: string(ch.API)}
										if name, id, ok := strings.Cut(string(ch.API), ":"); ok {
											t.EmojiName, t.EmojiID, t.Animated = name, id, strings.Contains(ch.URL, ".gif")
										}
										d.Traits[i].EmojiID, d.Traits[i].EmojiName, d.Traits[i].Animated = t.EmojiID, t.EmojiName, t.Animated
										a.profPicking = false
									})
									call := record.Stop()
									deferred := op.Record(gtx.Ops)
									offset := op.Offset(image.Pt(0, dims.Size.Y+gtx.Dp(4))).Push(gtx.Ops)
									call.Add(gtx.Ops)
									offset.Pop()
									_ = size
									op.Defer(gtx.Ops, deferred.Stop())
								}
								return dims
							}),
							layout.Rigid(layout.Spacer{Width: 8}.Layout),
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								e := material.Editor(a.theme, &a.profTraits[i], "")
								e.TextSize, e.Color = 15, textColor
								return e.Layout(gtx)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if a.profTraits[i].Text() == "" && d.Traits[i].EmojiName == "" {
									return layout.Dimensions{}
								}
								return clickable(gtx, clear, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "CircleXIcon", 18, mutedColor) })
							}),
						)
					})
				})
			})
		})
	}
	rule()
	section("Description", "How did your server get started? Why should people join?")
	add(func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.Y = gtx.Dp(100)
		return a.field(gtx, material.Editor(a.theme, &a.profDesc, "Tell the world a bit about this server."))
	})
	rule()
	section("Games", "What games does your server play?")
	add(func(gtx layout.Context) layout.Dimensions {
		return a.field(gtx, material.Editor(a.theme, &a.profGameFind, "Search for a game..."))
	})
	if q := strings.TrimSpace(a.profGameFind.Text()); q != a.profAsked {
		a.profAsked = q
		if q == "" {
			a.profFound = nil
		} else {
			a.async(func() error {
				found := c.SearchGames(q)
				a.post(func() {
					if strings.TrimSpace(a.profGameFind.Text()) == q {
						a.profFound = found
						for _, f := range found {
							a.profKnown[f.ID] = f
						}
					}
				})
				return nil
			})
		}
	}
	gameChip := func(id string, selected bool) layout.Widget {
		click := a.part("profile/game/" + id)
		if click.Clicked(gtx) {
			if selected {
				d.Games = slices.DeleteFunc(d.Games, func(s string) bool { return s == id })
			} else if len(d.Games) < 20 {
				d.Games = append(d.Games, id)
			}
		}
		return func(gtx layout.Context) layout.Dimensions {
			game := a.profKnown[id]
			return clickable(gtx, click, func(gtx layout.Context) layout.Dimensions {
				bg := railColor
				if selected {
					bg = activeColor
				}
				return background(gtx, bg, 6, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: 8, Right: 8, Top: 6, Bottom: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.avatar(gtx, game.IconURL(), game.Name, 20, 2) }),
							layout.Rigid(layout.Spacer{Width: 8}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								gtx.Constraints.Max.X = gtx.Dp(170)
								return a.label(gtx, 14, textColor, font.Medium, 1, game.Name)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								if !selected {
									return layout.Dimensions{}
								}
								return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return glyph(gtx, "XSmallIcon", 14, mutedColor) })
							}),
						)
					})
				})
			})
		}
	}
	chips := func(ids []string, selected bool) {
		if len(ids) == 0 {
			return
		}
		var list []layout.Widget
		for _, id := range ids {
			list = append(list, gameChip(id, selected))
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return wrapWidgets(gtx, spaced(list, 8))
			})
		})
	}
	var found []string
	for _, f := range a.profFound {
		if !slices.Contains(d.Games, f.ID) {
			found = append(found, f.ID)
		}
	}
	chips(found, false)
	chips(d.Games, true)
	var suggested []string
	for _, id := range a.profTop {
		if !slices.Contains(d.Games, id) {
			suggested = append(suggested, id)
		}
	}
	if len(suggested) > 0 {
		gap(16)
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Bold, 1, "Your Members Play")
		})
		chips(suggested, false)
	}
	rule()
	private := d.Visibility == 2
	toggle := a.switchRow(gtx, "profile/private", "Private Profile", "When enabled, only server members can view profile content. Non-members won't be able to see this content unless they have an invite.", private, func() {
		if discoverable {
			return
		}
		switch {
		case !private:
			d.Visibility = 2
		case a.profServer.Visibility == 3:
			d.Visibility = 3
		default:
			d.Visibility = 1
		}
	})
	add(toggle)
	if discoverable {
		gap(6)
		add(func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Normal, 3, "Discoverable servers cannot have their content hidden. You can change this setting in Access.")
		})
	}
	gap(80)
	body, dirty := a.profileDirty()
	if !dirty {
		return
	}
	save, reset := a.part("profile/save"), a.part("profile/revert")
	a.profBar = a.saveBar(save, reset, true, func() {
		a.async(func() error {
			err := c.SaveGuildProfile(guild, body)
			a.post(a.loadServerProfile)
			return err
		})
	}, a.loadServerProfile)
}

func spaced(list []layout.Widget, space int) []layout.Widget {
	out := make([]layout.Widget, len(list))
	for i, w := range list {
		w := w
		out[i] = func(gtx layout.Context) layout.Dimensions {
			dims := layout.Inset{Right: unit.Dp(space), Bottom: unit.Dp(space)}.Layout(gtx, w)
			return dims
		}
	}
	return out
}

func (a *App) pickBanner(guild discord.GuildID) {
	c := a.client
	go func() {
		file, err := a.explorer.ChooseFile(".png", ".jpg", ".jpeg", ".gif")
		if err != nil {
			return
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, 10<<20))
		if err == nil {
			err = c.SaveGuildProfile(guild, map[string]any{"custom_banner": "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)})
		}
		a.post(func() {
			if err != nil {
				a.chatError = err.Error()
				return
			}
			a.loadServerProfile()
		})
	}()
}

func (a *App) profilePreview(gtx layout.Context, guild discord.GuildID) layout.Dimensions {
	if !a.profLoaded {
		return layout.Dimensions{}
	}
	d := a.profDraft
	var card client.GuildCard
	card.Guild.ID, card.Guild.Name, card.Guild.Icon, card.Guild.Splash = guild, a.profName.Text(), d.Icon, d.Banner
	card.Description, card.Members, card.Online = a.profDesc.Text(), d.Members, d.Online
	for i, t := range d.Traits {
		if label := a.profTraits[i].Text(); label != "" {
			card.Traits = append(card.Traits, t.EmojiName+" "+label)
		}
	}
	for _, id := range d.Games {
		if g, ok := a.profKnown[id]; ok && g.IconURL() != "" {
			card.Icons = append(card.Icons, g.IconURL())
		}
	}
	top, bottom := bannerPair(d.Brand)
	return a.guildCardPanel(gtx, &card, gtx.Constraints.Max, false, nil, top, bottom)
}
