package ui

import (
	"net/url"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

var Links = make(chan string, 8)

func (a *App) listenLinks() {
	go func() {
		for raw := range Links {
			a.openLink(raw, 0)
		}
	}()
}

func (a *App) openLink(raw string, tries int) {
	a.post(func() {
		if a.client == nil || !a.guild.IsValid() && a.channels == nil && tries < 40 {
			if tries < 40 {
				time.AfterFunc(time.Second, func() { a.openLink(raw, tries+1) })
			}
			return
		}
		u, err := url.Parse(raw)
		if err != nil {
			return
		}
		segs := strings.Split(strings.Trim(u.Host+u.Path, "/"), "/")
		if len(segs) > 0 && (segs[0] == "-" || segs[0] == "app") {
			segs = segs[1:]
		}
		if len(segs) == 0 || segs[0] == "" {
			return
		}
		switch {
		case segs[0] == "channels" && len(segs) > 1:
			a.follow("https://discord.com/channels/" + strings.Join(segs[1:], "/"))
		case (segs[0] == "users" || segs[0] == "user") && len(segs) > 1:
			if id, err := discord.ParseSnowflake(segs[1]); err == nil {
				a.showProfile(discord.UserID(id))
			}
		case segs[0] == "invite" && len(segs) > 1:
			code := segs[1]
			a.dialog("Join Server", []client.Component{{Type: 10, Content: "Join the server from invite " + code + "?"}}, func(map[string]string) {
				c := a.client
				a.async(func() error { return c.JoinServer(code, a.solveCaptcha) })
			})
			a.submitText = "Join Server"
		case segs[0] == "open" && strings.HasPrefix(u.Fragment, "http"):
			a.follow(u.Fragment)
		}
	})
}
