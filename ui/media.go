package ui

import (
	"errors"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"

	"image"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/x/explorer"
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
