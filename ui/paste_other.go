//go:build !windows

package ui

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"morenocord/client"
)

func clipboardRead(kind string) []byte {
	out, err := exec.Command("wl-paste", "--no-newline", "--type", kind).Output()
	if err != nil {
		out, err = exec.Command("xclip", "-selection", "clipboard", "-target", kind, "-out").Output()
	}
	if err != nil {
		return nil
	}
	return out
}

func clipboardFiles() (files []client.File) {
	for _, line := range strings.Fields(string(clipboardRead("text/uri-list"))) {
		u, err := url.Parse(line)
		if err != nil || u.Scheme != "file" {
			continue
		}
		if info, err := os.Stat(u.Path); err != nil || info.IsDir() {
			continue
		}
		if f, err := os.Open(u.Path); err == nil {
			files = append(files, client.File{Name: filepath.Base(u.Path), Reader: f})
		}
	}
	if len(files) == 0 {
		if data := clipboardRead("image/png"); len(data) > 0 {
			files = append(files, client.File{Name: "image.png", Reader: memory{bytes.NewReader(data)}})
		}
	}
	return files
}

func writeClipboard(encoded, _ []byte) error {
	for _, command := range [][]string{{"wl-copy", "--type", "image/png"}, {"xclip", "-selection", "clipboard", "-target", "image/png"}} {
		cmd := exec.Command(command[0], command[1:]...)
		cmd.Stdin = bytes.NewReader(encoded)
		if cmd.Run() == nil {
			return nil
		}
	}
	return errors.New("copying images needs wl-clipboard or xclip")
}
