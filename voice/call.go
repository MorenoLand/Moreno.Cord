//go:build !android

package voice

import (
	"context"
	"encoding/binary"
	"sync"
	"sync/atomic"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	disgovoice "github.com/disgoorg/disgo/voice"
	"github.com/disgoorg/snowflake/v2"
	"github.com/gen2brain/malgo"
	"github.com/thomas-vilte/dave-go/session"
	"gopkg.in/hraban/opus.v2"
)

const (
	rate, channels = 48000, 2
	frameSamples   = rate / 50 * channels
	maxBuffered    = frameSamples * 12
	threshold      = 350
	hangover       = 15
	silenceFrames  = 5
	connectTimeout = 20 * time.Second
)

var silence = []byte{0xF8, 0xFF, 0xFE}

type Update func(ctx context.Context, guild, channel snowflake.ID) error

type Call struct {
	conn           disgovoice.Conn
	guild, channel snowflake.ID
	Input, Output  string
	muted, deaf    atomic.Bool
	NoMic          bool
	inCut, outCut  atomic.Int32
	isolate        atomic.Bool
	cancel         context.CancelFunc
	lifetime       context.Context
	life           sync.Mutex
	audio          *malgo.AllocatedContext
	devices        []*malgo.Device
	noise          *denoiser
	frames         chan []int16
	mutex          sync.Mutex
	sources        map[uint32]*source
}

type source struct {
	decoder *opus.Decoder
	samples []int16
	heard   time.Time
}

func Join(user, guild, channel snowflake.ID, update Update) (*Call, error) {
	server := guild
	if server == 0 {
		server = channel
	}
	c := &Call{guild: guild, channel: channel, frames: make(chan []int16, 8), sources: map[uint32]*source{}}
	state := func(ctx context.Context, _ snowflake.ID, id *snowflake.ID, _, _ bool) error {
		target := snowflake.ID(0)
		if id != nil {
			target = *id
		}
		return update(ctx, guild, target)
	}
	c.conn = disgovoice.NewManager(state, user, disgovoice.WithDaveSessionCreateFunc(session.CreateFunc())).CreateConn(server)
	c.lifetime, c.cancel = context.WithCancel(context.Background())
	return c, nil
}

func (c *Call) Channel() snowflake.ID { return c.channel }
func (c *Call) Muted() bool           { return c.muted.Load() }
func (c *Call) Deafened() bool        { return c.deaf.Load() }

func (c *Call) Open() error {
	ctx, cancel := context.WithTimeout(c.lifetime, connectTimeout)
	defer cancel()
	if err := c.conn.Open(ctx, c.channel, c.muted.Load(), c.deaf.Load()); err != nil {
		return err
	}
	c.life.Lock()
	defer c.life.Unlock()
	if err := c.lifetime.Err(); err != nil {
		return err
	}
	if err := c.startAudio(); err != nil {
		return err
	}
	go c.send(c.lifetime)
	go c.receive(c.lifetime)
	return nil
}

func (c *Call) StateUpdate(guild, channel, user snowflake.ID, sessionID string) {
	if guild == 0 {
		guild = c.channel
	}
	var id *snowflake.ID
	if channel != 0 {
		id = &channel
	}
	c.conn.HandleVoiceStateUpdate(gateway.EventVoiceStateUpdate{VoiceState: discord.VoiceState{GuildID: guild, ChannelID: id, UserID: user, SessionID: sessionID, SelfMute: c.muted.Load(), SelfDeaf: c.deaf.Load()}})
}

func (c *Call) ServerUpdate(guild snowflake.ID, token, endpoint string) {
	if guild == 0 {
		guild = c.channel
	}
	c.conn.HandleVoiceServerUpdate(gateway.EventVoiceServerUpdate{Token: token, GuildID: guild, Endpoint: &endpoint})
}

func (c *Call) SetMuted(update Update, muted, deaf bool) error {
	c.muted.Store(muted || deaf)
	c.deaf.Store(deaf)
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	return update(ctx, c.guild, c.channel)
}

func (c *Call) Close() {
	c.cancel()
	c.life.Lock()
	defer c.life.Unlock()
	for _, d := range c.devices {
		d.Uninit()
	}
	c.devices = nil
	if c.noise != nil {
		c.noise.close()
		c.noise = nil
	}
	if c.audio != nil {
		c.audio.Uninit()
		c.audio.Free()
		c.audio = nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c.conn.Close(ctx)
}

func (c *Call) device(kind malgo.DeviceType, data malgo.DataProc) error {
	config := malgo.DefaultDeviceConfig(kind)
	config.Capture.Format, config.Capture.Channels = malgo.FormatS16, channels
	config.Playback.Format, config.Playback.Channels = malgo.FormatS16, channels
	config.SampleRate, config.PeriodSizeInMilliseconds = rate, 20
	if devices, err := c.audio.Devices(kind); err == nil {
		for _, d := range devices {
			if kind == malgo.Capture && d.Name() == c.Input {
				config.Capture.DeviceID = d.ID.Pointer()
			}
			if kind == malgo.Playback && d.Name() == c.Output {
				config.Playback.DeviceID = d.ID.Pointer()
			}
		}
	}
	device, err := malgo.InitDevice(c.audio.Context, config, malgo.DeviceCallbacks{Data: data})
	if err != nil {
		return err
	}
	c.devices = append(c.devices, device)
	return device.Start()
}

func (c *Call) startAudio() error {
	audio, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return err
	}
	c.audio = audio
	if err := c.device(malgo.Playback, func(out, _ []byte, _ uint32) { c.mix(out) }); err != nil {
		return err
	}
	var pending []int16
	if c.noise == nil {
		c.noise = newDenoiser()
	}
	if err := c.device(malgo.Capture, func(_, in []byte, _ uint32) {
		pcm := make([]int16, len(in)/2)
		for i := range pcm {
			pcm[i] = int16(int32(int16(binary.LittleEndian.Uint16(in[i*2:]))) * (100 - c.inCut.Load()) / 100)
		}
		if c.isolate.Load() {
			pcm = c.noise.process(pcm)
		}
		pending = append(pending, pcm...)
		for len(pending) >= frameSamples {
			frame := append([]int16(nil), pending[:frameSamples]...)
			pending = pending[frameSamples:]
			select {
			case c.frames <- frame:
			default:
			}
		}
	}); err != nil {
		c.NoMic = true
		c.muted.Store(true)
	}
	return nil
}

func (c *Call) send(ctx context.Context) {
	encoder, err := opus.NewEncoder(rate, channels, opus.AppVoIP)
	if err != nil {
		return
	}
	packet := make([]byte, 1275)
	active, trailing := 0, 0
	for {
		var frame []int16
		select {
		case <-ctx.Done():
			return
		case frame = <-c.frames:
		}
		energy := 0
		for _, s := range frame {
			energy += max(int(s), -int(s))
		}
		switch {
		case c.muted.Load():
			active = 0
		case energy/len(frame) > threshold:
			if active == 0 {
				c.conn.SetSpeaking(ctx, disgovoice.SpeakingFlagMicrophone)
			}
			active = hangover
		case active > 0:
			active--
		}
		if active > 0 {
			if n, err := encoder.Encode(frame, packet); err == nil {
				c.conn.UDP().Write(packet[:n])
				trailing = silenceFrames
			}
		} else if trailing > 0 {
			c.conn.UDP().Write(silence)
			trailing--
		}
	}
}

func (c *Call) receive(ctx context.Context) {
	pcm := make([]int16, frameSamples*6)
	for ctx.Err() == nil {
		packet, err := c.conn.UDP().ReadPacket()
		if err != nil {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		if c.deaf.Load() || len(packet.Opus) == 0 {
			continue
		}
		c.mutex.Lock()
		s := c.sources[packet.SSRC]
		if s == nil {
			if decoder, err := opus.NewDecoder(rate, channels); err == nil {
				s = &source{decoder: decoder}
				c.sources[packet.SSRC] = s
			}
		}
		if s != nil {
			if n, err := s.decoder.Decode(packet.Opus, pcm); err == nil {
				s.samples = append(s.samples, pcm[:n*channels]...)
				s.heard = time.Now()
				if len(s.samples) > maxBuffered {
					s.samples = s.samples[len(s.samples)-maxBuffered:]
				}
			}
		}
		c.mutex.Unlock()
	}
}

func (c *Call) Speaking() (users []snowflake.ID) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for ssrc, s := range c.sources {
		if time.Since(s.heard) < 300*time.Millisecond {
			users = append(users, c.conn.UserIDBySSRC(ssrc))
		}
	}
	return users
}

func (c *Call) mix(out []byte) {
	sum := make([]int32, len(out)/2)
	c.mutex.Lock()
	for _, s := range c.sources {
		n := min(len(sum), len(s.samples))
		for i, v := range s.samples[:n] {
			sum[i] += int32(v)
		}
		s.samples = s.samples[n:]
	}
	c.mutex.Unlock()
	for i, v := range sum {
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(min(max(v*(100-c.outCut.Load())/100, -32768), 32767))))
	}
}

func (c *Call) SetIsolation(on bool) { c.isolate.Store(on) }

func (c *Call) SetVolume(input, output int) {
	c.inCut.Store(int32(100 - input))
	c.outCut.Store(int32(100 - output))
}

func (c *Call) SetDevices(input, output string) error {
	c.life.Lock()
	defer c.life.Unlock()
	if c.audio == nil {
		c.Input, c.Output = input, output
		return nil
	}
	for _, d := range c.devices {
		d.Uninit()
	}
	c.devices = nil
	c.audio.Uninit()
	c.audio.Free()
	c.Input, c.Output = input, output
	return c.startAudio()
}

func Devices() (inputs, outputs []string) {
	audio, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, nil
	}
	defer audio.Free()
	defer audio.Uninit()
	names := func(kind malgo.DeviceType) (list []string) {
		devices, _ := audio.Devices(kind)
		for _, d := range devices {
			list = append(list, d.Name())
		}
		return list
	}
	return names(malgo.Capture), names(malgo.Playback)
}
