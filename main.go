package main

import (
	"log"

	"gioui.org/app"

	"morenocord/client"
	"morenocord/ui"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Moreno.Cord"), app.Decorated(false))
		w.Option(ui.WindowSize(client.LoadToken() != "")...)
		if err := ui.Run(w); err != nil {
			log.Fatal(err)
		}
		quit()
	}()
	app.Main()
}
