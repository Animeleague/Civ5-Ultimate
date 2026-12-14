package main

import (
	"encoding/xml"
	"html"
	"regexp"
	"strings"
)

type feature struct{ Title, Short, Full string }

var (
	lineCode      = regexp.MustCompile(`(?i)\[(?:NEWLINE|BR)\]|<br\s*/?>`)
	colourCode    = regexp.MustCompile(`(?i)\[(?:COLOR_[^\]]+|ENDCOLOR|ENDLINK|LINK=[^\]]+|BOLD|ENDBOLD)\]`)
	iconCode      = regexp.MustCompile(`(?i)\[ICON_([A-Z0-9_]+)\]`)
	folderVersion = regexp.MustCompile(`(?i)\s*\(v\s*\d+\)$`)
	category      = regexp.MustCompile(`(?i)^(?:Units|Ultimate)\s+-\s+`)
	separator     = regexp.MustCompile(`^[-=_]{4,}$`)
	placeholder   = regexp.MustCompile(`(?i)^(?:(?:please )?(?:see|visit|check|refer to) .{0,65}workshop(?: page)?[.!]?|https?://\S+|TXT_KEY_\w+)$`)
)

func cleanFeature(s string) string {
	s = html.UnescapeString(s)
	s = lineCode.ReplaceAllString(s, "\n")
	s = colourCode.ReplaceAllString(s, "")
	s = iconCode.ReplaceAllStringFunc(s, func(token string) string {
		name := strings.ToLower(token[6 : len(token)-1])
		if name == "bullet" {
			return "• "
		}
		return " " + strings.ReplaceAll(name, "_", " ") + " "
	})
	var out []string
	for _, raw := range strings.Split(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"), "\n") {
		line := strings.Join(strings.Fields(raw), " ")
		if separator.MatchString(line) {
			line = ""
		}
		if line != "" || len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, line)
		}
	}
	plain := strings.TrimSpace(strings.Join(out, "\n"))
	if placeholder.MatchString(plain) {
		return ""
	}
	return plain
}

func overview(s string) string {
	s = strings.Join(strings.Fields(strings.SplitN(s, "\n", 2)[0]), " ")
	runes := []rune(s)
	if len(runes) <= 145 {
		return s
	}
	first := string(runes[:144])
	if end := strings.Index(first, ". "); end >= 40 {
		return first[:end+1]
	}
	if end := strings.LastIndex(first, " "); end > 0 {
		first = first[:end]
	}
	return strings.TrimRight(first, ",. ") + "…"
}

func readFeature(folder string, data []byte) feature {
	var m struct {
		Title       string `xml:"Properties>Name"`
		Teaser      string `xml:"Properties>Teaser"`
		Description string `xml:"Properties>Description"`
	}
	fallback := folderVersion.ReplaceAllString(folder, "")
	if xml.Unmarshal(data, &m) != nil {
		return feature{Title: fallback}
	}
	title := cleanFeature(m.Title)
	if title == "" {
		title = fallback
	}
	name := category.ReplaceAllString(title, "")
	if name == "" {
		name = title
	}
	short, full := cleanFeature(m.Teaser), cleanFeature(m.Description)
	if strings.EqualFold(short, name) || strings.EqualFold(short, title) {
		short = ""
	}
	if strings.EqualFold(full, name) || strings.EqualFold(full, title) {
		full = ""
	}
	if short == "" {
		short = full
	}
	if full == "" {
		full = short
	}
	return feature{name, overview(short), full}
}
