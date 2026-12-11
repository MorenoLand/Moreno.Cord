//go:build linux && !android

package ui

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"

	"github.com/ulikunitz/xz"
)

var releases = map[string][2]string{
	"amd64": {"https://johnvansickle.com/ffmpeg/old-releases/ffmpeg-6.0.1-amd64-static.tar.xz", "28268bf402f1083833ea269331587f60a242848880073be8016501d864bd07a5"},
	"arm64": {"https://johnvansickle.com/ffmpeg/old-releases/ffmpeg-6.0.1-arm64-static.tar.xz", "7dbd8e2f47bd83de591b9d6ea70e67d32d9aa97e7d47ae402b60c2fe3fd4d0ab"},
}

func canFetch() bool { _, ok := releases[runtime.GOARCH]; return ok }

type counter struct {
	io.Reader
	done, total int64
	report      func(done, total int64)
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.done += int64(n)
	c.report(c.done, c.total)
	return n, err
}

func fetchDecoder(report func(done, total int64)) error {
	release, ok := releases[runtime.GOARCH]
	if !ok {
		return errors.New("unsupported architecture")
	}
	dir := decoderDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	res, err := http.Get(release[0])
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: %s", res.Status)
	}
	part := filepath.Join(dir, "download.part")
	file, err := os.Create(part)
	if err != nil {
		return err
	}
	defer os.Remove(part)
	sum := sha256.New()
	if _, err = io.Copy(io.MultiWriter(file, sum), &counter{Reader: res.Body, total: res.ContentLength, report: report}); err != nil {
		file.Close()
		return err
	}
	if hex.EncodeToString(sum.Sum(nil)) != release[1] {
		file.Close()
		return errors.New("downloaded archive does not match its checksum")
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		file.Close()
		return err
	}
	defer file.Close()
	unpacked, err := xz.NewReader(file)
	if err != nil {
		return err
	}
	archive := tar.NewReader(unpacked)
	for {
		header, err := archive.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		name := path.Base(header.Name)
		if header.Typeflag != tar.TypeReg || name != "ffmpeg" && name != "ffprobe" {
			continue
		}
		target := filepath.Join(dir, name+".new")
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, archive)
		out.Close()
		if err != nil {
			return err
		}
		if err = os.Rename(target, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
}
