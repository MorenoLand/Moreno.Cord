package ui

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"time"

	"golang.org/x/image/webp"
)

func chunk(name string, data []byte) []byte {
	out := binary.LittleEndian.AppendUint32([]byte(name), uint32(len(data)))
	out = append(out, data...)
	if len(data)%2 == 1 {
		out = append(out, 0)
	}
	return out
}

func int24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }

func animatedWebP(data []byte, frame func(image.Image, time.Duration)) {
	if len(data) < 12 {
		return
	}
	var canvas *image.RGBA
	var cleared image.Rectangle
	for rest := data[12:]; len(rest) >= 8; {
		name, size := string(rest[:4]), int(binary.LittleEndian.Uint32(rest[4:8]))
		if size > len(rest)-8 {
			return
		}
		body := rest[8 : 8+size]
		rest = rest[min(8+size+size%2, len(rest)):]
		switch {
		case name == "VP8X" && size >= 10:
			canvas = image.NewRGBA(image.Rect(0, 0, int24(body[4:])+1, int24(body[7:])+1))
		case name == "ANMF" && size >= 16 && canvas != nil:
			at := image.Pt(int24(body)*2, int24(body[3:])*2)
			header := append([]byte{0x10, 0, 0, 0}, body[6:12]...)
			payload := body[16:]
			if len(payload) < 4 || string(payload[:4]) != "ALPH" {
				header[0] = 0
			}
			file := append([]byte("WEBP"), append(chunk("VP8X", header), payload...)...)
			img, err := webp.Decode(bytes.NewReader(chunk("RIFF", file)))
			if err != nil {
				return
			}
			draw.Draw(canvas, cleared, image.Transparent, image.Point{}, draw.Src)
			area, op := img.Bounds().Add(at), draw.Over
			if body[15]&2 != 0 {
				op = draw.Src
			}
			draw.Draw(canvas, area, img, img.Bounds().Min, op)
			cleared = image.Rectangle{}
			if body[15]&1 != 0 {
				cleared = area
			}
			frame(canvas, time.Duration(max(int24(body[12:]), 20))*time.Millisecond)
		}
	}
}
