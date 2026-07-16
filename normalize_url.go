package main

import (
	"fmt"
	"net/url"
	"strings"
)

func normalizeURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	host := strings.ToLower(parsedURL.Host)
	if host == "" {
		return "", fmt.Errorf("missing host")
	}

	path := strings.TrimRight(parsedURL.Path, "/")
	return host + path, nil
}
