package ui

import (
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/op"

	"morenocord/client"
)

func (a *App) composerMenuView(gtx layout.Context) layout.Dimensions {
	if !a.composerMenu {
		return layout.Dimensions{}
	}
	size := gtx.Constraints.Max
	if a.menuShade.Clicked(gtx) {
		a.composerMenu = false
		gtx.Execute(op.InvalidateCmd{})
		return layout.Dimensions{}
	}
	a.menuShade.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{Size: size} })
	main := &menuList{a: a, scope: "attachmenu/"}
	main.row(gtx, "upload", "Upload a File", "", "", false, func() {
		a.composerMenu = false
		a.post(a.attach)
	})
	main.row(gtx, "poll", "Create a Poll", "", "", false, func() {
		a.composerMenu = false
		a.post(a.pollDialog)
	})
	a.flyout(gtx, size, main.parts, nil, &a.channelSide, 0)
	return layout.Dimensions{Size: size}
}

func (a *App) pollDialog() {
	c, channel := a.client, a.channel
	a.dialog("Create Poll", []client.Component{
		input("question", "Question", ""),
		{Type: 4, CustomID: "answers", Label: "Answers (one per line)", Style: 2},
		input("hours", "Duration (hours)", "24"),
		{Type: 3, CustomID: "multi", Label: "Allow Multiple Answers", Value: "No", Options: []client.Choice{{Label: "No", Value: "No"}, {Label: "Yes", Value: "Yes"}}},
	}, func(v map[string]string) {
		question := strings.TrimSpace(v["question"])
		var answers []string
		for _, line := range strings.Split(v["answers"], "\n") {
			if line = strings.TrimSpace(line); line != "" {
				answers = append(answers, line)
			}
		}
		if question == "" || len(answers) < 2 {
			a.chatError = "A poll needs a question and at least two answers"
			return
		}
		hours, err := strconv.Atoi(strings.TrimSpace(v["hours"]))
		if err != nil {
			hours = 24
		}
		hours = min(max(hours, 1), 768)
		a.async(func() error { return c.SendPoll(channel, question, answers, hours, v["multi"] == "Yes") })
	})
	a.submitText = "Create Poll"
}
