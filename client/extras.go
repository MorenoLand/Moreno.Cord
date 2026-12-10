package client

import (
	"encoding/json"
	"strings"

	"github.com/diamondburned/arikawa/v3/discord"
)

type Extra struct {
	Forwarded *discord.Message
	Poll      string
}

func (c *Client) Extra(id discord.MessageID) Extra {
	if e, ok := c.extras.Load(id); ok {
		return e.(Extra)
	}
	return Extra{}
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
		} `json:"poll"`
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
		e.Poll = strings.Join(lines, "\n")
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
