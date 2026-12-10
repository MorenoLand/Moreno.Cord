package main

import (
	"log"
	"os"

	"gioui.org/app"

	"morenocord/client"
	"morenocord/ui"
	"morenocord/weblogin"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == weblogin.Flag {
		if err := weblogin.Run(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Moreno.Cord"), app.Decorated(false))
		w.Option(ui.WindowSize(client.LoadToken() != "")...)
		if err := ui.Run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}
