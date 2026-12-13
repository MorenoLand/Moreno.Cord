package client

import (
	"errors"
	"io"
	"net/http"

	"github.com/diamondburned/arikawa/v3/discord"
)

func download(url string, limit int64) ([]byte, error) {
	response, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errors.New("download failed: " + response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("file is too large")
	}
	return data, err
}

func (c *Client) CloneEmoji(guild discord.GuildID, name, url string) error {
	data, err := download(url, 256<<10)
	if err != nil {
		return err
	}
	return c.UploadEmoji(guild, name, data)
}

func (c *Client) CloneSticker(guild discord.GuildID, name, url string) error {
	data, err := download(url, 512<<10)
	if err != nil {
		return err
	}
	return c.UploadSticker(guild, name, data)
}
