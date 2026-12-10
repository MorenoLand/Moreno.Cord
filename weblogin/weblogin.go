//go:build windows

package weblogin

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const Flag, prefix = "--web-login", "token:"

func dataPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "login"), err
}

func Login(ctx context.Context) (string, error) { return run(ctx) }

func Captcha(ctx context.Context, sitekey, rqdata string) (string, error) {
	return run(ctx, sitekey, rqdata)
}

func run(ctx context.Context, args ...string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	path, err := dataPath()
	if err != nil {
		return "", err
	}
	os.RemoveAll(path)
	defer os.RemoveAll(path)
	cmd := exec.CommandContext(ctx, exe, append([]string{Flag}, args...)...)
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
	if err == nil {
		err = errors.New("window closed")
	}
	return "", err
}
