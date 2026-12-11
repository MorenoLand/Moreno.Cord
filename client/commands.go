package client

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Option struct {
	Type     int      `json:"type"`
	Name     string   `json:"name"`
	Info     string   `json:"description"`
	Required bool     `json:"required"`
	Auto     bool     `json:"autocomplete"`
	Options  []Option `json:"options"`
	Choices  []struct {
		Name  string `json:"name"`
		Value any    `json:"value"`
	} `json:"choices"`
}

type Command struct {
	Name, Info, App, Icon string
	Options               []Option
	message, user         bool
	path                  []Option
	raw                   map[string]any
}

type commandIndexData struct {
	Applications []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Icon string `json:"icon"`
	} `json:"applications"`
	Commands []json.RawMessage `json:"application_commands"`
}

func indexPath(url string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	sum := sha256.Sum256([]byte(url))
	return filepath.Join(dir, "Moreno.Cord", "commands", hex.EncodeToString(sum[:]))
}

func (c *Client) commandIndex(url string) []Command {
	if cached, ok := c.indexes.Load(url); ok {
		return cached.([]Command)
	}
	path := indexPath(url)
	if data, err := os.ReadFile(path); err == nil {
		var index commandIndexData
		if json.Unmarshal(data, &index) == nil {
			list := parseCommands(index)
			c.indexes.Store(url, list)
			go c.fetchIndex(url, path)
			return list
		}
	}
	return c.fetchIndex(url, path)
}

func (c *Client) fetchIndex(url, path string) []Command {
	var index commandIndexData
	if c.RequestJSON(&index, "GET", url) != nil {
		return nil
	}
	if data, err := json.Marshal(index); err == nil && path != "" && os.MkdirAll(filepath.Dir(path), 0o700) == nil {
		os.WriteFile(path, data, 0o600)
	}
	list := parseCommands(index)
	c.indexes.Store(url, list)
	return list
}

func parseCommands(index commandIndexData) []Command {
	var list []Command
	for _, raw := range index.Commands {
		var head struct {
			Type          int      `json:"type"`
			Name          string   `json:"name"`
			Info          string   `json:"description"`
			ApplicationID string   `json:"application_id"`
			Options       []Option `json:"options"`
		}
		var full map[string]any
		if json.Unmarshal(raw, &head) != nil || json.Unmarshal(raw, &full) != nil || head.Type != 1 && head.Type != 2 && head.Type != 3 {
			continue
		}
		base := Command{Name: head.Name, Info: head.Info, Options: head.Options, user: head.Type == 2, raw: full}
		for _, app := range index.Applications {
			if app.ID == head.ApplicationID {
				base.App = app.Name
				if app.Icon != "" {
					base.Icon = cdn + "app-icons/" + app.ID + "/" + app.Icon + ".png?size=64"
				}
			}
		}
		if base.message = head.Type == 3; base.message || base.user {
			list = append(list, base)
			continue
		}
		list = append(list, flatten(base)...)
	}
	return list
}

func flatten(base Command) (list []Command) {
	for _, o := range base.Options {
		if o.Type != 1 && o.Type != 2 {
			continue
		}
		next := base
		next.Name, next.Info, next.Options = base.Name+" "+o.Name, o.Info, o.Options
		next.path = append(append([]Option(nil), base.path...), o)
		list = append(list, flatten(next)...)
	}
	if len(list) == 0 {
		list = []Command{base}
	}
	return list
}

func (cmd Command) ID() string {
	id, _ := cmd.raw["id"].(string)
	return id
}

func (c *Client) Commands(channelID discord.ChannelID, guildID discord.GuildID) []Command {
	return slices.DeleteFunc(slices.Clone(c.allCommands(channelID, guildID)), func(cmd Command) bool { return cmd.message || cmd.user })
}

func (c *Client) UserCommands(channelID discord.ChannelID, guildID discord.GuildID) []Command {
	return slices.DeleteFunc(slices.Clone(c.allCommands(channelID, guildID)), func(cmd Command) bool { return !cmd.user })
}

func (c *Client) MessageCommands(channelID discord.ChannelID, guildID discord.GuildID) []Command {
	return slices.DeleteFunc(slices.Clone(c.allCommands(channelID, guildID)), func(cmd Command) bool { return !cmd.message })
}

func (c *Client) RunMessageCommand(cmd Command, channelID discord.ChannelID, guildID discord.GuildID, target discord.MessageID) error {
	session, _ := c.session.Load().(string)
	body := map[string]any{
		"type": 2, "application_id": cmd.raw["application_id"], "channel_id": channelID.String(), "session_id": session,
		"nonce": strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10),
		"data":  map[string]any{"version": cmd.raw["version"], "id": cmd.raw["id"], "name": cmd.raw["name"], "type": 3, "target_id": target.String(), "options": []any{}, "application_command": cmd.raw, "attachments": []any{}},
	}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"interactions", httputil.WithJSONBody(body))
}

func (c *Client) RunUserCommand(cmd Command, channelID discord.ChannelID, guildID discord.GuildID, target discord.UserID) error {
	session, _ := c.session.Load().(string)
	body := map[string]any{
		"type": 2, "application_id": cmd.raw["application_id"], "channel_id": channelID.String(), "session_id": session,
		"nonce": strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10),
		"data":  map[string]any{"version": cmd.raw["version"], "id": cmd.raw["id"], "name": cmd.raw["name"], "type": 2, "target_id": target.String(), "options": []any{}, "application_command": cmd.raw, "attachments": []any{}},
	}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"interactions", httputil.WithJSONBody(body))
}

func (c *Client) allCommands(channelID discord.ChannelID, guildID discord.GuildID) []Command {
	url := api.EndpointChannels + channelID.String() + "/application-command-index"
	if guildID.IsValid() {
		url = api.EndpointGuilds + guildID.String() + "/application-command-index"
	} else if ch, err := c.Cabinet.Channel(channelID); err == nil && ch.Type == discord.GroupDM {
		return c.commandIndex(api.EndpointMe + "/application-command-index")
	}
	mine := make(chan []Command, 1)
	go func() { mine <- c.commandIndex(api.EndpointMe + "/application-command-index") }()
	return append(slices.Clone(c.commandIndex(url)), <-mine...)
}

func (cmd Command) arguments(input string) ([]map[string]any, error) {
	values := map[string]string{}
	current := ""
	var words []string
	flush := func() {
		if current != "" {
			values[current] = strings.TrimSpace(strings.Join(words, " "))
		}
		words = nil
	}
	for _, w := range strings.Fields(input) {
		name, value, ok := strings.Cut(w, ":")
		known := false
		for _, o := range cmd.Options {
			known = known || ok && o.Name == name
		}
		if known {
			flush()
			current, w = name, value
		} else if current == "" && len(cmd.Options) > 0 {
			current = cmd.Options[0].Name
		}
		if w != "" {
			words = append(words, w)
		}
	}
	flush()
	list := []map[string]any{}
	for _, o := range cmd.Options {
		text := values[o.Name]
		if text == "" {
			if o.Required {
				return nil, fmt.Errorf("/%s needs %s:", cmd.Name, o.Name)
			}
			continue
		}
		var value any = text
		var err error
		switch o.Type {
		case 4:
			value, err = strconv.ParseInt(text, 10, 64)
		case 5:
			value, err = strconv.ParseBool(strings.ToLower(text))
		case 10:
			value, err = strconv.ParseFloat(text, 64)
		case 6, 7, 8, 9:
			value = strings.Trim(text, "<@!&#>")
		case 11:
			err = fmt.Errorf("attachment options are not supported")
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", o.Name, err)
		}
		list = append(list, map[string]any{"type": o.Type, "name": o.Name, "value": value})
	}
	return list, nil
}

func (c *Client) RunCommand(cmd Command, channelID discord.ChannelID, guildID discord.GuildID, input string) error {
	options, err := cmd.arguments(input)
	if err != nil {
		return err
	}
	for i := len(cmd.path) - 1; i >= 0; i-- {
		options = []map[string]any{{"type": cmd.path[i].Type, "name": cmd.path[i].Name, "options": options}}
	}
	session, _ := c.session.Load().(string)
	body := map[string]any{
		"type": 2, "application_id": cmd.raw["application_id"], "channel_id": channelID.String(), "session_id": session,
		"nonce": strconv.FormatInt((time.Now().UnixMilli()-1420070400000)<<22, 10),
		"data":  map[string]any{"version": cmd.raw["version"], "id": cmd.raw["id"], "name": cmd.raw["name"], "type": 1, "options": options, "application_command": cmd.raw, "attachments": []any{}},
	}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"interactions", httputil.WithJSONBody(body))
}

type Suggestion struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

func (c *Client) OnSuggestions(f func(string, []Suggestion)) { c.suggest.Store(f) }

func (c *Client) showSuggestions(raw []byte) {
	var reply struct {
		Nonce   string       `json:"nonce"`
		Choices []Suggestion `json:"choices"`
	}
	if f, ok := c.suggest.Load().(func(string, []Suggestion)); ok && json.Unmarshal(raw, &reply) == nil {
		f(reply.Nonce, reply.Choices)
	}
}

func (c *Client) Autocomplete(cmd Command, channelID discord.ChannelID, guildID discord.GuildID, name, value, nonce string) error {
	kind := 3
	for _, o := range cmd.Options {
		if o.Name == name {
			kind = o.Type
		}
	}
	options := []map[string]any{{"type": kind, "name": name, "value": value, "focused": true}}
	for i := len(cmd.path) - 1; i >= 0; i-- {
		options = []map[string]any{{"type": cmd.path[i].Type, "name": cmd.path[i].Name, "options": options}}
	}
	session, _ := c.session.Load().(string)
	body := map[string]any{
		"type": 4, "application_id": cmd.raw["application_id"], "channel_id": channelID.String(), "session_id": session, "nonce": nonce,
		"data": map[string]any{"version": cmd.raw["version"], "id": cmd.raw["id"], "name": cmd.raw["name"], "type": 1, "options": options},
	}
	if guildID.IsValid() {
		body["guild_id"] = guildID.String()
	}
	return c.FastRequest("POST", api.Endpoint+"interactions", httputil.WithJSONBody(body))
}
