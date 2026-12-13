package ui

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const cacheAge = 30 * 24 * time.Hour

func cacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "Moreno.Cord", "images")
}

func pruneCache() {
	files, _ := os.ReadDir(cacheDir())
	for _, f := range files {
		if info, err := f.Info(); err == nil && time.Since(info.ModTime()) > cacheAge {
			os.Remove(filepath.Join(cacheDir(), f.Name()))
		}
	}
}

func download(url string) ([]byte, error) {
	sum := sha256.Sum256([]byte(url))
	path := ""
	if dir := cacheDir(); dir != "" {
		path = filepath.Join(dir, hex.EncodeToString(sum[:]))
		if data, err := os.ReadFile(path); err == nil {
			now := time.Now()
			os.Chtimes(path, now, now)
			return data, nil
		}
	}
	res, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image: %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err == nil && path != "" && os.MkdirAll(filepath.Dir(path), 0o700) == nil && os.WriteFile(path+".part", data, 0o600) == nil {
		os.Rename(path+".part", path)
	}
	return data, err
}

func cachePath(key string) string {
	dir := cacheDir()
	if dir == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(dir, hex.EncodeToString(sum[:]))
}

func cachedBytes(key string) ([]byte, bool) {
	path := cachePath(key)
	if path == "" {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	now := time.Now()
	os.Chtimes(path, now, now)
	return data, true
}

func storeBytes(key string, data []byte) {
	if path := cachePath(key); path != "" && os.MkdirAll(filepath.Dir(path), 0o700) == nil && os.WriteFile(path+".part", data, 0o600) == nil {
		os.Rename(path+".part", path)
	}
}
