// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	_ "embed"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf16"
)

//go:embed tutorial.md
var tutorialMarkdown string

//go:embed tutorial-reverse.md
var reverseTutorialMarkdown string

//go:embed designs.md
var designsMarkdown string

type guideSpan struct {
	Start, End int
	Kind       string
	Bold       bool
	Link       string
}
type guideDocument struct {
	Text  string
	Spans []guideSpan
}

var mdLink = regexp.MustCompile(`\[([^\]]+)\]\((https://[^)]+)\)`)

func normalFancy(s string) string {
	// The supplied headings use mathematical bold italic Latin characters.
	// Render the same words with ordinary letters and native bold formatting.
	return strings.Map(func(r rune) rune {
		if r >= 0x1D468 && r <= 0x1D481 {
			return 'A' + r - 0x1D468
		}
		if r >= 0x1D482 && r <= 0x1D49B {
			return 'a' + r - 0x1D482
		}
		if r >= 0x1D7CE && r <= 0x1D7D7 {
			return '0' + r - 0x1D7CE
		}
		return r
	}, s)
}
func utf16Units(s string) int { return len(utf16.Encode([]rune(s))) }
func guideDoc(markdown string) guideDocument {
	var doc guideDocument
	var b strings.Builder
	pos := 0
	appendText := func(text, kind string, bold bool, link string) {
		if text == "" {
			return
		}
		n := utf16Units(text)
		if kind != "" || bold || link != "" {
			doc.Spans = append(doc.Spans, guideSpan{pos, pos + n, kind, bold, link})
		}
		b.WriteString(text)
		pos += n
	}
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	prevBlank := true
	for _, original := range lines {
		line := strings.TrimSpace(normalFancy(original))
		if line == "" {
			if !prevBlank {
				appendText("\r", "", false, "")
			}
			prevBlank = true
			continue
		}
		prevBlank = false
		kind := ""
		bold := false
		if strings.HasPrefix(line, "#") {
			level := len(line) - len(strings.TrimLeft(line, "#"))
			line = strings.TrimSpace(strings.TrimLeft(line, "#"))
			if a, z, ok := strings.Cut(line, "・"); ok {
				prefix := ""
				for _, r := range a {
					if r >= '0' && r <= '9' {
						prefix += string(r)
					}
				}
				if prefix != "" {
					prefix += ". "
				}
				line = prefix + z
			} else {
				line = strings.TrimLeftFunc(line, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
			}
			kind = "heading"
			if level >= 2 {
				kind = "subheading"
			}
			bold = true
			if strings.Contains(line, "IMPORTANT") || strings.HasPrefix(line, "DO NOT") {
				kind = "warning"
			}
		} else if strings.HasPrefix(line, "━") {
			kind = "divider"
		} else if strings.HasPrefix(line, "🟢") {
			kind = "good"
			line = "• " + strings.TrimSpace(strings.TrimPrefix(line, "🟢"))
		} else if strings.HasPrefix(line, "🟡") {
			kind = "caution"
			line = "• " + strings.TrimSpace(strings.TrimPrefix(line, "🟡"))
		} else if strings.HasPrefix(line, "🔴") {
			kind = "warning"
			line = "• " + strings.TrimSpace(strings.TrimPrefix(line, "🔴"))
		} else if strings.HasPrefix(line, "- ") {
			line = "• " + line[2:]
		}
		if strings.HasPrefix(line, "**") && strings.HasSuffix(line, "**") {
			bold = true
			line = strings.TrimSuffix(strings.TrimPrefix(line, "**"), "**")
		}
		if strings.Contains(line, "No FileZilla or FTP") {
			kind = "good"
		}
		if strings.HasPrefix(line, "However, decals") || strings.Contains(line, "DO NOT EXTRACT") || strings.Contains(line, "DO NOT CLOSE") {
			kind = "warning"
			bold = true
		}
		// Preserve all inline text; render Markdown emphasis and the exact Apollo link.
		pieces := strings.Split(line, "**")
		for i, q := range pieces {
			partBold := bold || i%2 == 1
			q = strings.ReplaceAll(q, "`", "")
			for len(q) > 0 {
				m := mdLink.FindStringSubmatchIndex(q)
				if m == nil {
					appendText(q, kind, partBold, "")
					break
				}
				appendText(q[:m[0]], kind, partBold, "")
				appendText(q[m[2]:m[3]], "link", true, q[m[4]:m[5]])
				q = q[m[1]:]
			}
		}
		appendText("\r", "", false, "")
	}
	doc.Text = b.String()
	return doc
}
