package htmlutil

import (
	"regexp"
	"strings"
)

// ConvertHTMLToText converts HTML content to plain text by removing tags and entities
func ConvertHTMLToText(html string) string {
	if html == "" {
		return ""
	}

	// Check if this is actually HTML content
	if !strings.Contains(html, "<") || !strings.Contains(html, ">") {
		return html // Not HTML, return as-is
	}

	text := html

	// Remove script and style elements entirely
	scriptRegex := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	text = scriptRegex.ReplaceAllString(text, "")
	styleRegex := regexp.MustCompile(`(?i)<style[^>]*>.*?</style>`)
	text = styleRegex.ReplaceAllString(text, "")

	// Replace common block elements with newlines
	blockElements := []string{"div", "p", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "tr"}
	for _, element := range blockElements {
		// Opening tags
		openRegex := regexp.MustCompile(`(?i)<` + element + `[^>]*>`)
		text = openRegex.ReplaceAllString(text, "\n")
		
		// Closing tags
		closeRegex := regexp.MustCompile(`(?i)</` + element + `>`)
		text = closeRegex.ReplaceAllString(text, "\n")
	}

	// Handle self-closing br tags
	brRegex := regexp.MustCompile(`(?i)<br\s*/?>`)
	text = brRegex.ReplaceAllString(text, "\n")

	// Remove all remaining HTML tags
	tagRegex := regexp.MustCompile(`<[^>]*>`)
	text = tagRegex.ReplaceAllString(text, "")

	// Decode common HTML entities
	entities := map[string]string{
		"&amp;":    "&",
		"&lt;":     "<",
		"&gt;":     ">",
		"&quot;":   "\"",
		"&apos;":   "'",
		"&nbsp;":   " ",
		"&#x27;":   "'",
		"&#x2F;":   "/",
		"&#39;":    "'",
		"&#47;":    "/",
	}

	for entity, replacement := range entities {
		text = strings.ReplaceAll(text, entity, replacement)
	}

	// Clean up whitespace
	// Replace multiple consecutive newlines with double newlines
	multiNewlineRegex := regexp.MustCompile(`\n\s*\n\s*\n+`)
	text = multiNewlineRegex.ReplaceAllString(text, "\n\n")

	// Replace multiple spaces with single space
	multiSpaceRegex := regexp.MustCompile(`[ \t]+`)
	text = multiSpaceRegex.ReplaceAllString(text, " ")

	// Trim whitespace from each line
	lines := strings.Split(text, "\n")
	var cleanLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}

	text = strings.Join(cleanLines, "\n")
	return strings.TrimSpace(text)
}

// IsHTMLContent checks if the content appears to be HTML
func IsHTMLContent(content string) bool {
	content = strings.TrimSpace(content)
	return strings.HasPrefix(strings.ToLower(content), "<!doctype html") ||
		strings.HasPrefix(strings.ToLower(content), "<html") ||
		(strings.Contains(content, "<") && strings.Contains(content, ">") && 
		 (strings.Contains(strings.ToLower(content), "<head>") || 
		  strings.Contains(strings.ToLower(content), "<body>") ||
		  strings.Contains(strings.ToLower(content), "<title>")))
}

// FormatResponseBody converts HTML responses to readable text, leaves other content as-is
func FormatResponseBody(body []byte) string {
	bodyStr := string(body)
	if IsHTMLContent(bodyStr) {
		return ConvertHTMLToText(bodyStr)
	}
	return bodyStr
}