package client

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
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
	image := "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/emojis", httputil.WithJSONBody(map[string]any{"name": name, "image": image}))
}

func (c *Client) CloneSticker(guild discord.GuildID, name, url string) error {
	data, err := download(url, 512<<10)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("name", name)
	form.WriteField("tags", name)
	form.WriteField("description", "")
	part, err := form.CreateFormFile("file", "sticker.png")
	if err != nil {
		return err
	}
	part.Write(data)
	if err := form.Close(); err != nil {
		return err
	}
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/stickers", httputil.WithContentType(form.FormDataContentType()), httputil.WithBody(io.NopCloser(&body)))
}
