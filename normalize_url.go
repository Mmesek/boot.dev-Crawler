package main
import (
	"net/url"
	"strings"
)

func normalizeURL(inputURL string) (string, error) {
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		return "", err
	}

	// Remove scheme
	parsedURL.Scheme = ""

	// Remove port if it's the default port for the scheme
	if parsedURL.Port() != "" {
		if (parsedURL.Scheme == "http" && parsedURL.Port() == "80") || (parsedURL.Scheme == "https" && parsedURL.Port() == "443") {
			parsedURL.Host = strings.Split(parsedURL.Host, ":")[0]
		}
	}

	// Remove trailing slash if present
	if strings.HasSuffix(parsedURL.Path, "/") {
		parsedURL.Path = strings.TrimSuffix(parsedURL.Path, "/")
	}

	// Remove fragment if present
	parsedURL.Fragment = ""

	// Reconstruct the URL
	normalizedURL := parsedURL.String()

	// Remove the leading "//" if present
	if strings.HasPrefix(normalizedURL, "//") {
		normalizedURL = normalizedURL[2:]
	}

	return normalizedURL, nil
}