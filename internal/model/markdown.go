package model

import (
	"strings"
	"unicode/utf8"
)

type markdownMarker struct {
	token string
	kind  EntityKind
}

var markdownMarkers = []markdownMarker{
	{"**", EntityBold},
	{"__", EntityUnderline},
	{"~~", EntityStrike},
	{"||", EntitySpoiler},
	{"`", EntityCode},
	{"*", EntityItalic},
	{"_", EntityItalic},
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16RuneLen(r)
	}
	return n
}

func utf16RuneLen(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

// ParseMarkdown converts supported Markdown-like markup into plain text and
// Telegram-style entities with UTF-16 offsets.
func ParseMarkdown(text string) (string, []Entity) {
	plain, entities := parseMarkdownInline(text, 0)
	return plain, entities
}

func parseMarkdownInline(text string, depth int) (string, []Entity) {
	if depth > 8 {
		return text, nil
	}
	var b strings.Builder
	var entities []Entity
	offset := 0
	for i := 0; i < len(text); {
		if text[i] == '\\' && i+1 < len(text) {
			_, size := utf8.DecodeRuneInString(text[i+1:])
			part := text[i+1 : i+1+size]
			b.WriteString(part)
			offset += utf16Len(part)
			i += 1 + size
			continue
		}
		if strings.HasPrefix(text[i:], "```") {
			if end := strings.Index(text[i+3:], "```"); end >= 0 {
				inner := text[i+3 : i+3+end]
				inner = strings.TrimPrefix(inner, "\n")
				if len(inner) > 0 {
					entities = append(entities, Entity{Kind: EntityPre, Offset: offset, Length: utf16Len(inner)})
					b.WriteString(inner)
					offset += utf16Len(inner)
				}
				i = i + 3 + end + 3
				continue
			}
		}
		if text[i] == '[' {
			if label, url, consumed, ok := parseMarkdownLink(text[i:]); ok {
				entities = append(entities, Entity{
					Kind: EntityLink, Offset: offset, Length: utf16Len(label), URL: url,
				})
				b.WriteString(label)
				offset += utf16Len(label)
				i += consumed
				continue
			}
		}
		matched := false
		for _, marker := range markdownMarkers {
			if !strings.HasPrefix(text[i:], marker.token) {
				continue
			}
			start := i + len(marker.token)
			end := findClosingMarker(text, start, marker.token)
			if end < 0 {
				continue
			}
			inner := text[start:end]
			if inner == "" {
				continue
			}
			childPlain, childEntities := parseMarkdownInline(inner, depth+1)
			if childPlain == "" {
				continue
			}
			entities = append(entities, Entity{
				Kind: marker.kind, Offset: offset, Length: utf16Len(childPlain),
			})
			for _, child := range childEntities {
				child.Offset += offset
				entities = append(entities, child)
			}
			b.WriteString(childPlain)
			offset += utf16Len(childPlain)
			i = end + len(marker.token)
			matched = true
			break
		}
		if matched {
			continue
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		part := text[i : i+size]
		b.WriteString(part)
		offset += utf16Len(part)
		i += size
	}
	return b.String(), entities
}

func findClosingMarker(text string, from int, token string) int {
	for i := from; i+len(token) <= len(text); i++ {
		if strings.HasPrefix(text[i:], token) {
			if token == "*" || token == "_" {
				if i > from && text[i-1] == token[0] {
					continue
				}
			}
			return i
		}
	}
	return -1
}

func parseMarkdownLink(s string) (label, url string, consumed int, ok bool) {
	closeLabel := strings.Index(s, "](")
	if closeLabel <= 1 {
		return "", "", 0, false
	}
	rest := s[closeLabel+2:]
	closeURL := strings.Index(rest, ")")
	if closeURL <= 0 {
		return "", "", 0, false
	}
	label = s[1:closeLabel]
	url = rest[:closeURL]
	if strings.TrimSpace(url) == "" {
		return "", "", 0, false
	}
	return label, url, closeLabel + 2 + closeURL + 1, true
}
