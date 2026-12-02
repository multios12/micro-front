package titlemarkup

import (
	"html"
	"html/template"
	"regexp"
	"strings"
)

const BrandColor = "#d97706"

type Style struct {
	Bold   bool
	Italic bool
	Color  string
}

type Segment struct {
	Text  string
	Style Style
	Break bool
}

var decoration = regexp.MustCompile(`\*\*([^*]+)\*\*|\*([^*]+)\*|\[([^\[\]]+)\]\{color=([a-zA-Z]+|#[0-9a-fA-F]{3}(?:[0-9a-fA-F]{3})?)\}`)
var separator = regexp.MustCompile(`\\\||\|`)

func Parse(source string) []Segment {
	var segments []Segment
	appendText := func(text string, style Style) {
		offset := 0
		for _, match := range separator.FindAllStringIndex(text, -1) {
			if match[0] > offset {
				segments = append(segments, Segment{Text: text[offset:match[0]], Style: style})
			}
			segments = append(segments, Segment{Text: "|", Style: style, Break: match[1]-match[0] == 1})
			offset = match[1]
		}
		if offset < len(text) {
			segments = append(segments, Segment{Text: text[offset:], Style: style})
		}
	}

	offset := 0
	for _, match := range decoration.FindAllStringSubmatchIndex(source, -1) {
		appendText(source[offset:match[0]], Style{})
		switch {
		case match[2] >= 0:
			appendText(source[match[2]:match[3]], Style{Bold: true})
		case match[4] >= 0:
			appendText(source[match[4]:match[5]], Style{Italic: true})
		default:
			color := source[match[8]:match[9]]
			if strings.EqualFold(color, "brand") {
				color = BrandColor
			}
			appendText(source[match[6]:match[7]], Style{Color: color})
		}
		offset = match[1]
	}
	appendText(source[offset:], Style{})
	return segments
}

func Plain(source string) string {
	var result strings.Builder
	for _, segment := range Parse(source) {
		if !segment.Break {
			result.WriteString(segment.Text)
		}
	}
	return result.String()
}

func HTML(source string) template.HTML {
	var result strings.Builder
	for _, segment := range Parse(source) {
		if segment.Break {
			continue
		}
		escaped := html.EscapeString(segment.Text)
		switch style := segment.Style; {
		case style.Bold:
			result.WriteString("<strong>" + escaped + "</strong>")
		case style.Italic:
			result.WriteString("<em>" + escaped + "</em>")
		case style.Color != "":
			result.WriteString(`<span style="color:` + style.Color + `">` + escaped + "</span>")
		default:
			result.WriteString(escaped)
		}
	}
	// Text is escaped and color values are restricted by the parser.
	return template.HTML(result.String())
}
