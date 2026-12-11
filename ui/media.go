package ui

import (
	"image/color"
	"math"

	"errors"
	"gioui.org/f32"
	"gioui.org/op/paint"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"

	"image"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/x/explorer"
	"github.com/diamondburned/arikawa/v3/discord"
)

type mediaRef struct{ link, name, kind string }

var (
	stillExt = regexp.MustCompile(`(?i)\.(png|jpe?g|webp|avif|bmp|svg)$`)
	mediaExt = regexp.MustCompile(`(?i)\.(png|jpe?g|webp|avif|bmp|svg|gif|mp4|webm|mov)$`)
)

func classify(link string) string {
	u, err := url.Parse(link)
	switch {
	case err != nil:
		return ""
	case u.Hostname() == "cdn.discordapp.com" && stillExt.MatchString(u.Path):
		return "image"
	case mediaExt.MatchString(u.Path):
		return "media"
	}
	return "link"
}

func newMedia(link, name string) *mediaRef {
	return &mediaRef{link: link, name: name, kind: classify(link)}
}

func (a *App) mediaPress(gtx layout.Context, size image.Point, ref *mediaRef) {
	if a.mediaTags == nil {
		a.mediaTags = map[string]*mediaRef{}
	}
	tag := a.mediaTags[ref.link]
	if tag == nil {
		tag = ref
		a.mediaTags[ref.link] = tag
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.pressedMedia = ref
		}
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
}

func emojiName(file string) string {
	base := strings.TrimSuffix(file, path.Ext(file))
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, base)
	for len(name) < 2 {
		name += "_"
	}
	return name[:min(len(name), 32)]
}

func (a *App) emojiUploadRows(gtx layout.Context, list *menuList) {
	ref, c := a.menuMedia, a.client
	if ref == nil {
		return
	}
	name := ref.name
	if name == "" {
		name = path.Base(strings.SplitN(ref.link, "?", 2)[0])
	}
	guilds, err := c.Cabinet.Guilds()
	if err != nil {
		return
	}
	for _, g := range guilds {
		if !c.GuildPermissions(g.ID).Has(discord.PermissionManageEmojisAndStickers) && !c.GuildPermissions(g.ID).Has(1<<43) {
			continue
		}
		list.row(gtx, "upload/"+g.ID.String(), g.Name, "", "", false, func() {
			a.message, a.submenu = nil, 0
			a.async(func() error { return c.CloneEmoji(g.ID, emojiName(name), ref.link) })
		})
	}
}

func (a *App) saveImage(ref *mediaRef) {
	name := ref.name
	if name == "" {
		name = path.Base(strings.SplitN(ref.link, "?", 2)[0])
	}
	link := ref.link
	go func() {
		data, err := download(link)
		if err == nil {
			var w io.WriteCloser
			if w, err = a.explorer.CreateFile(name); err == nil {
				_, err = w.Write(data)
				err = errors.Join(err, w.Close())
			}
		}
		if err != nil && !errors.Is(err, explorer.ErrUserDecline) {
			a.post(func() { a.chatError = err.Error() })
		}
	}()
}

func (a *App) viewerPress(gtx layout.Context, size, origin image.Point) {
	tag := &a.viewCtx
	for {
		e, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press})
		if !ok {
			break
		}
		if e, ok := e.(pointer.Event); ok && e.Buttons.Contain(pointer.ButtonSecondary) {
			a.viewCtx, a.viewCtxAt, a.viewMenu = true, origin.Add(e.Position.Round()), false
		}
	}
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, tag)
}

func (a *App) viewerContext(gtx layout.Context, size image.Point) {
	if !a.viewCtx || a.viewURL == "" {
		a.viewCtx = false
		return
	}
	shade := a.part("viewer/ctx/shade")
	if shade.Clicked(gtx) {
		a.viewCtx = false
		gtx.Execute(op.InvalidateCmd{})
		return
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	link := a.viewURL
	var ref *mediaRef
	if a.viewFile != nil && a.viewFile.Filename != "" {
		ref = newMedia(link, a.viewFile.Filename)
	} else {
		ref = newMedia(link, "")
	}
	list := &menuList{a: a, scope: "viewerctx/"}
	done := func(f func()) func() { return func() { a.viewCtx = false; f() } }
	list.row(gtx, "save", "Save image as", "", "", false, done(func() { a.saveImage(ref) }))
	list.row(gtx, "copy", "Copy image", "", "", false, done(func() { a.copyImage(link) }))
	list.row(gtx, "link", "Copy image link", "", "", false, done(func() {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(link))})
	}))
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(gtx.Dp(260), size.Y)}
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Dp(200)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list.parts...)
		})
	})
	call := record.Stop()
	at := a.viewCtxAt
	at.X, at.Y = min(at.X, size.X-dims.Size.X-gtx.Dp(8)), min(at.Y, size.Y-dims.Size.Y-gtx.Dp(8))
	defer op.Offset(at).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func squircleCorner(gtx layout.Context, r int, outside, edge color.NRGBA) {
	var path clip.Path
	path.Begin(gtx.Ops)
	path.MoveTo(f32.Pt(0, 0))
	path.LineTo(f32.Pt(float32(r), 0))
	const steps = 24
	var curve []f32.Point
	for i := 0; i <= steps; i++ {
		t := float64(i) / steps * math.Pi / 2
		dx, dy := float64(r)*math.Pow(math.Cos(t), 0.4), float64(r)*math.Pow(math.Sin(t), 0.4)
		p := f32.Pt(float32(float64(r)-dx), float32(float64(r)-dy))
		curve = append(curve, p)
	}
	for i := len(curve) - 1; i >= 0; i-- {
		path.LineTo(curve[i])
	}
	path.Close()
	paint.FillShape(gtx.Ops, outside, clip.Outline{Path: path.End()}.Op())
	var line clip.Path
	line.Begin(gtx.Ops)
	line.MoveTo(curve[0])
	for _, p := range curve[1:] {
		line.LineTo(p)
	}
	paint.FillShape(gtx.Ops, edge, clip.Stroke{Path: line.End(), Width: float32(max(gtx.Dp(1), 1))}.Op())
}
