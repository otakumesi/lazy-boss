package main

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	fence      = regexp.MustCompile("(?s)```.*?```")
	inlineCode = regexp.MustCompile("`[^`\n]+`")
	heading    = regexp.MustCompile(`(?m)^#+ .*$`)
	notAnAsk   = []*regexp.Regexp{
		regexp.MustCompile(`「[^「」\n]*」`),
		regexp.MustCompile(`[^。\n]*(お返事|判断)[^。\n]*(ありません|要りません|不要です|必要はな)[^。\n]*`),
		regexp.MustCompile(`[^。\n]*(たら|れば|場合は|ときは)[^。\n]*(止め|止ま|中断)[^。\n]*(お返事|判断)を?お?待ちます[^。\n]*`),
		regexp.MustCompile(`判断してほしいこと[*：:\s\x{3000}]*(なし|ありません)`),
		regexp.MustCompile(`(?i)\b(no|not|nothing|without)\b[^.,;\n]{0,20}\b(waiting (for|on) you|(your|a) (approval|decision|reply|answer|input))\b`),
	}
	askAnywhere = regexp.MustCompile("(?i)```reply|お返事待ち|(お返事|ご?判断)を?お?(待ち|待って|願い)|(判断して|決めて)(ほしい|いただ|ください)|承認をお願い" +
		`|\b(waiting (for|on)|need) your (approval|decision|reply|answer|input|go-ahead)\b`)
	askAtEnd = regexp.MustCompile(`(?i)(です|ます|ました|でしょう|ません|ましょう)か[？?。]|どうしますか|教えてください|と(言って|返信して|答えて|送って)ください` +
		`|\?(["'*_)\s]|$)|\blet me know (which|whether|what|how)\b|\bplease (confirm|approve|choose|decide)\b`)
)

func blank(s string) string { return strings.Repeat(" ", len(s)) }

func tailStart(s string, runes int) int {
	i := len(s)
	for ; runes > 0 && i > 0; runes-- {
		_, size := utf8.DecodeLastRuneInString(s[:i])
		i -= size
	}
	return i
}

func blankInlineCode(s string) string {
	b := []byte(s)
	for _, m := range inlineCode.FindAllStringIndex(s, -1) {
		if (m[0] > 0 && s[m[0]-1] == '`') || (m[1] < len(s) && s[m[1]] == '`') {
			continue
		}
		copy(b[m[0]:m[1]], blank(s[m[0]:m[1]]))
	}
	return string(b)
}

func ending(text string) string {
	paragraphs := strings.Split(strings.TrimSpace(fence.ReplaceAllString(text, "")), "\n\n")
	last := paragraphs[len(paragraphs)-1]
	return last[tailStart(last, 300):]
}

func askIn(text string) string {
	body := fence.ReplaceAllStringFunc(text, func(block string) string {
		if strings.HasPrefix(block, "```reply") {
			return block
		}
		return blank(block)
	})
	body = blankInlineCode(body)
	for _, p := range notAnAsk {
		body = p.ReplaceAllStringFunc(body, blank)
	}
	var start int
	if hit := askAnywhere.FindStringIndex(body); hit != nil {
		start = hit[0]
	} else {
		body = heading.ReplaceAllStringFunc(body, blank)
		tail := tailStart(body, 400)
		hit := askAtEnd.FindStringIndex(body[tail:])
		if hit == nil {
			return ""
		}
		start = tail + hit[0]
	}
	return text[strings.LastIndex(text[:start], "\n")+1:]
}
