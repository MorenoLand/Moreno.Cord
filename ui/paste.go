package ui

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/image/bmp"
	"golang.org/x/sys/windows"

	"morenocord/client"
)

const cfDIB, cfHDROP = 8, 15

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	openClipboard  = user32.NewProc("OpenClipboard")
	closeClipboard = user32.NewProc("CloseClipboard")
	clipboardData  = user32.NewProc("GetClipboardData")
	registerFormat = user32.NewProc("RegisterClipboardFormatW")
	kernel32       = windows.NewLazySystemDLL("kernel32.dll")
	globalLock     = kernel32.NewProc("GlobalLock")
	globalUnlock   = kernel32.NewProc("GlobalUnlock")
	globalSize     = kernel32.NewProc("GlobalSize")
	dragQueryFile  = windows.NewLazySystemDLL("shell32.dll").NewProc("DragQueryFileW")
)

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
		count, _, _ := dragQueryFile.Call(drop, 0xFFFFFFFF, 0, 0)
		for i := uintptr(0); i < count; i++ {
			name := make([]uint16, 1024)
			dragQueryFile.Call(drop, i, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
			path := windows.UTF16ToString(name)
			if f, err := os.Open(path); err == nil {
				files = append(files, client.File{Name: filepath.Base(path), Reader: f})
			}
		}
		return files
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
