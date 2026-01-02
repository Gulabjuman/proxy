package proxy

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func RewriteHTML(originalBody []byte, targetHost string) []byte {
	bodyStr := string(originalBody)

	// Inject Script safely
	scriptInjection := `<script src="http://localhost:8080/eden.js"></script>`
	if strings.Contains(bodyStr, "</head>") {
		bodyStr = strings.Replace(bodyStr, "</head>", scriptInjection+"</head>", 1)
	} else {
		bodyStr = scriptInjection + bodyStr
	}

	// Advanced Regex Rewriting
	attributeRegex := regexp.MustCompile(`(href|src|action|data-src)=["'](https?://[^"']*)["']`)
	bodyStr = attributeRegex.ReplaceAllStringFunc(bodyStr, func(match string) string {
		parts := attributeRegex.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		attr := parts[1]
		originalURL := parts[2]

		parsedURL, err := url.Parse(originalURL)
		if err != nil {
			return match
		}

		// Only rewrite if it belongs to our target
		if strings.Contains(parsedURL.Host, targetHost) {
			newURL := parsedURL.Path
			if parsedURL.RawQuery != "" {
				newURL += "?" + parsedURL.RawQuery
			}
			if parsedURL.Fragment != "" {
				newURL += "#" + parsedURL.Fragment
			}
			return fmt.Sprintf(`%s="%s"`, attr, newURL)
		}
		return match
	})

	return []byte(bodyStr)
}
