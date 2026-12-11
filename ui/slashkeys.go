package ui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"morenocord/client"
)

const optionGap = "   "

type optionAt struct {
	option      client.Option
	name, value int
	end         int
}

type choiceItem struct {
	option, label string
	value         any
}

func (a *App) writtenOptions() (list []optionAt) {
	text := a.composer.Text()
	for _, o := range a.command.Options {
		if i := strings.LastIndex(text, " "+o.Name+":"); i >= 0 {
			list = append(list, optionAt{option: o, name: i, value: i + len(o.Name) + 2, end: len(text)})
		}
	}
	slices.SortFunc(list, func(x, y optionAt) int { return x.name - y.name })
	for i := range len(list) - 1 {
		list[i].end = list[i+1].name
	}
	return list
}

func (a *App) caretByte() int {
	text := a.composer.Text()
	from, to := a.composer.Selection()
	n := 0
	for i := range text {
		if n == max(from, to) {
			return i
		}
		n++
	}
	return len(text)
}

func (a *App) currentOption() (found optionAt, ok bool) {
	caret := a.caretByte()
	for _, o := range a.writtenOptions() {
		if caret >= o.value {
			found, ok = o, true
		}
	}
	return found, ok
}

func (a *App) choiceItems() (items []choiceItem) {
	current, ok := a.currentOption()
	if !ok {
		return nil
	}
	typed := strings.TrimSpace(a.composer.Text()[current.value:current.end])
	if current.option.Auto {
		if name := strings.Split(a.autoKey, "/"); len(name) > 2 && name[2] == current.option.Name {
			for _, s := range a.suggestions {
				if fmt.Sprint(s.Value) == typed {
					return nil
				}
				items = append(items, choiceItem{current.option.Name, s.Name, s.Value})
			}
		}
		return items[:min(len(items), 8)]
	}
	for _, c := range current.option.Choices {
		if fmt.Sprint(c.Value) == typed {
			return nil
		}
		if strings.Contains(strings.ToLower(c.Name), strings.ToLower(typed)) {
			items = append(items, choiceItem{current.option.Name, c.Name, c.Value})
		}
	}
	return items[:min(len(items), 8)]
}

func (a *App) missingOptions() (list []client.Option) {
	written := a.writtenOptions()
	for _, required := range []bool{true, false} {
		for _, o := range a.command.Options {
			if o.Required == required && !slices.ContainsFunc(written, func(w optionAt) bool { return w.option.Name == o.Name }) {
				list = append(list, o)
			}
		}
	}
	return list
}

func (a *App) caretTo(byteAt int) {
	at := utf8.RuneCountInString(a.composer.Text()[:byteAt])
	a.composer.SetCaret(at, at)
}

func (a *App) addOption(name string) {
	a.composer.SetText(strings.TrimRight(a.composer.Text(), " ") + optionGap + name + ":" + optionGap)
	a.composer.SetCaret(a.composer.Len(), a.composer.Len())
	a.focus, a.choiceAt, a.suggestions = true, 0, nil
}

func (a *App) optionEnd(o optionAt) int {
	if end := len(strings.TrimRight(a.composer.Text()[:o.end], " ")); end > o.value {
		return end
	}
	return min(o.value+len(optionGap), o.end)
}

func (a *App) stepOption(back bool) {
	written, caret := a.writtenOptions(), a.caretByte()
	at := -1
	for i, o := range written {
		if caret >= o.value {
			at = i
		}
	}
	switch {
	case back && at > 0:
		a.caretTo(a.optionEnd(written[at-1]))
	case back:
	case at+1 < len(written):
		a.caretTo(a.optionEnd(written[at+1]))
	default:
		if missing := a.missingOptions(); len(missing) > 0 {
			a.addOption(missing[0].Name)
		}
	}
	a.choiceAt = 0
}

func (a *App) commandKeys(gtx layout.Context) {
	found := a.matches()
	typed := a.typedCommand() && len(a.command.Options) > 0
	if len(found) == 0 && !typed {
		a.choiceAt = 0
		return
	}
	var choices []choiceItem
	if typed {
		choices = a.choiceItems()
	}
	filters := []key.Filter{{Focus: &a.composer, Name: key.NameTab, Optional: key.ModShift}, {Focus: &a.composer, Name: key.NameEscape}}
	if len(found) > 0 || len(choices) > 0 {
		filters = append(filters, key.Filter{Focus: &a.composer, Name: key.NameUpArrow}, key.Filter{Focus: &a.composer, Name: key.NameDownArrow}, key.Filter{Focus: &a.composer, Name: key.NameReturn})
	}
	for _, filter := range filters {
		for {
			e, ok := gtx.Event(filter)
			if !ok {
				break
			}
			press, ok := e.(key.Event)
			if !ok || press.State != key.Press {
				continue
			}
			gtx.Execute(op.InvalidateCmd{})
			count := max(len(choices), 1)
			if len(found) > 0 {
				count = len(a.pickerOrder(found))
			}
			switch press.Name {
			case key.NameEscape:
				a.command, a.choiceAt = nil, 0
				a.composer.SetText("")
				return
			case key.NameUpArrow:
				a.choiceAt, a.choiceMoved = (a.choiceAt+count-1)%count, true
			case key.NameDownArrow:
				a.choiceAt, a.choiceMoved = (a.choiceAt+1)%count, true
			default:
				switch {
				case len(found) > 0:
					a.chooseCommand(a.pickerOrder(found)[min(a.choiceAt, count-1)])
					a.choiceAt = 0
					return
				case len(choices) > 0:
					pick := choices[min(a.choiceAt, len(choices)-1)]
					a.fillOption(pick.option, pick.value)
					a.choiceAt = 0
					return
				default:
					a.stepOption(press.Modifiers.Contain(key.ModShift))
					return
				}
			}
		}
	}
}

func (a *App) frequentCommands(found []client.Command) (list []client.Command) {
	a.loadFrequent()
	rank := func(cmd client.Command) int {
		_, leaf, _ := strings.Cut(cmd.Name, " ")
		for i, key := range a.usualCommands {
			if strings.HasPrefix(key, cmd.ID()) && strings.HasSuffix(key, leaf) {
				return i
			}
		}
		if used := a.prefs.Used[cmd.App+"/"+cmd.Name]; used > 0 {
			return 1000 - min(used, 999)
		}
		return -1
	}
	for _, cmd := range found {
		if rank(cmd) >= 0 {
			list = append(list, cmd)
		}
	}
	slices.SortStableFunc(list, func(x, y client.Command) int { return rank(x) - rank(y) })
	return list[:min(len(list), 5)]
}

func (a *App) pickerOrder(found []client.Command) []client.Command {
	order := a.frequentCommands(found)
	var apps []string
	groups := map[string][]client.Command{}
	for _, cmd := range found {
		if groups[cmd.App] == nil {
			apps = append(apps, cmd.App)
		}
		groups[cmd.App] = append(groups[cmd.App], cmd)
	}
	for _, app := range apps {
		order = append(order, groups[app]...)
	}
	return order
}
