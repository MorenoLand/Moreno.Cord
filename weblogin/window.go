//go:build windows

package weblogin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy, wmSize         = 0x0002, 0x0005
	overlappedWindow          = 0x00CF0000 | 0x10000000
	useDefault                = 0x80000000
	width, height     uintptr = 960, 700
)

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	registerClass    = user32.NewProc("RegisterClassExW")
	createWindow     = user32.NewProc("CreateWindowExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	showWindow       = user32.NewProc("ShowWindow")
	loadIcon         = user32.NewProc("LoadIconW")
)

type windowClass struct {
	size, style                        uint32
	proc                               uintptr
	classExtra, windowExtra            int32
	instance, icon, cursor, background windows.Handle
	menu, name                         *uint16
	smallIcon                          windows.Handle
}

type message struct {
	window         windows.HWND
	id             uint32
	wparam, lparam uintptr
	time           uint32
	x, y           int32
}

func Run(args []string) error {
	runtime.LockOSThread()
	go func() {
		io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}()
	path, err := dataPath()
	if err != nil {
		return err
	}
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &instance); err != nil {
		return err
	}
	chromium := edge.NewChromium()
	chromium.DataPath = path
	name, title := windows.StringToUTF16Ptr("MorenoCordLogin"), windows.StringToUTF16Ptr("Discord Login")
	ready := false
	icon, _, _ := loadIcon.Call(uintptr(instance), 1)
	class := windowClass{instance: instance, icon: windows.Handle(icon), smallIcon: windows.Handle(icon), name: name, proc: windows.NewCallback(func(window, id, wparam, lparam uintptr) uintptr {
		switch {
		case id == wmDestroy:
			postQuitMessage.Call(0)
		case id == wmSize && ready:
			chromium.Resize()
		}
		r, _, _ := defWindowProc.Call(window, id, wparam, lparam)
		return r
	})}
	class.size = uint32(unsafe.Sizeof(class))
	registerClass.Call(uintptr(unsafe.Pointer(&class)))
	w, h := width, height
	if len(args) == 2 {
		w, h = 440, 660
	}
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), overlappedWindow, useDefault, useDefault, w, h, 0, 0, uintptr(instance), 0)
	if window == 0 {
		return err
	}
	sent := false
	deliver := func(value string) {
		sent = true
		showWindow.Call(window, 0)
		fmt.Println(prefix + value)
		postQuitMessage.Call(0)
	}
	chromium.MessageCallback = func(value string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		if !sent && len(args) == 2 && value != "" {
			deliver(value)
		}
	}
	chromium.WebResourceRequestedCallback = func(request *edge.ICoreWebView2WebResourceRequest, event *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		uri, err := request.GetUri()
		if err == nil && len(args) == 2 && uri == captchaURL {
			if response, err := chromium.Environment().CreateWebResourceResponse(nil, 200, "OK", "Content-Type: text/html; charset=utf-8"); err == nil {
				event.PutResponse(response)
				response.Release()
			}
			return
		}
		if sent || len(args) == 2 || err != nil || !strings.HasPrefix(uri, "https://discord.com/api/") {
			return
		}
		headers, err := request.GetHeaders()
		if err != nil {
			return
		}
		defer headers.Release()
		if token, err := headers.GetHeader("Authorization"); err == nil && len(token) > 16 && !strings.ContainsAny(token, " \t\r\n") {
			deliver(token)
		}
	}
	if !chromium.Embed(window) {
		return errors.New("the WebView2 runtime is not available")
	}
	ready = true
	chromium.Resize()
	chromium.AddWebResourceRequestedFilter("https://discord.com/api/*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	chromium.AddWebResourceRequestedFilter(captchaURL, edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	if len(args) == 2 {
		chromium.Init(captchaScript(args[0], args[1]))
		chromium.Navigate(captchaURL)
	} else {
		chromium.Navigate("https://discord.com/login")
	}
	var m message
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return nil
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&m)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

const captchaURL = "https://discord.com/moreno-captcha"

func captchaScript(sitekey, rqdata string) string {
	values, _ := json.Marshal([]string{sitekey, rqdata})
	return `(() => {
  if (window !== window.top || location.pathname !== "/moreno-captcha") return;
  const [sitekey, rqdata] = ` + string(values) + `;
  addEventListener("DOMContentLoaded", () => {
    document.body.innerHTML = "<div id=captcha></div>";
    document.body.style.cssText = "margin:0;height:100vh;display:flex;justify-content:center;align-items:center;background:#313338";
    window.onCaptcha = () => {
      const id = hcaptcha.render("captcha", { sitekey, theme: "dark", callback: token => window.chrome.webview.postMessage(token) });
      if (rqdata) hcaptcha.setData(id, { rqdata });
    };
    const script = document.createElement("script");
    script.src = "https://js.hcaptcha.com/1/api.js?onload=onCaptcha&render=explicit";
    document.head.appendChild(script);
  });
})();`
}
