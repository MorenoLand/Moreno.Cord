package ui

import (
	"image"
	"image/color"
	"maps"
	"slices"
	"strings"

	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

type mentionPick struct {
	id                  discord.UserID
	name, extra, avatar string
	tag                 string
	color               color.NRGBA
	channel             client.Channel
}

type mentionTag struct {
	guild discord.GuildID
	tag   string
}

type mentionTags struct{ tagged map[string]mentionTag }

func (a *App) box() *widget.Editor {
	if a.editing != 0 {
		return &a.editBox
	}
	return &a.composer
}

func (a *App) mentionQuery() (sign, query string, ok bool) {
	text := a.box().Text()
	_, caret := a.box().Selection()
	runes := []rune(text)
	head := string(runes[:min(max(caret, 0), len(runes))])
	at := strings.LastIndexAny(head, "@#")
	if at < 0 || at > 0 && !strings.ContainsRune(" \n(", rune(head[at-1])) || strings.ContainsAny(head[at:], " \n") {
		return "", "", false
	}
	return head[at : at+1], head[at+1:], true
}

func prefixFirst(query string) func(x, y mentionPick) int {
	rank := func(p mentionPick) int {
		if strings.HasPrefix(strings.ToLower(p.name), query) {
			return 0
		}
		return 1
	}
	return func(x, y mentionPick) int { return rank(x) - rank(y) }
}

func (a *App) channelMatches(query string) (found []mentionPick) {
	category := ""
	for _, ch := range a.channels {
		if ch.Category {
			category = ch.Name
		} else if strings.Contains(strings.ToLower(ch.Name), query) {
			found = append(found, mentionPick{name: ch.Name, extra: category, tag: "<#" + ch.ID.String() + ">", channel: ch})
		}
	}
	slices.SortStableFunc(found, prefixFirst(query))
	return found[:min(len(found), 10)]
}

func (a *App) roleMatches(query string) (found []mentionPick) {
	if !a.guild.IsValid() {
		return nil
	}
	roles, _ := a.client.Cabinet.Roles(a.guild)
	roles = slices.Clone(roles)
	slices.SortFunc(roles, func(x, y discord.Role) int { return y.Position - x.Position })
	every := a.client.Offline().HasPermissions(a.channel, discord.PermissionMentionEveryone)
	for _, r := range roles {
		if r.ID == discord.RoleID(a.guild) || !every && !r.Mentionable || !strings.Contains(strings.ToLower(r.Name), query) {
			continue
		}
		shade := textColor
		if r.Color != 0 {
			shade = rgb(uint32(r.Color))
		}
		found = append(found, mentionPick{name: r.Name, extra: "Notify members with this role", tag: "<@&" + r.ID.String() + ">", color: shade})
	}
	slices.SortStableFunc(found, prefixFirst(query))
	return found[:min(len(found), 4)]
}

func (a *App) mentionMatches() (found []mentionPick) {
	sign, query, ok := a.mentionQuery()
	if !ok {
		return nil
	}
	query = strings.ToLower(query)
	if sign == "#" {
		return a.channelMatches(query)
	}
	roles := a.roleMatches(query)
	seen := map[discord.UserID]bool{}
	add := func(id discord.UserID, name, username, avatar string) {
		if !seen[id] && len(found) < 8-len(roles) && (strings.Contains(strings.ToLower(name), query) || strings.Contains(strings.ToLower(username), query)) {
			seen[id] = true
			found = append(found, mentionPick{id: id, name: name, extra: username, avatar: avatar})
		}
	}
	for _, m := range a.members {
		if !m.Header {
			add(m.ID, m.Name, a.client.User(m.ID).Username, m.Avatar)
		}
	}
	for i := len(a.messages) - 1; i >= 0; i-- {
		u := a.messages[i].Author
		add(u.ID, a.client.AuthorName(a.guild, u), u.Username, "")
	}
	found = append(found, roles...)
	for _, word := range []string{"everyone", "here"} {
		if a.guild.IsValid() && strings.HasPrefix(word, query) && len(found) < 10 {
			found = append(found, mentionPick{name: word, extra: "Notify members of this channel"})
		}
	}
	return found
}

func (a *App) pickMention(p mentionPick) {
	sign, query, ok := a.mentionQuery()
	if !ok {
		return
	}
	_, caret := a.box().Selection()
	a.box().SetCaret(caret, caret-len([]rune(query)))
	a.box().Insert(p.name + " ")
	if p.tag != "" {
		if a.tagged == nil {
			a.tagged = map[string]mentionTag{}
		}
		a.tagged[sign+p.name] = mentionTag{a.guild, p.tag}
	}
	if p.id.IsValid() {
		delete(a.tagged, sign+p.name)
		if a.mentioned == nil {
			a.mentioned = map[string]discord.UserID{}
		}
		a.mentioned[p.name] = p.id
	}
	a.focus, a.mentionAt = a.editing == 0, 0
	a.editFocus = a.editing != 0
}

func (a *App) insertEmoji(text string) {
	if custom := strings.HasPrefix(text, "<") && strings.Count(text, ":") == 2; custom || hasEmoji(text) {
		if a.emojiTags == nil {
			a.emojiTags = map[string]string{}
		}
		short := ""
		for known, tag := range a.emojiTags {
			if tag == text {
				short = known
			}
		}
		if short == "" {
			short = "\u2003\u2002"
			for n, bit := len(a.emojiTags), 0; bit < 8; bit++ {
				short += []string{"\u200c", "\u200d"}[n>>bit&1]
			}
			a.emojiTags[short] = text
		}
		text = short
	}
	a.composer.Insert(text)
}

func (a *App) mentionNames() map[string]discord.UserID {
	text, known := a.box().Text(), map[string]discord.UserID{}
	if !strings.Contains(text, "@") {
		return a.mentioned
	}
	add := func(name string, id discord.UserID) {
		if name != "" && strings.Contains(text, "@"+name) {
			known[name] = id
		}
	}
	for _, m := range a.members {
		if !m.Header {
			add(a.client.User(m.ID).Username, m.ID)
		}
	}
	for _, m := range a.messages {
		add(m.Author.Username, m.Author.ID)
	}
	maps.Copy(known, a.mentioned)
	return known
}

func (a *App) resolveMentions(content string) string {
	for short, tag := range a.emojiTags {
		content = strings.ReplaceAll(content, short, tag)
	}
	known := a.mentionWords()
	words := slices.SortedFunc(maps.Keys(known), func(x, y string) int { return len(y) - len(x) })
	pairs := make([]string, 0, 2*len(words))
	for _, word := range words {
		pairs = append(pairs, word, known[word])
	}
	return strings.NewReplacer(pairs...).Replace(content)
}

func (a *App) mentionWords() map[string]string {
	words := map[string]string{}
	for name, id := range a.mentionNames() {
		words["@"+name] = "<@" + id.String() + ">"
	}
	for word, t := range a.tagged {
		if t.guild == a.guild {
			words[word] = t.tag
		}
	}
	return words
}

func (a *App) mentionKeys(gtx layout.Context) {
	found := a.mentionMatches()
	if len(found) == 0 {
		a.mentionAt = 0
		return
	}
	for {
		e, ok := gtx.Event(key.Filter{Focus: a.box(), Name: key.NameUpArrow}, key.Filter{Focus: a.box(), Name: key.NameDownArrow}, key.Filter{Focus: a.box(), Name: key.NameTab}, key.Filter{Focus: a.box(), Name: key.NameReturn})
		if !ok {
			return
		}
		press, ok := e.(key.Event)
		if !ok || press.State != key.Press {
			continue
		}
		switch press.Name {
		case key.NameUpArrow:
			a.mentionAt = (a.mentionAt + len(found) - 1) % len(found)
		case key.NameDownArrow:
			a.mentionAt = (a.mentionAt + 1) % len(found)
		default:
			a.pickMention(found[min(a.mentionAt, len(found)-1)])
		}
		gtx.Execute(op.InvalidateCmd{})
	}
}

func (a *App) mentionView(gtx layout.Context) layout.Dimensions {
	found := a.mentionMatches()
	width := gtx.Constraints.Max.X
	if len(found) == 0 {
		return layout.Dimensions{}
	}
	title := "MEMBERS"
	if found[0].channel.ID.IsValid() {
		title = "CHANNELS"
	} else if found[0].tag != "" {
		title = "ROLES"
	}
	parts := []layout.FlexChild{layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Left: 8, Top: 4, Bottom: 4}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return a.label(gtx, 12, mutedColor, font.Bold, 1, title)
		})
	})}
	for i, p := range found {
		click := a.part("mention/" + p.id.String() + p.tag + p.name)
		if click.Clicked(gtx) {
			a.pickMention(p)
			gtx.Execute(op.InvalidateCmd{})
		}
		parts = append(parts, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.row(gtx, click, i == a.mentionAt, func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						if p.channel.ID.IsValid() {
							return channelIcon(gtx, p.channel, mutedColor)
						}
						if !p.id.IsValid() {
							gtx.Constraints.Min = image.Point{}
							return a.label(gtx, 15, textColor, font.Medium, 1, "@")
						}
						return a.avatar(gtx, p.avatar, p.name, 24, 12)
					}),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						shade := brightColor
						if p.color.A > 0 {
							shade = p.color
						}
						return a.label(gtx, 15, shade, font.Medium, 1, p.name)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return a.label(gtx, 13, mutedColor, font.Normal, 1, p.extra)
					}),
				)
			})
		}))
	}
	local := gtx
	local.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, gtx.Dp(460))}
	record := op.Record(gtx.Ops)
	dims := framed(local, menuEdge, sideColor, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(8).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, parts...)
		})
	})
	call := record.Stop()
	deferred := op.Record(gtx.Ops)
	offset := op.Offset(image.Pt(0, -dims.Size.Y-gtx.Dp(8))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	offset.Pop()
	op.Defer(gtx.Ops, deferred.Stop())
	return layout.Dimensions{Size: image.Pt(width, 0)}
}
