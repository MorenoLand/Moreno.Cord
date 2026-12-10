package ui

import (
	"time"

	"morenocord/rpc"
)

func (a *App) startPresence() {
	if a.presenceServer != nil {
		return
	}
	c := a.client
	a.activity.mu.Lock()
	a.activity.client, a.activity.sent = c, ""
	a.activity.mu.Unlock()
	a.startScan()
	server, err := rpc.Listen(c.RPCUser(), c.ResolveActivity, func(list []map[string]any) {
		a.activity.mu.Lock()
		ended := len(a.activity.rpc) > 0 && len(list) == 0
		a.activity.rpc = list
		if ended {
			a.activity.sent = "rpc"
		}
		a.activity.mu.Unlock()
		a.activity.publish()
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

func (a *App) startScan() {
	if a.stopScan != nil {
		return
	}
	stop := make(chan struct{})
	a.stopScan = stop
	a.syncGames()
	go func() {
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				a.activity.scan()
			}
		}
	}()
}

func (a *App) stopPresence() {
	if a.stopScan != nil {
		close(a.stopScan)
		a.stopScan = nil
	}
	a.activity.mu.Lock()
	a.activity.client, a.activity.rpc = nil, nil
	a.activity.mu.Unlock()
	if server := a.presenceServer; server != nil {
		a.presenceServer = nil
		go server.Close()
	}
}
