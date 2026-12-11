package ui

import (
	"image"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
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

func (a *App) previewCard(gtx layout.Context, file discord.Attachment, lang string) layout.Dimensions {
	url := string(file.URL)
	toggle, download := a.part("expand/"+url), a.part("download/"+url)
	if toggle.Clicked(gtx) {
		if a.openFiles == nil {
			a.openFiles = map[string]bool{}
		}
		a.openFiles[url] = !a.openFiles[url]
	}
	if download.Clicked(gtx) {
		openURL(url)
	}
	lines := strings.Split(strings.TrimRight(a.textFile(url), "\n"), "\n")
	limit := 6
	if a.openFiles[url] {
		limit = 100
	}
	text := strings.Join(lines[:min(len(lines), limit)], "\n")
	gtx.Constraints = layout.Constraints{Min: image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(480)), 0), Max: image.Pt(min(gtx.Constraints.Max.X, gtx.Dp(480)), gtx.Constraints.Max.Y)}
	return framed(gtx, menuEdge, rgb(0x222327), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(16).Layout(gtx, func(gtx layout.Context) layout.Dimensions { return a.codeText(gtx, 14, text, lang) })
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					arrow := "ChevronSmallDownIcon"
					if a.openFiles[url] {
						arrow = "ChevronSmallUpIcon"
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.glyphButton(gtx, toggle, arrow, "Expand", false)
						}),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							return a.twoLines(gtx, file.Filename, fileSize(file.Size), textColor)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return a.glyphButton(gtx, download, "DownloadIcon", "Download", false)
						}),
					)
				})
			}),
		)
	})
}
