//go:build windows

package captcha

import (
	"bufio"
	"context"
	"errors"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const Flag, prefix = "--captcha", "token:"

const (
	Width, Height       = 400, 431
	widgetTop           = 319
	widgetWidth         = 304
	widgetHeight        = 79
	challengeWidthLimit = 420
	challengeHeight     = 600
)

var dpiFor = user32.NewProc("GetDpiForWindow")

func Scale(window uintptr) func(int) int {
	dpi, _, _ := dpiFor.Call(window)
	if dpi == 0 {
		dpi = 96
	}
	return func(v int) int { return v * int(dpi) / 96 }
}

func Card(window uintptr, client image.Point) image.Rectangle {
	px := Scale(window)
	size := image.Pt(px(Width), px(Height))
	at := image.Pt((client.X-size.X)/2, (client.Y-size.Y)/2)
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

func Place(window uintptr, client image.Point, challenge bool) image.Rectangle {
	px, card := Scale(window), Card(window, client)
	if !challenge {
		at := card.Min.Add(image.Pt((card.Dx()-px(widgetWidth))/2, px(widgetTop)))
		return image.Rectangle{Min: at, Max: at.Add(image.Pt(px(widgetWidth), px(widgetHeight)))}
	}
	size := image.Pt(min(px(challengeWidthLimit), client.X), min(px(challengeHeight), client.Y))
	at := image.Pt((client.X-size.X)/2, (client.Y-size.Y)/2)
	return image.Rectangle{Min: at, Max: at.Add(size)}
}

func dataPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "captcha"), err
}

func Solve(ctx context.Context, parent uintptr, sitekey, rqdata string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	base, err := dataPath()
	if err != nil {
		return "", err
	}
	if old, err := os.ReadDir(base); err == nil {
		for _, e := range old {
			os.RemoveAll(filepath.Join(base, e.Name()))
		}
	}
	path := filepath.Join(base, strconv.FormatInt(time.Now().UnixNano(), 36))
	defer os.RemoveAll(path)
	cmd := exec.CommandContext(ctx, exe, Flag, strconv.FormatUint(uint64(parent), 10), sitekey, rqdata, path)
	if _, err := cmd.StdinPipe(); err != nil {
		return "", err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	token := ""
	for scanner := bufio.NewScanner(out); scanner.Scan(); {
		if t, ok := strings.CutPrefix(scanner.Text(), prefix); ok {
			token = t
		}
	}
	err = cmd.Wait()
	if token != "" {
		return token, nil
	}
	if err == nil || ctx.Err() != nil {
		err = errors.New("Discord asked for a captcha")
	}
	return "", err
}
