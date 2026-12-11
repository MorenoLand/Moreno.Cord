//go:build windows

package captcha

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"runtime"
	"strconv"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy, wmSize, wmTimer = 0x0002, 0x0005, 0x0113
	childWindow                = 0x40000000 | 0x10000000 | 0x04000000
	clipChildren               = 0x02000000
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
	moveWindow       = user32.NewProc("MoveWindow")
	clientRect       = user32.NewProc("GetClientRect")
	setTimer         = user32.NewProc("SetTimer")
	getLong          = user32.NewProc("GetWindowLongPtrW")
	setLong          = user32.NewProc("SetWindowLongPtrW")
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
	if len(args) != 3 {
		return errors.New("captcha arguments missing")
	}
	number, err := strconv.ParseUint(args[0], 10, 64)
	if err != nil {
		return err
	}
	parent := uintptr(number)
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
	name := windows.StringToUTF16Ptr("MorenoCordCaptcha")
	ready, challenge, placed := false, false, image.Rectangle{}
	place := func(window uintptr) {
		var r windows.Rect
		clientRect.Call(parent, uintptr(unsafe.Pointer(&r)))
		next := Place(parent, image.Pt(int(r.Right), int(r.Bottom)), challenge)
		if next != placed {
			placed = next
			moveWindow.Call(window, uintptr(next.Min.X), uintptr(next.Min.Y), uintptr(next.Dx()), uintptr(next.Dy()), 1)
		}
	}
	class := windowClass{instance: instance, name: name, proc: windows.NewCallback(func(window, id, wparam, lparam uintptr) uintptr {
		switch {
		case id == wmDestroy:
			postQuitMessage.Call(0)
		case id == wmTimer:
			place(window)
		case id == wmSize && ready:
			chromium.Resize()
		}
		r, _, _ := defWindowProc.Call(window, id, wparam, lparam)
		return r
	})}
	class.size = uint32(unsafe.Sizeof(class))
	registerClass.Call(uintptr(unsafe.Pointer(&class)))
	index := -16
	style, _, _ := getLong.Call(parent, uintptr(index))
	setLong.Call(parent, uintptr(index), style|clipChildren)
	window, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(name)), 0, childWindow, 0, 0, 1, 1, parent, 0, uintptr(instance), 0)
	if window == 0 {
		return err
	}
	place(window)
	setTimer.Call(window, 1, 200, 0)
	sent := false
	deliver := func(value string) {
		sent = true
		showWindow.Call(window, 0)
		fmt.Println(prefix + value)
		postQuitMessage.Call(0)
	}
	chromium.MessageCallback = func(value string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		switch {
		case value == "challenge:open" || value == "challenge:close":
			challenge = value == "challenge:open"
			place(window)
		case !sent && value != "":
			deliver(value)
		}
	}
	chromium.WebResourceRequestedCallback = func(request *edge.ICoreWebView2WebResourceRequest, event *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		if uri, err := request.GetUri(); err == nil && uri == captchaURL {
			if response, err := chromium.Environment().CreateWebResourceResponse(nil, 200, "OK", "Content-Type: text/html; charset=utf-8"); err == nil {
				event.PutResponse(response)
				response.Release()
			}
		}
	}
	if !chromium.Embed(window) {
		return errors.New("the WebView2 runtime is not available")
	}
	ready = true
	chromium.Resize()
	chromium.AddWebResourceRequestedFilter(captchaURL, edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	chromium.Init(captchaScript(args[1], args[2]))
	chromium.Navigate(captchaURL)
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
    document.body.style.cssText = "margin:0;height:100vh;display:flex;justify-content:center;align-items:center;overflow:hidden;background:#26262b";
    window.onCaptcha = () => {
      const id = hcaptcha.render("captcha", { sitekey, theme: "light", callback: token => window.chrome.webview.postMessage(token), "open-callback": () => window.chrome.webview.postMessage("challenge:open"), "close-callback": () => window.chrome.webview.postMessage("challenge:close") });
      if (rqdata) hcaptcha.setData(id, { rqdata });
    };
    const script = document.createElement("script");
    script.src = "https://js.hcaptcha.com/1/api.js?onload=onCaptcha&render=explicit";
    document.head.appendChild(script);
  });
})();`
}
