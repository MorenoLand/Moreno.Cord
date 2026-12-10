package client

import (
	"encoding/base64"
	"slices"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"google.golang.org/protobuf/encoding/protowire"
)

type Setting struct {
	Section, Field protowire.Number
	Plain          bool
}

type protoSettings struct {
	Settings string `json:"settings"`
}

func replaceField(b []byte, num protowire.Number, field []byte) (out []byte) {
	for len(b) > 0 {
		at, _, n := protowire.ConsumeField(b)
		if n < 0 {
			break
		}
		if at != num {
			out = append(out, b[:n]...)
		}
		b = b[n:]
	}
	return append(out, field...)
}

func subMessage(b []byte, num protowire.Number) (out []byte) {
	fields(b, func(at protowire.Number, value []byte, _ uint64) {
		if at == num {
			out = value
		}
	})
	return out
}

func (c *Client) storeSettings(encoded string) error {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err == nil {
		c.settingsLock.Lock()
		c.settings = data
		c.settingsLock.Unlock()
	}
	return err
}

func (c *Client) LoadSettings() error {
	var out protoSettings
	if err := c.RequestJSON(&out, "GET", api.EndpointMe+"/settings-proto/1"); err != nil {
		return err
	}
	return c.storeSettings(out.Settings)
}

func (c *Client) section(num protowire.Number) []byte {
	c.settingsLock.Lock()
	defer c.settingsLock.Unlock()
	return slices.Clone(subMessage(c.settings, num))
}

func (c *Client) Setting(s Setting) (value uint64, set bool) {
	fields(c.section(s.Section), func(at protowire.Number, wrapped []byte, number uint64) {
		if at != s.Field {
			return
		}
		value, set = number, true
		if !s.Plain {
			fields(wrapped, func(inner protowire.Number, _ []byte, number uint64) {
				if inner == 1 {
					value = number
				}
			})
		}
	})
	return value, set
}

func (c *Client) SettingIDs(section, field protowire.Number) (ids []uint64) {
	fields(c.section(section), func(at protowire.Number, packed []byte, number uint64) {
		if at != field {
			return
		}
		if packed == nil {
			ids = append(ids, number)
		}
		for len(packed) > 0 {
			id, n := protowire.ConsumeFixed64(packed)
			if n < 0 {
				return
			}
			ids, packed = append(ids, id), packed[n:]
		}
	})
	return ids
}

func (c *Client) patchSection(num protowire.Number, body []byte) error {
	message := protowire.AppendBytes(protowire.AppendTag(nil, num, protowire.BytesType), body)
	var out protoSettings
	if err := c.RequestJSON(&out, "PATCH", api.EndpointMe+"/settings-proto/1", httputil.WithJSONBody(protoSettings{base64.StdEncoding.EncodeToString(message)})); err != nil {
		return err
	}
	return c.storeSettings(out.Settings)
}

func (c *Client) SetSetting(s Setting, value uint64) error {
	c.settingsWrite.Lock()
	defer c.settingsWrite.Unlock()
	var field []byte
	if s.Plain {
		field = protowire.AppendVarint(protowire.AppendTag(nil, s.Field, protowire.VarintType), value)
	} else {
		var wrapped []byte
		if value != 0 {
			wrapped = protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), value)
		}
		field = protowire.AppendBytes(protowire.AppendTag(nil, s.Field, protowire.BytesType), wrapped)
	}
	return c.patchSection(s.Section, replaceField(c.section(s.Section), s.Field, field))
}

func (c *Client) SetSettingIDs(section, number protowire.Number, ids []uint64) error {
	c.settingsWrite.Lock()
	defer c.settingsWrite.Unlock()
	var field []byte
	if len(ids) > 0 {
		var packed []byte
		for _, id := range ids {
			packed = protowire.AppendFixed64(packed, id)
		}
		field = protowire.AppendBytes(protowire.AppendTag(nil, number, protowire.BytesType), packed)
	}
	return c.patchSection(section, replaceField(c.section(section), number, field))
}

func (c *Client) Consents() (map[string]bool, error) {
	var raw map[string]struct {
		Consented bool `json:"consented"`
	}
	err := c.RequestJSON(&raw, "GET", api.EndpointMe+"/consent")
	out := map[string]bool{}
	for name, consent := range raw {
		out[name] = consent.Consented
	}
	return out, err
}

func (c *Client) SetConsent(name string, on bool) error {
	grant, revoke := []string{}, []string{name}
	if on {
		grant, revoke = revoke, grant
	}
	return c.FastRequest("POST", api.EndpointMe+"/consent", httputil.WithJSONBody(map[string][]string{"grant": grant, "revoke": revoke}))
}

func (c *Client) EmailCategories() (map[string]bool, error) {
	var raw struct {
		Categories map[string]bool `json:"categories"`
	}
	err := c.RequestJSON(&raw, "GET", api.EndpointMe+"/email-settings")
	return raw.Categories, err
}

func (c *Client) SetEmailCategory(name string, on bool) error {
	return c.FastRequest("PATCH", api.EndpointMe+"/email-settings", httputil.WithJSONBody(map[string]any{"settings": map[string]any{"categories": map[string]bool{name: on}}}))
}

func (c *Client) RequestData() error {
	return c.FastRequest("POST", api.EndpointMe+"/harvest")
}
