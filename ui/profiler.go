package ui

import (
	"net/http"
	_ "net/http/pprof"
	"os"
)

func init() {
	if addr := os.Getenv("MORENOCORD_PPROF"); addr != "" {
		go http.ListenAndServe(addr, nil)
	}
}
