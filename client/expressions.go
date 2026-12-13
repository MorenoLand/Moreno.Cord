package client

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Expression struct {
	ID, Name, Image, User, UserImage string
	Animated                         bool
}

func (c *Client) Expressions(id discord.GuildID, page string) (list []Expression, err error) {
	base := api.EndpointGuilds + id.String()
	var raw []struct {
		ID, SoundID string
		Name        string
		Animated    bool
		User        *discord.User
		Format      int `json:"format_type"`
	}
	switch page {
	case "Emoji":
		err = c.RequestJSON(&raw, "GET", base+"/emojis")
	case "Stickers":
		err = c.RequestJSON(&raw, "GET", base+"/stickers")
	case "Soundboard":
		var sounds struct {
			Items []struct {
				SoundID string        `json:"sound_id"`
				Name    string        `json:"name"`
				User    *discord.User `json:"user"`
			} `json:"items"`
		}
		err = c.RequestJSON(&sounds, "GET", base+"/soundboard-sounds")
		for _, s := range sounds.Items {
			e := Expression{ID: s.SoundID, Name: s.Name}
			if s.User != nil {
				e.User, e.UserImage = c.Name(*s.User), AvatarURL(*s.User)
			}
			list = append(list, e)
		}
		return
	}
	for _, r := range raw {
		e := Expression{ID: r.ID, Name: r.Name, Animated: r.Animated}
		switch {
		case page == "Emoji" && r.Animated:
			e.Image = "https://cdn.discordapp.com/emojis/" + r.ID + ".gif?size=64"
		case page == "Emoji":
			e.Image = "https://cdn.discordapp.com/emojis/" + r.ID + ".png?size=64"
		default:
			e.Image = "https://media.discordapp.net/stickers/" + r.ID + ".png?size=160"
		}
		if r.User != nil {
			e.User, e.UserImage = c.Name(*r.User), AvatarURL(*r.User)
		}
		list = append(list, e)
	}
	return
}

func DataURL(data []byte) string {
	return "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
}

func (c *Client) UploadEmoji(guild discord.GuildID, name string, data []byte) error {
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/emojis", httputil.WithJSONBody(map[string]any{"name": name, "image": DataURL(data)}))
}

func (c *Client) UploadSticker(guild discord.GuildID, name string, data []byte) error {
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

func (c *Client) UploadSound(guild discord.GuildID, name string, data []byte) error {
	return c.FastRequest("POST", api.EndpointGuilds+guild.String()+"/soundboard-sounds", httputil.WithJSONBody(map[string]any{"name": name, "sound": "data:audio/mpeg;base64," + base64.StdEncoding.EncodeToString(data), "volume": 1}))
}

func (c *Client) DeleteExpression(guild discord.GuildID, page, id string) error {
	return c.FastRequest("DELETE", api.EndpointGuilds+guild.String()+map[string]string{"Emoji": "/emojis/", "Stickers": "/stickers/", "Soundboard": "/soundboard-sounds/"}[page]+id)
}

func (c *Client) RenameEmoji(guild discord.GuildID, id, name string) error {
	return c.FastRequest("PATCH", api.EndpointGuilds+guild.String()+"/emojis/"+id, httputil.WithJSONBody(map[string]any{"name": name}))
}
