package ui

import (
	"regexp"
	"strings"
)

var fileIcons = []struct {
	name *regexp.Regexp
	hash string
}{
	{regexp.MustCompile(`\.pdf$`), "a42338c030af6d9c"},
	{regexp.MustCompile(`\.ae`), "88b289225ff6142a"},
	{regexp.MustCompile(`\.sketch$`), "c9f0992f0ab98d49"},
	{regexp.MustCompile(`\.ai$`), "93636da24d7ab467"},
	{regexp.MustCompile(`\.(rar|zip|7z|tar|tar\.gz)$`), "f89b66e97ea52ba7"},
	{regexp.MustCompile(`\.(c\+\+|cpp|cc|c|h|hpp|mm|m|json|js|ts|rb|rake|py|asm|fs|pyc|dtd|cgi|bat|rss|java|graphml|idb|lua|o|gml|prl|sls|conf|cmake|make|sln|vbe|cxx|wbf|vbs|r|wml|php|fcgi|yaml|ex|exs|sh|ml|actionscript|go|cs|rs)$`), "f4bad77442422ded"},
	{regexp.MustCompile(`\.(txt|rtf|doc|docx|md|pages|ppt|pptx|pptm|key|log)$`), "9ebe3ef63aafee84"},
	{regexp.MustCompile(`\.(xls|xlsx|numbers|csv)$`), "b8ca4488a6d443bc"},
	{regexp.MustCompile(`\.(html|xhtml|htm|xml|xsd|css|styl)$`), "6e688b0c124e0ca8"},
	{regexp.MustCompile(`\.(mp3|ogg|opus|wav|aiff|flac)$`), "a6db1d05d35f13d0"},
}

func fileIcon(name, kind string) string {
	hash, name := "94660b205108a49f", strings.ToLower(name)
	switch {
	case kind == "image/vnd.adobe.photoshop":
		hash = "1084490cf680dd7c"
	case strings.HasPrefix(kind, "video/"):
		hash = "98178bd2173d947a"
	default:
		for _, f := range fileIcons {
			if f.name.MatchString(name) {
				hash = f.hash
				break
			}
		}
	}
	return "https://discord.com/assets/" + hash + ".svg"
}
