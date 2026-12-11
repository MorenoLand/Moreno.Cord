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
)

const Flag, prefix = "--captcha", "token:"

const Width, Height, Header = 420, 600, 90

var dpiFor = user32.NewProc("GetDpiForWindow")

func Scale(window uintptr) func(int) int {
	dpi, _, _ := dpiFor.Call(window)
	if dpi == 0 {
		dpi = 96
	}
	return func(v int) int { return v * int(dpi) / 96 }
}

func Place(window uintptr, client image.Point) image.Rectangle {
	px := Scale(window)
	size := image.Pt(min(px(Width), client.X), min(px(Height), client.Y-px(Header)))
	at := image.Pt((client.X-size.X)/2, (client.Y-size.Y+px(Header))/2)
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
	path, err := dataPath()
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(path)
	cmd := exec.CommandContext(ctx, exe, Flag, strconv.FormatUint(uint64(parent), 10), sitekey, rqdata)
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
