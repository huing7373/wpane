package internal

import (
	"fmt"
	"strings"
)

var keyMap = map[string]string{
	"Enter":     "\r",
	"Tab":       "\t",
	"Escape":    "\x1b",
	"Space":     " ",
	"Backspace": "\x7f",
	"Delete":    "\x1b[3~",
	"Up":        "\x1b[A",
	"Down":      "\x1b[B",
	"Left":      "\x1b[D",
	"Right":     "\x1b[C",
}

func ResolveKey(name string) string {
	if v, ok := keyMap[name]; ok {
		return v
	}
	if strings.HasPrefix(name, "C-") && len(name) == 3 {
		ch := name[2]
		if ch >= 'a' && ch <= 'z' {
			return fmt.Sprintf("%c", ch-'a'+1)
		}
	}
	return name
}
