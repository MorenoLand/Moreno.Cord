package ui

import (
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
	question := input("question", "Question", "")
	question.Placeholder = "What question do you want to ask?"
	answers := input("answers", "Answers", "")
	answers.Style, answers.Placeholder = 2, "Type your answer"
	var durations []client.Choice
	hours := map[string]int{"1 hour": 1, "4 hours": 4, "8 hours": 8, "24 hours": 24, "3 days": 72, "1 week": 168, "2 weeks": 336}
	for _, label := range []string{"1 hour", "4 hours", "8 hours", "24 hours", "3 days", "1 week", "2 weeks"} {
		durations = append(durations, client.Choice{Label: label, Value: label})
	}
	a.dialog("Create a Poll", []client.Component{
		question,
		answers,
		{Type: 3, CustomID: "duration", Label: "Duration", Value: "24 hours", Options: durations},
		{Type: 3, CustomID: "multi", Label: "Allow Multiple Answers", Value: "No", Options: []client.Choice{{Label: "No", Value: "No"}, {Label: "Yes", Value: "Yes"}}},
	}, func(v map[string]string) {
		var list []string
		for _, line := range strings.Split(v["answers"], "\n") {
			if line = strings.TrimSpace(line); line != "" {
				list = append(list, line)
			}
		}
		a.async(func() error {
			return c.SendPoll(channel, strings.TrimSpace(v["question"]), list, hours[v["duration"]], v["multi"] == "Yes")
		})
	})
	a.submitText = "Post"
}
