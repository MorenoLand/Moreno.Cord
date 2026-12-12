package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"gioui.org/layout"
)

func (a *App) guarded(gtx layout.Context) {
	defer func() {
		if r := recover(); r != nil {
			os.MkdirAll(filepath.Dir(prefsPath()), 0o700)
			os.WriteFile(filepath.Join(filepath.Dir(prefsPath()), "crash.log"), fmt.Appendf(nil, "%s\n%v\n%s", time.Now().Format(time.RFC3339), r, debug.Stack()), 0o600)
			panic(r)
		}
	}()
	a.layout(gtx)
}
