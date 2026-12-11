package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
	"golang.org/x/sys/windows"

	"morenocord/client"
)

const cfDIB, cfHDROP, gmemMoveable = 8, 15, 2

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	openClipboard    = user32.NewProc("OpenClipboard")
	closeClipboard   = user32.NewProc("CloseClipboard")
	emptyClipboard   = user32.NewProc("EmptyClipboard")
	clipboardData    = user32.NewProc("GetClipboardData")
	setClipboardData = user32.NewProc("SetClipboardData")
	registerFormat   = user32.NewProc("RegisterClipboardFormatW")
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	globalLock       = kernel32.NewProc("GlobalLock")
	globalUnlock     = kernel32.NewProc("GlobalUnlock")
	globalSize       = kernel32.NewProc("GlobalSize")
	globalAlloc      = kernel32.NewProc("GlobalAlloc")
	globalFree       = kernel32.NewProc("GlobalFree")
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	dragQueryFile    = shell32.NewProc("DragQueryFileW")
	dragAcceptFiles  = shell32.NewProc("DragAcceptFiles")
	dragFinish       = shell32.NewProc("DragFinish")
)

func dropped(drop uintptr) []client.File {
	var files []client.File
	count, _, _ := dragQueryFile.Call(drop, 0xFFFFFFFF, 0, 0)
	for i := uintptr(0); i < count; i++ {
		name := make([]uint16, 1024)
		dragQueryFile.Call(drop, i, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		path := windows.UTF16ToString(name)
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			continue
		}
		if f, err := os.Open(path); err == nil {
			files = append(files, client.File{Name: filepath.Base(path), Reader: f})
		}
	}
	return files
}

func clipboardBytes(format uintptr) []byte {
	handle, _, _ := clipboardData.Call(format)
	if handle == 0 {
		return nil
	}
	size, _, _ := globalSize.Call(handle)
	pointer, _, _ := globalLock.Call(handle)
	if pointer == 0 || size == 0 {
		return nil
	}
	defer globalUnlock.Call(handle)
	return bytes.Clone(unsafe.Slice(*(**byte)(unsafe.Pointer(&pointer)), size))
}

func dibPNG(dib []byte) []byte {
	if len(dib) < 40 {
		return nil
	}
	header := binary.LittleEndian.Uint32(dib)
	bits := binary.LittleEndian.Uint16(dib[14:])
	compression := binary.LittleEndian.Uint32(dib[16:])
	offset := 14 + header + 4*binary.LittleEndian.Uint32(dib[32:])
	if compression == 3 && header == 40 {
		dib = append(append(bytes.Clone(dib[:16]), 0, 0, 0, 0), append(bytes.Clone(dib[20:40]), dib[52:]...)...)
	}
	if bits <= 8 && binary.LittleEndian.Uint32(dib[32:]) == 0 {
		offset += 4 << bits
	}
	file := append([]byte("BM"), binary.LittleEndian.AppendUint32(nil, uint32(14+len(dib)))...)
	file = append(binary.LittleEndian.AppendUint32(append(file, 0, 0, 0, 0), offset), dib...)
	img, err := bmp.Decode(bytes.NewReader(file))
	if err != nil {
		return nil
	}
	var out bytes.Buffer
	if png.Encode(&out, img) != nil {
		return nil
	}
	return out.Bytes()
}

func clipboardFiles() (files []client.File) {
	if ok, _, _ := openClipboard.Call(0); ok == 0 {
		return nil
	}
	defer closeClipboard.Call()
	if drop, _, _ := clipboardData.Call(cfHDROP); drop != 0 {
		return dropped(drop)
	}
	name, _ := windows.UTF16PtrFromString("PNG")
	format, _, _ := registerFormat.Call(uintptr(unsafe.Pointer(name)))
	data := clipboardBytes(format)
	if data == nil {
		data = dibPNG(clipboardBytes(cfDIB))
	}
	if data != nil {
		files = append(files, client.File{Name: "image.png", Reader: memory{bytes.NewReader(data)}})
	}
	return files
}

type memory struct{ *bytes.Reader }

func (memory) Close() error { return nil }

func (a *App) copyImage(url string) {
	a.async(func() error {
		data, err := download(url)
		if err != nil {
			return err
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return err
		}
		var encoded bytes.Buffer
		if err := png.Encode(&encoded, img); err != nil {
			return err
		}
		flat := image.NewRGBA(img.Bounds())
		draw.Draw(flat, flat.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
		draw.Draw(flat, flat.Bounds(), img, img.Bounds().Min, draw.Over)
		var file bytes.Buffer
		if err := bmp.Encode(&file, flat); err != nil {
			return err
		}
		return writeClipboard(encoded.Bytes(), file.Bytes()[14:])
	})
}

func writeClipboard(encoded, dib []byte) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ok, _, err := openClipboard.Call(0)
	if ok == 0 {
		return err
	}
	defer closeClipboard.Call()
	if ok, _, err := emptyClipboard.Call(); ok == 0 {
		return err
	}
	name, _ := windows.UTF16PtrFromString("PNG")
	format, _, _ := registerFormat.Call(uintptr(unsafe.Pointer(name)))
	for _, entry := range []struct {
		format uintptr
		data   []byte
	}{{cfDIB, dib}, {format, encoded}} {
		if err := setClipboard(entry.format, entry.data); err != nil {
			return err
		}
	}
	return nil
}

func setClipboard(format uintptr, data []byte) error {
	h, _, err := globalAlloc.Call(gmemMoveable, uintptr(len(data)))
	if h == 0 {
		return err
	}
	pointer, _, _ := globalLock.Call(h)
	if pointer == 0 {
		globalFree.Call(h)
		return errors.New("clipboard memory could not be locked")
	}
	copy(unsafe.Slice(*(**byte)(unsafe.Pointer(&pointer)), len(data)), data)
	globalUnlock.Call(h)
	if ok, _, err := setClipboardData.Call(format, h); ok == 0 {
		globalFree.Call(h)
		return err
	}
	return nil
}
