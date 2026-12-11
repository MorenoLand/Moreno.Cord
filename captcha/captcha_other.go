//go:build !windows

package captcha

import (
	"context"
	"errors"
	"image"
)

const Flag = "--captcha"

const Width, Height = 400, 431

var errUnsupported = errors.New("Discord asked for a captcha, which can only be solved on Windows for now")

func Scale(uintptr) func(int) int { return func(v int) int { return v } }

func Card(_ uintptr, client image.Point) image.Rectangle {
	at := image.Pt((client.X-Width)/2, (client.Y-Height)/2)
	return image.Rectangle{Min: at, Max: at.Add(image.Pt(Width, Height))}
}

func Solve(context.Context, uintptr, string, string) (string, error) { return "", errUnsupported }

func Run([]string) error { return errUnsupported }
