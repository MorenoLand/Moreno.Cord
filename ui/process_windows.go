package ui

import (
	"os"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const gamesSupported = true

var windowText = windows.NewLazySystemDLL("user32.dll").NewProc("GetWindowTextW")

func imagePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &size) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}

func runningPaths() map[string]bool {
	out := map[string]bool{}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if path := imagePath(entry.ProcessID); path != "" {
			out[strings.ToLower(path)] = true
		}
	}
	return out
}

var collectWindow = windows.NewCallback(func(hwnd windows.HWND, param uintptr) uintptr {
	list := *(**[]game)(unsafe.Pointer(&param))
	var pid uint32
	var title [256]uint16
	if !windows.IsWindowVisible(hwnd) {
		return 1
	}
	if n, _, _ := windowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&title[0])), uintptr(len(title))); n == 0 {
		return 1
	}
	windows.GetWindowThreadProcessId(hwnd, &pid)
	if path := imagePath(pid); path != "" && pid != uint32(os.Getpid()) && !slices.ContainsFunc(*list, func(g game) bool { return g.Path == path }) {
		*list = append(*list, game{Path: path, Name: windows.UTF16ToString(title[:])})
	}
	return 1
})

func openWindows() []game {
	list := new([]game)
	windows.EnumWindows(collectWindow, unsafe.Pointer(list))
	return *list
}
