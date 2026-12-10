package ui

import (
	"context"
	"time"

	"morenocord/rpc"
)

func (a *App) startPresence() {
	if a.presenceServer != nil {
		return
	}
	c := a.client
	server, err := rpc.Listen(c.RPCUser(), c.ResolveActivity, func(list []map[string]any) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		c.SetActivities(ctx, list)
	})
	if err != nil {
		session := a.session
		time.AfterFunc(15*time.Second, func() {
			a.post(func() {
				if session == a.session && a.client == c {
					a.startPresence()
				}
			})
		})
		return
	}
	a.presenceServer = server
}

func (a *App) stopPresence() {
	if server := a.presenceServer; server != nil {
		a.presenceServer = nil
		go server.Close()
	}
}
