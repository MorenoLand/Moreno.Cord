package main

import (
	"log"
	"os"
	"strings"

	"gioui.org/app"

	"morenocord/captcha"
	"morenocord/client"
	"morenocord/ui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == captcha.Flag {
		if err := captcha.Run(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	link := ""
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "discord://") {
			link = arg
		}
	}
	if link != "" && forwardLink(link) {
		return
	}
	registerScheme()
	go serveLinks()
	if link != "" {
		ui.Links <- link
	}
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Moreno.Cord"), app.Decorated(false))
		w.Option(ui.WindowSize(client.SavedToken() != "")...)
		if err := ui.Run(w); err != nil {
			log.Fatal(err)
		}
		quit()
	}()
	app.Main()
}
