package processor

import (
	"music-support/internal/model"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	// HTML tags to strip completely (match opening+content+closing for each tag type)
	stripNavRe      = regexp.MustCompile(`(?is)<nav[^>]*>.*?</nav>`)
	stripFooterRe   = regexp.MustCompile(`(?is)<footer[^>]*>.*?</footer>`)
	stripHeaderRe   = regexp.MustCompile(`(?is)<header[^>]*>.*?</header>`)
	stripAsideRe    = regexp.MustCompile(`(?is)<aside[^>]*>.*?</aside>`)
	stripScriptRe   = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	stripStyleRe    = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	stripNoscriptRe = regexp.MustCompile(`(?is)<noscript[^>]*>.*?</noscript>`)
	stripIframeRe   = regexp.MustCompile(`(?is)<iframe[^>]*>.*?</iframe>`)
	stripFormRe     = regexp.MustCompile(`(?is)<form[^>]*>.*?</form>`)
	stripSelfCloseRe = regexp.MustCompile(`(?i)<(?:br|hr|img|input|meta|link)\s*[^>]*/?>`)

	// Remaining HTML tags (just remove the tag, keep content)
	htmlTagsRe = regexp.MustCompile(`</?(?:div|span|p|section|article|main|figure|figcaption|ul|ol|li|dl|dt|dd|table|thead|tbody|tr|th|td|caption|colgroup|col|a|strong|em|b|i|u|h[1-6]|blockquote|pre|code|sup|sub|abbr|mark|small|del|ins|kbd|var|samp|output|details|summary|dialog|menu)[^>]* /?>`)

	// Wikipedia-specific noise
	wikiNavRe      = regexp.MustCompile(`(?i)\[edit\]|\[citation needed\]|\[\d+\]`)
	wikiTableRe    = regexp.MustCompile(`(?s)\{\|.*?\|\}`)
	wikiTemplateRe = regexp.MustCompile(`(?s)\{\{[^}]*\}\}`)
	wikiCategoryRe = regexp.MustCompile(`(?i)\[\[Category:[^\]]*\]\]`)

	// Common noise patterns
	multiBlankRe  = regexp.MustCompile(`\n{3,}`)
	multiSpaceRe  = regexp.MustCompile(`(?m)^[\t ]+`)
	emptyHeadingRe = regexp.MustCompile(`(?m)^#{1,6}\s*$`)

	// Link artifacts [text](url) -> text (keep markdown links but clean artifacts)
	bareBracketRe = regexp.MustCompile(`\[(\d+)\]`)

	// Snippet extraction: strip markdown formatting for plain-text summary
	snippetMdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	snippetMdRe     = regexp.MustCompile(`[#*_~` + "`" + `>\[\]()]`)
	snippetMultiSpRe = regexp.MustCompile(`\s+`)
	noiseLineRe     = regexp.MustCompile(`(?i)^(jump to|skip to|navigation|menu|search|log in|sign up|cookie|privacy|terms|featured article|page semi|from wikipedia|contents|toggle|edit\b)`)
)

// CleanMarkdown cleans raw scraped markdown content
func CleanMarkdown(raw string) string {
	if raw == "" {
		return ""
	}

	s := raw

	// 1. Strip nav/footer/script blocks entirely
	s = stripNavRe.ReplaceAllString(s, "")
	s = stripFooterRe.ReplaceAllString(s, "")
	s = stripHeaderRe.ReplaceAllString(s, "")
	s = stripAsideRe.ReplaceAllString(s, "")
	s = stripScriptRe.ReplaceAllString(s, "")
	s = stripStyleRe.ReplaceAllString(s, "")
	s = stripNoscriptRe.ReplaceAllString(s, "")
	s = stripIframeRe.ReplaceAllString(s, "")
	s = stripFormRe.ReplaceAllString(s, "")
	s = stripSelfCloseRe.ReplaceAllString(s, "")

	// 2. Strip remaining HTML tags (keep content)
	s = htmlTagsRe.ReplaceAllString(s, "")

	// 3. Wikipedia noise
	s = wikiNavRe.ReplaceAllString(s, "")
	s = wikiTableRe.ReplaceAllString(s, "")
	s = wikiTemplateRe.ReplaceAllString(s, "")
	s = wikiCategoryRe.ReplaceAllString(s, "")

	// 4. Clean bare citation brackets [1] [2] etc.
	s = bareBracketRe.ReplaceAllString(s, "")

	// 5. Remove empty headings
	s = emptyHeadingRe.ReplaceAllString(s, "")

	// 6. Normalize leading whitespace on each line
	s = multiSpaceRe.ReplaceAllString(s, "")

	// 7. Collapse multiple blank lines into max 2
	s = multiBlankRe.ReplaceAllString(s, "\n\n")

	// 8. Trim
	s = strings.TrimSpace(s)

	return s
}

// ExtractSnippet generates a short plain-text summary from cleaned markdown content
func ExtractSnippet(content string, maxRunes int) string {
	if content == "" {
		return ""
	}
	s := content

	// Remove markdown links: [text](url) -> text
	s = snippetMdLinkRe.ReplaceAllString(s, "$1")

	// Remove markdown formatting chars: # * _ ~ ` > [ ]
	s = snippetMdRe.ReplaceAllString(s, "")

	// Collapse whitespace
	s = snippetMultiSpRe.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)

	// Find a good starting point — skip noise and very short lines
	lines := strings.Split(s, "\n")
	found := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if utf8.RuneCountInString(line) < 40 {
			continue
		}
		if noiseLineRe.MatchString(line) {
			continue
		}
		s = line
		found = true
		break
	}
	if !found && len(lines) > 0 {
		// Fallback: use the longest line
		longest := ""
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if utf8.RuneCountInString(trimmed) > utf8.RuneCountInString(longest) {
				longest = trimmed
			}
		}
		if longest != "" {
			s = longest
		}
	}

	// Truncate to maxRunes at word boundary
	if utf8.RuneCountInString(s) > maxRunes {
		runes := []rune(s)
		s = string(runes[:maxRunes])
		if idx := strings.LastIndex(s, " "); idx > maxRunes/2 {
			s = s[:idx]
		}
		s += "..."
	}

	return s
}

// CleanSection cleans all items in a section and generates snippets
func CleanSection(section *model.Section) *model.Section {
	if section == nil {
		return nil
	}
	cleaned := &model.Section{
		Title: section.Title,
		Items: make([]model.ContentItem, 0, len(section.Items)),
	}
	for _, item := range section.Items {
		content := CleanMarkdown(item.Content)
		if content == "" {
			continue
		}
		cleaned.Items = append(cleaned.Items, model.ContentItem{
			SourceTitle: item.SourceTitle,
			SourceURL:   item.SourceURL,
			Content:     content,
			Snippet:     ExtractSnippet(content, 280),
		})
	}
	if len(cleaned.Items) == 0 {
		return nil
	}
	return cleaned
}

// CleanResult cleans all sections in a ResearchResult
func CleanResult(result *model.ResearchResult) *model.ResearchResult {
	result.Biography = CleanSection(result.Biography)
	result.CreativeBackground = CleanSection(result.CreativeBackground)
	result.MusicTheory = CleanSection(result.MusicTheory)
	result.Reviews = CleanSection(result.Reviews)
	return result
}
