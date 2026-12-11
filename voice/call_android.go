//go:build android

package voice

import (
	"context"
	"errors"

	"github.com/disgoorg/snowflake/v2"
)

type Update func(ctx context.Context, guild, channel snowflake.ID) error

type Call struct {
	Input, Output string
	NoMic         bool
	channel       snowflake.ID
}

func Join(user, guild, channel snowflake.ID, update Update) (*Call, error) {
	return nil, errors.New("voice is not available on Android yet")
}

func (c *Call) Channel() snowflake.ID                                         { return c.channel }
func (c *Call) Muted() bool                                                   { return false }
func (c *Call) Deafened() bool                                                { return false }
func (c *Call) Open() error                                                   { return errors.New("voice is not available on Android yet") }
func (c *Call) StateUpdate(guild, channel, user snowflake.ID, session string) {}
func (c *Call) ServerUpdate(guild snowflake.ID, token, endpoint string)       {}
func (c *Call) SetMuted(update Update, muted, deaf bool) error                { return nil }
func (c *Call) Close()                                                        {}
func (c *Call) Speaking() []snowflake.ID                                      { return nil }
func (c *Call) SetIsolation(on bool)                                          {}
func (c *Call) SetVolume(input, output int)                                   {}
func (c *Call) SetDevices(input, output string) error                         { return nil }
func Devices() (inputs, outputs []string)                                     { return nil, nil }
