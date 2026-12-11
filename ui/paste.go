package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"

	"golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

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
