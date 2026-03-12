package urlutil

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

var (
	ErrEmptyURL          = errors.New("empty URL")
	ErrUnsupportedScheme = errors.New("unsupported URL scheme (only http/https allowed)")
)

func cleanURL(raw string, stripTracking bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrEmptyURL
	}
	raw = strings.Trim(raw, `"'`) // Handle "https://..." or 'https://...'

	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	// handle mission scheme (default to https for privacy)
	if u.Scheme == "" {
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
			u, err = url.Parse(raw)
			if err != nil {
				return "", err
			}
		} else if u.Host == "" && u.Path != "" {
			parts := strings.SplitN(u.Path, "/", 2)
			u.Host = parts[0]
			if len(parts) > 1 {
				u.Path = "/" + parts[1]
			} else {
				u.Path = "/"
			}
			u.Scheme = "https"
		} else {
			u.Scheme = "https"
		}
	}

	// Restrict schemes (honor explicit http)
	schemeLower := strings.ToLower(u.Scheme)
	if schemeLower != "http" && schemeLower != "https" {
		return "", ErrUnsupportedScheme
	}
	u.Scheme = schemeLower // Normalize case

	if stripTracking {
		q := u.Query()
		for k := range q {
			lowerK := strings.ToLower(k)

			if strings.HasPrefix(lowerK, "utm_") || lowerK == "fbclid" || lowerK == "gclid" {
				q.Del(k)
			}
		}

		u.RawQuery = q.Encode()
	}

	u.Fragment = ""

	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		u.Host = u.Hostname()
	}

	return u.String(), nil
}

func addCleanedURLs(rawURLs []string, stripTracking bool) []string {
	var result []string
	for _, raw := range rawURLs {
		cleaned, err := cleanURL(raw, stripTracking)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Skipping invalid URL %q: %v\n", raw, err)
			continue
		}
		result = append(result, cleaned)
	}
	return result
}
