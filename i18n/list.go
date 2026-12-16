package i18n

import "strings"

// Alternatives lists items in lang as alternatives: "a, b or c" in English and "a, b ou c" in French.
func Alternatives(lang Language, items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	head := strings.Join(items[:len(items)-1], ", ")
	return head + " " + lang.alternativeWord() + " " + items[len(items)-1]
}

func (l Language) alternativeWord() string {
	switch l {
	case English:
		return "or"
	case French:
		return "ou"
	}
	return ""
}
