package ui

import (
	"image"
	"image/color"
	"io"
	"net/http"
	"path"
	"slices"
	"strconv"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/diamondburned/arikawa/v3/discord"
)

var previewTypes = strings.Fields("txt text log ini conf cfg def list md json js mjs ts c cc cpp cxx h hpp cs go py rb rs java lua php sh bat ps1 html htm xml css yml yaml toml csv sql")

func previewKind(file discord.Attachment) (string, bool) {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(file.Filename)), ".")
	return ext, slices.Contains(previewTypes, ext)
}

func (a *App) textFile(url string) string {
	if text, ok := a.fileText[url]; ok {
		return text
	}
	if a.fileText == nil {
		a.fileText = map[string]string{}
	}
	a.fileText[url] = ""
	go func() {
		request, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return
		}
		request.Header.Set("Range", "bytes=0-50000")
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return
		}
		defer response.Body.Close()
		data, err := io.ReadAll(io.LimitReader(response.Body, 50000))
		if err != nil || response.StatusCode >= 300 {
			return
		}
		text := strings.ReplaceAll(strings.ToValidUTF8(string(data), ""), "\r", "")
		a.post(func() { a.fileText[url] = text })
	}()
	return ""
}

func (a *App) wrapCode(gtx layout.Context, size unit.Sp, code string, width int) string {
	record := op.Record(gtx.Ops)
	local := gtx
	local.Constraints = layout.Constraints{Max: image.Pt(1<<20, 1<<20)}
	l := material.Label(a.theme, size, strings.Repeat("0", 100))
	l.Font = font.Font{Typeface: "Go Mono"}
	dims := l.Layout(local)
	record.Stop()
	columns := max(width*100/max(dims.Size.X, 1), 8)
	var out []string
	for _, line := range strings.Split(code, "\n") {
		runes := []rune(line)
		for len(runes) > columns {
			cut := columns
			for i := columns; i > columns/2; i-- {
				if runes[i] == ' ' {
					cut = i + 1
					break
				}
			}
			out, runes = append(out, string(runes[:cut])), runes[cut:]
		}
		out = append(out, string(runes))
	}
	return strings.Join(out, "\n")
}

type previewState struct {
	expanded, noWrap, raw bool
	lang, pop             string
	list, across, langs   widget.List
}

func (a *App) previewState(url, lang string) *previewState {
	if a.openFiles == nil {
		a.openFiles = map[string]*previewState{}
	}
	if a.openFiles[url] == nil {
		p := &previewState{lang: lang}
		p.list.Axis, p.langs.Axis = layout.Vertical, layout.Vertical
		a.openFiles[url] = p
	}
	return a.openFiles[url]
}

func (a *App) previewBody(gtx layout.Context, p *previewState, url, text string) layout.Dimensions {
	if p.lang == "md" && !p.raw {
		return a.flow(gtx, 14, 18, 0, markdown(a.client, discord.Message{Content: text}, url, nil), nil, nil)
	}
	if !p.noWrap {
		return a.codeText(gtx, 14, text, p.lang)
	}
	return material.List(a.theme, &p.across).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		gtx.Constraints = layout.Constraints{Max: image.Pt(1<<20, gtx.Constraints.Max.Y)}
		return a.codeText(gtx, 14, text, p.lang)
	})
}

func (a *App) previewCard(gtx layout.Context, file discord.Attachment, lang string) layout.Dimensions {
	url := string(file.URL)
	p := a.previewState(url, lang)
	toggle, full, language, more := a.part("expand/"+url), a.part("full/"+url), a.part("lang/"+url), a.part("more/"+url)
	if toggle.Clicked(gtx) {
		p.expanded = !p.expanded
		gtx.Execute(op.InvalidateCmd{})
	}
	if full.Clicked(gtx) {
		a.fullFile = &file
		gtx.Execute(op.InvalidateCmd{})
	}
	for button, name := range map[*widget.Clickable]string{language: "lang", more: "more"} {
		if button.Clicked(gtx) {
			if p.pop == name {
				name = ""
			}
			p.pop = name
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	data := a.textFile(url)
	lines := strings.Split(strings.TrimRight(data, "\n"), "\n")
	limit := 6
	if p.expanded {
		limit = 100
	}
	text, note := strings.Join(lines[:min(len(lines), limit)], "\n"), ""
	left, rest := len(lines)-limit, int(file.Size)-len(data)
	switch {
	case data == "":
	case rest > 0 && p.expanded:
		note = "\n... (" + fileSize(uint64(rest)) + " left)"
	case left > 0 && p.expanded:
		note = "\n... (" + strconv.Itoa(left) + " lines left)"
	case left > 0:
		note = "... (" + strconv.Itoa(left) + " lines left)"
	}
	if note != "" {
		text += "\n" + strings.TrimPrefix(note, "\n")
	}
	width := min(gtx.Constraints.Max.X, gtx.Dp(480))
	gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Constraints.Max.Y)}
	return framed(gtx, menuEdge, rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return background(gtx, chatColor, 7, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						height := gtx.Dp(122)
						if p.expanded {
							height = 1 << 20
						}
						gtx.Constraints.Max.Y, gtx.Constraints.Min.Y = height, 0
						return material.List(a.theme, &p.list).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
							return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.previewBody(gtx, p, url, text) })
						})
					})
				})
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					icon := func(c *widget.Clickable, name, tip string, active bool) layout.FlexChild {
						return layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.glyphButton(gtx, c, name, tip, active) })
					}
					var parts []layout.FlexChild
					if len(lines) > 6 {
						arrow, tip := "ChevronSmallDownIcon", "Expand ("
						if p.expanded {
							arrow, tip = "ChevronSmallUpIcon", "Collapse ("
						}
						parts = append(parts, icon(toggle, arrow, tip+strconv.Itoa(len(lines))+" lines)", false), layout.Rigid(layout.Spacer{Width: 8}.Layout))
					}
					parts = append(parts,
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.twoLines(gtx, file.Filename, fileSize(file.Size), textColor)
						}),
						icon(language, "AngleBracketsIcon", "Change language", p.pop == "lang"),
						icon(full, "MaximizeIcon", "View whole file", false),
						icon(more, "MoreHorizontalIcon", "More", p.pop == "more"),
					)
					dims := layout.Flex{Alignment: layout.Middle}.Layout(gtx, parts...)
					if p.pop != "" {
						a.previewPopout(gtx, p, url, dims.Size.X)
					}
					return dims
				})
			}),
		)
	})
}

func (a *App) previewPopout(gtx layout.Context, p *previewState, url string, right int) {
	list := &menuList{a: a, scope: "preview/" + url + "/"}
	if p.pop == "lang" {
		for _, name := range previewTypes {
			list.row(gtx, name, name, "", radioMark(p.lang == name), false, func() { p.lang, p.pop = name, "" })
		}
	} else {
		list.row(gtx, "download", "Download", "", "", false, func() { p.pop = ""; openURL(url) })
		list.row(gtx, "wrap", "Word Wrap", "", checkMark(!p.noWrap), false, func() { p.noWrap, p.pop = !p.noWrap, "" })
		if p.lang == "md" {
			list.row(gtx, "markdown", "Render Markdown", "", checkMark(!p.raw), false, func() { p.raw, p.pop = !p.raw, "" })
		}
	}
	width := gtx.Dp(180)
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Dp(260))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, menuColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(6).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			return material.List(a.theme, &p.langs).Layout(gtx, len(list.parts), func(gtx layout.Context, i int) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list.parts[i])
			})
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(right-dims.Size.X, -dims.Size.Y-gtx.Dp(4))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
}

func (a *App) fileView(gtx layout.Context) layout.Dimensions {
	if a.fullFile == nil {
		return layout.Dimensions{}
	}
	size, file := gtx.Constraints.Max, *a.fullFile
	url := string(file.URL)
	shade, card, closing, download := a.part("fullfile/shade"), a.part("fullfile/card"), a.part("fullfile/close"), a.part("fullfile/download")
	card.Clicked(gtx)
	if shade.Clicked(gtx) || closing.Clicked(gtx) {
		a.fullFile = nil
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	if download.Clicked(gtx) {
		openURL(url)
	}
	lang, _ := previewKind(file)
	p := a.previewState(url+"#full", lang)
	if inline := a.openFiles[url]; inline != nil {
		p.lang, p.noWrap, p.raw = inline.lang, inline.noWrap, inline.raw
	}
	shade.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		fill(gtx, color.NRGBA{A: 180}, size, 0)
		return layout.Dimensions{Size: size}
	})
	box := image.Pt(size.X*4/5, size.Y*4/5)
	defer op.Offset(image.Pt((size.X-box.X)/2, (size.Y-box.Y)/2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(box)
	card.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return framed(gtx, menuEdge, rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = gtx.Constraints.Max
					return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return material.List(a.theme, &p.list).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
							return a.previewBody(gtx, p, url, a.textFile(url))
						})
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
								return a.twoLines(gtx, file.Filename, fileSize(file.Size), textColor)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.glyphButton(gtx, download, "DownloadIcon", "Download", false)
							}),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return a.glyphButton(gtx, closing, "XSmallIcon", "Close", false)
							}),
						)
					})
				}),
			)
		})
	})
	return layout.Dimensions{Size: size}
}
