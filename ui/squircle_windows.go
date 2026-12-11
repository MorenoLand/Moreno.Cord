package ui

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	dwmAttribute  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	createPolygon = windows.NewLazySystemDLL("gdi32.dll").NewProc("CreatePolygonRgn")
	setWindowRgn  = user32.NewProc("SetWindowRgn")
	getWindowRect = user32.NewProc("GetWindowRect")
	isZoomed      = user32.NewProc("IsZoomed")
	getDpi        = user32.NewProc("GetDpiForWindow")
)

const wmSize = 0x5

func squircle(window uintptr) {
	square := int32(1)
	dwmAttribute.Call(window, 33, uintptr(unsafe.Pointer(&square)), 4)
	if zoomed, _, _ := isZoomed.Call(window); zoomed != 0 {
		setWindowRgn.Call(window, 0, 1)
		return
	}
	var rect [4]int32
	getWindowRect.Call(window, uintptr(unsafe.Pointer(&rect)))
	dpi, _, _ := getDpi.Call(window)
	if dpi == 0 {
		dpi = 96
	}
	r, w, h := 14*float64(dpi)/96, float64(rect[2]-rect[0]), float64(rect[3]-rect[1])
	if w < 3*r || h < 3*r {
		return
	}
	const steps = 32
	var points [][2]int32
	add := func(x, y float64) { points = append(points, [2]int32{int32(math.Round(x)), int32(math.Round(y))}) }
	for corner := 0; corner < 4; corner++ {
		for i := 0; i <= steps; i++ {
			t := float64(i) / steps * math.Pi / 2
			dx, dy := r*math.Pow(math.Cos(t), 0.4), r*math.Pow(math.Sin(t), 0.4)
			switch corner {
			case 0:
				add(r-dx, r-dy)
			case 1:
				add(w-r+dy, r-dx)
			case 2:
				add(w-r+dx, h-r+dy)
			default:
				add(r-dy, h-r+dx)
			}
		}
	}
	region, _, _ := createPolygon.Call(uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)), 2)
	setWindowRgn.Call(window, region, 1)
}
