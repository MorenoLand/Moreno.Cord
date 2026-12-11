//go:build !windows

package ui

import (
	"bufio"
	"context"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

func decoderDir() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "Moreno.Cord", "ffmpeg")
}

func decoder() string {
	if path, err := exec.LookPath("ffmpeg"); err == nil {
		return path
	}
	if path := filepath.Join(decoderDir(), "ffmpeg"); fileExists(path) {
		return path
	}
	return ""
}

func fileExists(path string) bool { _, err := os.Stat(path); return err == nil }

func prober() string {
	if path, err := exec.LookPath("ffprobe"); err == nil {
		return path
	}
	if path := filepath.Join(decoderDir(), "ffprobe"); fileExists(path) {
		return path
	}
	return ""
}

var fetching atomic.Int64
var fetchFailed atomic.Bool

func mediaReady() bool { return decoder() != "" }

func mediaStatus() string {
	if percent := fetching.Load(); percent > 0 {
		return fmt.Sprintf("Downloading video support %d%%", percent-1)
	}
	return ""
}

func prepareMedia(done func(ok bool)) {
	if mediaReady() {
		done(true)
		return
	}
	if !canFetch() || fetchFailed.Load() || fetching.Load() > 0 {
		done(false)
		return
	}
	fetching.Store(1)
	go func() {
		err := fetchDecoder(func(got, total int64) {
			if total > 0 {
				fetching.Store(1 + got*100/total)
			}
		})
		fetching.Store(0)
		fetchFailed.Store(err != nil)
		done(err == nil && mediaReady())
	}()
}

func stream(ctx context.Context, url string, from float64, args ...string) (io.Reader, error) {
	cmd := hidden(ctx, decoder(), append([]string{"-loglevel", "error", "-ss", strconv.FormatFloat(from, 'f', 2, 64), "-re", "-i", url}, append(args, "pipe:1")...)...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		<-ctx.Done()
		cmd.Wait()
	}()
	return bufio.NewReaderSize(out, 1<<20), nil
}

func videoLength(url string) float64 {
	probe := prober()
	if probe == "" {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, _ := hidden(ctx, probe, "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", url).Output()
	length, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return length
}

func decodePCM(ctx context.Context, url string, from float64) (io.Reader, uint32, uint32, error) {
	in, err := stream(ctx, url, from, "-vn", "-f", "s16le", "-ar", "48000", "-ac", "2")
	return in, 48000, 2, err
}

func decodeVideo(ctx context.Context, url string, from float64, size image.Point, emit func(*image.RGBA, float64) bool) error {
	in, err := stream(ctx, url, from, "-an", "-vf", fmt.Sprintf("fps=30,scale=%d:%d", size.X, size.Y), "-f", "rawvideo", "-pix_fmt", "rgba")
	if err != nil {
		return err
	}
	for count := 0; ; count++ {
		picture := image.NewRGBA(image.Rectangle{Max: size})
		if _, err := io.ReadFull(in, picture.Pix); err != nil {
			return err
		}
		if !emit(picture, from+float64(count)/30) {
			return nil
		}
	}
}
