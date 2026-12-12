package ui

import "regexp"

var gs2 = regexp.MustCompile(`(//[^\n]*|/\*(?s:.*?)\*/)|((?s:"[^"]*")|'[^'\n]*')|(0[xX][0-9a-fA-F]+[Ll]?|\d+\.\d*(?:[Ee]-?\d+)?[fFdD]?|\.\d+(?:[Ee]-?\d+)?[fFdD]?|\d+(?:[Ee]-?\d+)?[fFdDlL]?)|\b(class|extends|implements|import|instanceof|interface|native|package|volatile|throws|break|case|continue|default|do|else|elseif|for|function|if|in|return|switch|while|with|xor|public|const|enum)\b|\b((?i:true|false|nil|null|pi)|new|datablock)\b|\b(name)\b|\b((?i:this|thiso|temp|serverr|server|clientr|client|player))\b|\b([A-Za-z_][A-Za-z0-9_]*)\(|([{}();:,.])|([-~^@/%|=+*!?&<>\[\]])|\b[A-Za-z_][A-Za-z0-9_]*\b`)

var gs2Colors = []uint32{0xf8f8f2, 0x75715e, 0xe6db74, 0xbe84ff, 0xf92672, 0xf92672, 0x3f8c61, 0xf57900, 0xa6e22b, 0xffffff, 0xf92672}
