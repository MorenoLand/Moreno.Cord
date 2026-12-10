package ui

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"morenocord/client"
)

type game struct {
	Path, Name string
	Off        bool
}

type presence struct {
	mu      sync.Mutex
	client  *client.Client
	rpc     []map[string]any
	games   []game
	share   bool
	current string
	since   int64
	sent    string
}

type gameEdit struct {
	path    string
	editor  widget.Editor
	picking bool
	choices []game
	saved   string
	until   time.Time
}

func (p *presence) publish() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.client == nil {
		return
	}
	list := slices.Clone(p.rpc)
	mark := ""
	if i := slices.IndexFunc(p.games, func(g game) bool { return g.Path == p.current && !g.Off }); i >= 0 && p.share && len(list) == 0 {
		list = append(list, map[string]any{"name": p.games[i].Name, "type": 0, "timestamps": map[string]any{"start": p.since}})
		mark = p.games[i].Name + p.current
	}
	if len(p.rpc) == 0 && mark == p.sent {
		return
	}
	p.sent = mark
	c := p.client
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		c.SetActivities(ctx, list)
	}()
}

func (p *presence) scan() {
	running := runningPaths()
	p.mu.Lock()
	next := ""
	if i := slices.IndexFunc(p.games, func(g game) bool { return !g.Off && running[strings.ToLower(g.Path)] }); i >= 0 {
		next = p.games[i].Path
	}
	if next != p.current {
		p.current, p.since = next, time.Now().UnixMilli()
	}
	p.mu.Unlock()
	p.publish()
}

func (p *presence) playing() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.current
}

func (a *App) syncGames() {
	a.activity.mu.Lock()
	a.activity.games, a.activity.share = slices.Clone(a.prefs.Games), a.client != nil && a.synced(client.Setting{Section: 11, Field: 3}, 1) != 0
	a.activity.mu.Unlock()
	go a.activity.scan()
}

func (a *App) gameRows(gtx layout.Context, v *settingsView) {
	add := v.add
	edit := &a.gameEdit
	for {
		ev, ok := edit.editor.Update(gtx)
		if !ok {
			break
		}
		if submit, ok := ev.(widget.SubmitEvent); ok {
			if i := slices.IndexFunc(a.prefs.Games, func(g game) bool { return g.Path == edit.path }); i >= 0 && strings.TrimSpace(submit.Text) != "" {
				a.prefs.Games[i].Name = strings.TrimSpace(submit.Text)
				a.prefs.save()
				a.syncGames()
				edit.saved, edit.until = edit.path, gtx.Now.Add(1200*time.Millisecond)
			}
			edit.path = ""
		}
	}
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	current := a.activity.playing()
	entry := func(section string, i int, g game, removable bool) layout.Widget {
		id := section + g.Path
		name, toggle, remove := a.part("game/name/"+id), a.part("game/toggle/"+id), a.part("game/remove/"+id)
		if name.Clicked(gtx) {
			edit.path = g.Path
			edit.editor.SingleLine, edit.editor.Submit = true, true
			edit.editor.SetText(g.Name)
			gtx.Execute(key.FocusCmd{Tag: &edit.editor})
		}
		if toggle.Clicked(gtx) {
			a.prefs.Games[i].Off = !g.Off
			a.prefs.save()
			a.syncGames()
		}
		if remove.Clicked(gtx) {
			a.post(func() {
				a.prefs.Games = slices.DeleteFunc(a.prefs.Games, func(other game) bool { return other.Path == g.Path })
				a.prefs.save()
				a.syncGames()
			})
		}
		state := g.Path
		if g.Path == current {
			state = "Now playing!"
		}
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if edit.path == g.Path {
								return a.field(gtx, material.Editor(a.theme, &edit.editor, ""))
							}
							return clickable(gtx, name, func(gtx layout.Context) layout.Dimensions {
								label := func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 15, brightColor, font.Bold, 1, g.Name) }
								if edit.saved == g.Path && gtx.Now.Before(edit.until) {
									gtx.Execute(op.InvalidateCmd{At: edit.until})
									return background(gtx, savedColor, 4, label)
								}
								return label(gtx)
							})
						}),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 13, mutedColor, font.Normal, 1, state) }),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !removable {
						return layout.Dimensions{}
					}
					return layout.Inset{Right: 12}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return clickable(gtx, remove, func(gtx layout.Context) layout.Dimensions { return a.label(gtx, 16, mutedColor, font.Normal, 1, "✕") })
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return clickable(gtx, toggle, func(gtx layout.Context) layout.Dimensions { return pill(gtx, !g.Off) })
				}),
			)
		}
	}
	a.section(v, "Current Game")
	if i := slices.IndexFunc(a.prefs.Games, func(g game) bool { return g.Path == current }); i >= 0 {
		add(entry("current/", i, a.prefs.Games[i], false))
	} else {
		add(a.described("No game detected", ""))
	}
	if gamesSupported {
		more := a.part("game/add")
		if more.Clicked(gtx) {
			edit.picking = !edit.picking
			if edit.picking {
				edit.choices = openWindows()
			}
		}
		add(func(gtx layout.Context) layout.Dimensions {
			return clickable(gtx, more, func(gtx layout.Context) layout.Dimensions {
				return a.label(gtx, 13, linkColor, font.Medium, 1, "Not seeing your game? Add it!")
			})
		})
		if edit.picking {
			for _, choice := range edit.choices {
				if slices.ContainsFunc(a.prefs.Games, func(g game) bool { return g.Path == choice.Path }) {
					continue
				}
				click := a.part("game/pick/" + choice.Path)
				if click.Clicked(gtx) {
					edit.picking = false
					a.prefs.Games = append(a.prefs.Games, choice)
					a.prefs.save()
					a.syncGames()
				}
				add(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return a.row(gtx, click, false, func(gtx layout.Context) layout.Dimensions {
						return a.label(gtx, 14, textColor, font.Normal, 1, choice.Name)
					})
				})
			}
		}
	}
	a.section(v, "Added Games")
	if len(a.prefs.Games) == 0 {
		add(a.described("", "No games added"))
	}
	for i, g := range a.prefs.Games {
		add(entry("added/", i, g, true))
	}
}
