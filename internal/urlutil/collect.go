package urlutil

import (
	"fmt"
	"os"
	"strings"
)

func CollectURLs(args []string, listPath string, stripTracking bool) ([]string, error) {
	urls := addCleanedURLs(args, stripTracking)

	if listPath != "" {
		fileURLs, err := urlsFromFile(listPath)
		if err != nil {
			return nil, fmt.Errorf("cannot read URL list file %q: %w", listPath, err)
		}
		urls = append(urls, addCleanedURLs(fileURLs, stripTracking)...)
	}

	urls = unique(urls)

	if len(urls) == 0 {
		return nil, fmt.Errorf("no valid URLs provided")
	}

	return urls, nil
}

func urlsFromFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var urls []string
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		urls = append(urls, trimmed)
	}

	return urls, nil
}

func unique[T comparable](slice []T) []T {
	seen := make(map[T]struct{}, len(slice))
	result := make([]T, 0, len(slice))

	for _, item := range slice {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}

	return result
}
