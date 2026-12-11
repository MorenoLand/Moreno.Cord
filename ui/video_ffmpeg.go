//go:build !windows

package ui

import (
	"bufio"
	"context"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

var decoder = sync.OnceValue(func() string {
	path, _ := exec.LookPath("ffmpeg")
	return path
})

func mediaReady() bool { return decoder() != "" }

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
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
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
