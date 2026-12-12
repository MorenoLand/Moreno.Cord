package ui

import (
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gioui.org/font"
	"github.com/diamondburned/arikawa/v3/discord"

	"morenocord/client"
)

const spoilerLink = "spoiler:"

var (
	codeColor, spoilerColor, mentionColor = color.NRGBA{R: 88, G: 101, B: 242, A: 7}, rgb(0x45464d), rgb(0x2e3159)
	entity                                = regexp.MustCompile(`^<(?:(a?):\w+:(\d+)|@!?(\d+)|@&(\d+)|#(\d+)|t:(-?\d+)(?::([tTdDfFR]))?|/([^:>]+):\d+|(https?://[^\s>]+)|id:(home|browse|customize|guide|linked-roles))>`)
	masked                                = regexp.MustCompile(`^\[((?:[^\[\]]|\[[^\]]*\])+)\]\(<?(https?://(?:[^\s<>()]|\([^\s<>()]*\))+)>?(?:\s+"[^"]*")?\)`)
	link                                  = regexp.MustCompile(`^https?://[^\s<]+`)
	everyone                              = regexp.MustCompile(`^@(?:everyone|here)`)
)

type style struct {
	bold, italic, underline, strike, quote, small bool
	spoiler                                       string
	scale                                         float32
	above, below, level                           int
	url                                           string
}

type parser struct {
	client *client.Client
	guild  discord.GuildID
	users  []discord.GuildUser
	open   map[string]bool
	scope  string
	count  int
	spans  []span
}

func markdown(c *client.Client, m discord.Message, scope string, open map[string]bool) []span {
	p := &parser{client: c, guild: m.GuildID, users: m.Mentions, scope: scope, open: open}
	p.blocks(strings.ReplaceAll(m.Content, "\r", ""))
	for len(p.spans) > 0 && p.spans[len(p.spans)-1].text == "\n" {
		p.spans = p.spans[:len(p.spans)-1]
	}
	return p.spans
}

func (p *parser) blocks(src string) {
	if open := strings.Index(src, "```"); open >= 0 {
		if end := strings.Index(src[open+3:], "```"); end >= 0 {
			p.lines(src[:open])
			p.fence(src[open+3 : open+3+end])
			p.blocks(strings.TrimPrefix(src[open+6+end:], "\n"))
			return
		}
	}
	p.lines(src)
}

func (p *parser) fence(code string) {
	lang := ""
	if head, rest, ok := strings.Cut(code, "\n"); ok && !strings.ContainsAny(head, " \t") {
		lang, code = head, rest
	}
	p.newline()
	p.spans = append(p.spans, span{text: strings.TrimRight(code, "\n"), block: true, lang: lang})
}

func (p *parser) newline() {
	if n := len(p.spans); n > 0 && p.spans[n-1].text != "\n" && !p.spans[n-1].block {
		p.spans = append(p.spans, span{text: "\n"})
	}
}

func (p *parser) lines(src string) {
	if src == "" {
		return
	}
	var pending []string
	listed := false
	flush := func() {
		if len(pending) > 0 {
			p.inline(strings.Join(pending, "\n"), style{})
			pending = nil
		}
	}
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		var s style
		prefix := ""
		trimmed := strings.TrimLeft(line, " ")
		switch {
		case strings.HasPrefix(line, ">>> "):
			flush()
			for _, rest := range append([]string{line[4:]}, lines[i+1:]...) {
				p.quoted(rest)
			}
			return
		case strings.HasPrefix(line, "> "):
			flush()
			p.quoted(line[2:])
			if i < len(lines)-1 {
				p.newline()
			}
			continue
		case strings.HasPrefix(line, "-# "):
			s, line = style{small: true, scale: 0.8}, line[3:]
		case strings.HasPrefix(line, "# "):
			s, line = style{bold: true, scale: 1.5, above: 16, below: 8}, line[2:]
		case strings.HasPrefix(line, "## "):
			s, line = style{bold: true, scale: 1.25, above: 16, below: 8}, line[3:]
		case strings.HasPrefix(line, "### "):
			s, line = style{bold: true, scale: 1, above: 16, below: 8}, line[4:]
		case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
			depth := (len(line) - len(trimmed)) / 2
			prefix, line = "•", trimmed[2:]
			if depth > 0 {
				prefix = "◦"
			}
			s = style{level: depth + 1, below: 4}
			if !listed {
				s.above = 4
			}
		default:
			pending = append(pending, line)
			continue
		}
		flush()
		listed = prefix != ""
		p.newline()
		if prefix != "" {
			p.spans = append(p.spans, span{text: prefix, color: textColor, bullet: true, level: s.level, above: s.above, below: s.below})
		}
		p.inline(line, s)
		if i < len(lines)-1 {
			p.newline()
			if n := len(p.spans); s.below > 0 && n > 0 && p.spans[n-1].text == "\n" {
				p.spans[n-1].below = s.below
			}
		}
	}
	flush()
}

func (p *parser) quoted(line string) {
	p.newline()
	p.inline(line, style{quote: true})
}

func (p *parser) emit(text string, s style) {
	for i, line := range strings.Split(text, "\n") {
		if i > 0 {
			p.spans = append(p.spans, span{text: "\n"})
		}
		if line == "" {
			continue
		}
		out := span{text: line, color: textColor, url: s.url, underline: s.underline, strike: s.strike, scale: s.scale, above: s.above, below: s.below, quote: s.quote}
		if s.bold {
			out.font.Weight = font.Bold
		}
		if s.italic {
			out.font.Style = font.Italic
		}
		if s.small || s.quote {
			out.color = mutedColor
		}
		if s.url != "" {
			out.color = linkColor
		}
		p.add(out, s)
	}
}

func (p *parser) add(out span, s style) {
	out.level, out.quote = s.level, s.quote || out.quote
	if s.spoiler != "" {
		out.bg = spoilerColor
		if !p.open[s.spoiler] {
			if out.image != "" {
				out.image, out.text = "", "xx"
			}
			if out.icon != "" {
				out.icon, out.text = "", "x"
			}
			out.text = strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) {
					return r
				}
				return 'x'
			}, out.text)
			out.color, out.url, out.underline, out.strike = color.NRGBA{}, s.spoiler, false, false
		}
	}
	p.spans = append(p.spans, out)
}

func (p *parser) mention(text string, s style) {
	p.add(span{text: text, url: s.url, color: rgb(0xc9cdfb), bg: mentionColor, font: font.Font{Weight: font.Medium}, scale: s.scale}, s)
}

func (p *parser) pill(s style, parts ...span) {
	for _, part := range parts {
		part.url, part.color, part.bg, part.scale, part.font = s.url, rgb(0xc9cdfb), mentionColor, s.scale, font.Font{Weight: font.Medium}
		p.add(part, s)
	}
}

func closing(src, mark string) int {
	for i := 0; i+len(mark) <= len(src); i++ {
		switch {
		case src[i] == '\\':
			i++
		case src[i] == '`':
			if end := strings.IndexByte(src[i+1:], '`'); end >= 0 {
				i += end + 1
			}
		case strings.HasPrefix(src[i:], mark):
			if len(mark) == 1 && i+1 < len(src) && src[i+1] == mark[0] {
				i++
				continue
			}
			for len(mark) == 2 && i+len(mark) < len(src) && src[i+len(mark)] == mark[0] {
				i++
			}
			if i > 0 {
				return i
			}
		}
	}
	return -1
}

func word(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func (p *parser) inline(src string, s style) {
	start := 0
	for i := 0; i < len(src); {
		plain := func(next int) {
			p.emit(src[start:i], s)
			start, i = next, next
		}
		rest := src[i:]
		switch c := src[i]; c {
		case '\\':
			if i+1 < len(src) && src[i+1] < utf8.RuneSelf && !word(rune(src[i+1])) && src[i+1] != ' ' && src[i+1] != '\n' {
				plain(i + 1)
				i++
				continue
			}
		case '`':
			ticks := "`"
			if strings.HasPrefix(rest, "``") {
				ticks = "``"
			}
			if end := strings.Index(rest[len(ticks):], ticks); end > 0 {
				code := rest[len(ticks) : len(ticks)+end]
				plain(i + 2*len(ticks) + end)
				p.add(span{text: code, color: textColor, bg: codeColor, font: font.Font{Typeface: "Go Mono"}, scale: 0.85}, s)
				continue
			}
		case '|', '*', '_', '~':
			mark := string(c)
			if len(rest) > 1 && rest[1] == c {
				mark += mark
			}
			if mark == "|" || mark == "~" || mark == "_" && i > 0 && word(rune(src[i-1])) {
				break
			}
			end := closing(rest[len(mark):], mark)
			if end <= 0 || mark == "*" && (rest[1] == ' ' || rest[end] == ' ') {
				i += len(mark)
				continue
			}
			inner, next := rest[len(mark):len(mark)+end], s
			switch mark {
			case "||":
				p.count++
				next.spoiler = spoilerLink + p.scope + "#" + strconv.Itoa(p.count)
			case "**":
				next.bold = true
			case "__":
				next.underline = true
			case "~~":
				next.strike = true
			default:
				next.italic = true
			}
			plain(i + 2*len(mark) + end)
			p.inline(inner, next)
			continue
		case '<':
			if m := entity.FindStringSubmatch(rest); m != nil {
				plain(i + len(m[0]))
				p.entity(m, s)
				continue
			}
		case '[':
			if m := masked.FindStringSubmatch(rest); m != nil {
				next := s
				next.url = m[2]
				plain(i + len(m[0]))
				p.inline(m[1], next)
				continue
			}
		case 'h':
			if url := strings.TrimRight(link.FindString(rest), ".,:;!?\"'|*_~"); url != "" && s.url == "" {
				for strings.HasSuffix(url, ")") && strings.Count(url, "(") < strings.Count(url, ")") {
					url = url[:len(url)-1]
				}
				next := s
				next.url = url
				plain(i + len(url))
				if !p.channelLink(url, next) {
					p.emit(url, next)
				}
				continue
			}
		case 'd':
			if m := client.InviteLink.FindString(rest); m != "" && strings.HasPrefix(rest, m) && s.url == "" {
				next := s
				next.url = "https://" + m
				plain(i + len(m))
				p.emit(m, next)
				continue
			}
		case '@':
			if name := everyone.FindString(rest); name != "" {
				plain(i + len(name))
				p.mention(name, s)
				continue
			}
		}
		i++
	}
	p.emit(src[start:], s)
}

func (p *parser) entity(m []string, s style) {
	id := func(v string) discord.Snowflake { n, _ := discord.ParseSnowflake(v); return n }
	switch {
	case m[2] != "":
		ext := ".png"
		if m[1] == "a" {
			ext = ".gif"
		}
		name := m[0][strings.Index(m[0], ":")+1 : strings.LastIndex(m[0], ":")]
		p.add(span{image: "https://cdn.discordapp.com/emojis/" + m[2] + ext + "?size=96", url: emojiLink + m[2] + ":" + name + ":" + m[1]}, s)
	case m[3] != "":
		u := p.client.User(discord.UserID(id(m[3])))
		for _, mentioned := range p.users {
			if mentioned.ID == u.ID {
				u = mentioned.User
			}
		}
		s.url = userLink + m[3]
		p.mention("@"+p.client.AuthorName(p.guild, u), s)
	case m[4] != "":
		name := "deleted-role"
		if r, err := p.client.Cabinet.Role(p.guild, discord.RoleID(id(m[4]))); err == nil {
			name = r.Name
		}
		p.mention("@"+name, s)
	case m[5] != "":
		name := "unknown"
		if ch, err := p.client.Cabinet.Channel(discord.ChannelID(id(m[5]))); err == nil {
			name = ch.Name
			s.url = channelPrefix + guildPart(ch.GuildID) + "/" + ch.ID.String()
		}
		p.pill(s, span{icon: "TextIcon"}, span{text: " " + name})
	case m[6] != "":
		unix, _ := strconv.ParseInt(m[6], 10, 64)
		p.add(span{text: stamp(time.Unix(unix, 0), m[7]), color: textColor, bg: codeColor}, s)
	case m[8] != "":
		p.mention("/"+m[8], s)
	case m[10] != "":
		p.mention(map[string]string{"home": "Server Guide", "guide": "Server Guide", "browse": "Browse Channels", "customize": "Channels & Roles", "linked-roles": "Linked Roles"}[m[10]], s)
	default:
		s.url = m[9]
		p.emit(m[9], s)
	}
}

func stamp(t time.Time, format string) string {
	layouts := map[string]string{"t": "3:04 PM", "T": "3:04:05 PM", "d": "1/2/2006", "D": "January 2, 2006", "F": "Monday, January 2, 2006 3:04 PM"}
	if layout := layouts[format]; layout != "" {
		return t.Format(layout)
	}
	if format != "R" {
		return t.Format("January 2, 2006 3:04 PM")
	}
	d, past := time.Since(t), true
	if d < 0 {
		d, past = -d, false
	}
	value, unit := int(d.Seconds()), "second"
	switch {
	case d >= 365*24*time.Hour:
		value, unit = int(d.Hours()/24/365), "year"
	case d >= 30*24*time.Hour:
		value, unit = int(d.Hours()/24/30), "month"
	case d >= 24*time.Hour:
		value, unit = int(d.Hours()/24), "day"
	case d >= time.Hour:
		value, unit = int(d.Hours()), "hour"
	case d >= time.Minute:
		value, unit = int(d.Minutes()), "minute"
	}
	if value != 1 {
		unit += "s"
	}
	if past {
		return strconv.Itoa(value) + " " + unit + " ago"
	}
	return "in " + strconv.Itoa(value) + " " + unit
}

func jumbo(spans []span) bool {
	count := 0
	for _, t := range tokenize(spans) {
		if t.image != "" {
			count++
		} else if t.text != "" {
			return false
		}
	}
	return count > 0 && count <= 27
}
