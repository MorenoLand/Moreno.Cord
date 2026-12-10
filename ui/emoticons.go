package ui

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

//go:embed assets/emoticons.json
var emoticonData []byte

var emoticons = sync.OnceValue(func() (table map[string]string) {
	json.Unmarshal(emoticonData, &table)
	return table
})

var shortcode = regexp.MustCompile(`<a?:\w+:\d+>|:[\w+-]+:`)

func (a *App) withEmoji(content string) string {
	_, names := emojiTable()
	custom := map[string]string{}
	if a.guild.IsValid() {
		list, _ := a.client.Cabinet.Emojis(a.guild)
		for _, e := range list {
			tag := "<:"
			if e.Animated {
				tag = "<a:"
			}
			custom[e.Name] = tag + e.Name + ":" + e.ID.String() + ">"
		}
	}
	parts := strings.Split(content, "`")
	for i := 0; i < len(parts); i += 2 {
		var out strings.Builder
		for rest := parts[i]; rest != ""; {
			end := strings.IndexFunc(rest, unicode.IsSpace)
			if end == 0 {
				end = len(rest) - len(strings.TrimLeftFunc(rest, unicode.IsSpace))
			} else if end < 0 {
				end = len(rest)
			}
			word := rest[:end]
			rest = rest[end:]
			if name := names[emoticons()[word]]; name != "" {
				out.WriteString(name)
				continue
			}
			out.WriteString(shortcode.ReplaceAllStringFunc(word, func(code string) string {
				key := strings.Trim(code, ":")
				if tag := custom[key]; tag != "" {
					return tag
				}
				if glyph := names[key]; glyph != "" {
					return glyph
				}
				return code
			}))
		}
		parts[i] = out.String()
	}
	return strings.Join(parts, "`")
}
