package client

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
)

type Extra struct {
	Forwarded *discord.Message
	Poll      string
	HasPoll   bool
	PollEnded bool
	Lasted    string
}

func (c *Client) Extra(id discord.MessageID) Extra {
	if e, ok := c.extras.Load(id); ok {
		return e.(Extra)
	}
	return Extra{}
}

func (c *Client) EndPoll(channelID discord.ChannelID, messageID discord.MessageID) error {
	if err := c.FastRequest("POST", api.EndpointChannels+channelID.String()+"/polls/"+messageID.String()+"/expire"); err != nil {
		return err
	}
	if e, ok := c.extras.Load(messageID); ok {
		extra := e.(Extra)
		extra.PollEnded = true
		c.extras.Store(messageID, extra)
	}
	return nil
}

const guildOfficialFlag discord.MessageFlags = 1 << 19

func (c *Client) SetOfficial(channelID discord.ChannelID, messageID discord.MessageID, flags discord.MessageFlags, official bool) error {
	if official {
		flags |= guildOfficialFlag
	} else {
		flags &^= guildOfficialFlag
	}
	return c.FastRequest("PATCH", api.EndpointChannels+channelID.String()+"/messages/"+messageID.String(), httputil.WithJSONBody(map[string]any{"flags": flags}))
}

func (c *Client) recordExtra(message map[string]any) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}
	var m struct {
		ID        discord.MessageID `json:"id"`
		Snapshots []struct {
			Message discord.Message `json:"message"`
		} `json:"message_snapshots"`
		Poll *struct {
			Question struct {
				Text string `json:"text"`
			} `json:"question"`
			Answers []struct {
				Media struct {
					Text string `json:"text"`
				} `json:"poll_media"`
			} `json:"answers"`
			Results struct {
				Finalized bool `json:"is_finalized"`
			} `json:"results"`
			Expiry *time.Time `json:"expiry"`
		} `json:"poll"`
		Timestamp time.Time `json:"timestamp"`
		Call      *struct {
			Ended *time.Time `json:"ended_timestamp"`
		} `json:"call"`
	}
	if json.Unmarshal(data, &m) != nil || !m.ID.IsValid() {
		return
	}
	var e Extra
	if len(m.Snapshots) > 0 {
		e.Forwarded = &m.Snapshots[0].Message
	}
	if m.Poll != nil {
		lines := []string{"📊 " + m.Poll.Question.Text}
		for _, a := range m.Poll.Answers {
			lines = append(lines, "• "+a.Media.Text)
		}
		e.Poll, e.HasPoll = strings.Join(lines, "\n"), true
		e.PollEnded = m.Poll.Results.Finalized || m.Poll.Expiry != nil && m.Poll.Expiry.Before(time.Now())
	}
	if m.Call != nil && m.Call.Ended != nil {
		e.Lasted = lasted(m.Call.Ended.Sub(m.Timestamp))
	}
	c.extras.Store(m.ID, e)
}

func SystemText(m discord.Message, name string) string {
	switch m.Type {
	case 1:
		return name + " added someone to the group."
	case 2:
		return name + " removed someone from the group."
	case 3:
		return name + " started a call."
	case 4:
		return name + " changed the channel name: " + m.Content
	case 5:
		return name + " changed the channel icon."
	case 6:
		return name + " pinned a message to this channel."
	case 7:
		return name + " joined the server."
	case 8, 9, 10, 11:
		return name + " boosted the server!"
	case 12:
		return name + " followed a channel here."
	case 18:
		return name + " started a thread: " + m.Content
	}
	return ""
}

func lasted(d time.Duration) string {
	switch {
	case d < 45*time.Second:
		return "a few seconds"
	case d < 90*time.Second:
		return "a minute"
	case d < 45*time.Minute:
		return strconv.Itoa(int(d.Round(time.Minute).Minutes())) + " minutes"
	case d < 90*time.Minute:
		return "an hour"
	}
	return strconv.Itoa(int(d.Round(time.Hour).Hours())) + " hours"
}
