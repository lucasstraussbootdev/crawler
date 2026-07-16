package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetURLsFromHTML(t *testing.T) {
	baseURL := mustParseURL(t, "https://crawler-test.com")
	tests := []struct {
		name     string
		html     string
		expected []string
	}{
		{
			name:     "absolute link",
			html:     `<html><body><a href="https://crawler-test.com"><span>Boot.dev</span></a></body></html>`,
			expected: []string{"https://crawler-test.com"},
		},
		{
			name:     "relative link",
			html:     `<html><body><a href="/blog/post">Blog</a></body></html>`,
			expected: []string{"https://crawler-test.com/blog/post"},
		},
		{
			name: "all links",
			html: `<html><body>
				<a href="/blog">Blog</a>
				<a href="https://crawler-test.com/about">About</a>
				<a href="contact">Contact</a>
			</body></html>`,
			expected: []string{
				"https://crawler-test.com/blog",
				"https://crawler-test.com/about",
				"https://crawler-test.com/contact",
			},
		},
		{
			name:     "missing href ignored",
			html:     `<html><body><a>Missing</a><a href="">Empty</a></body></html>`,
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getURLsFromHTML(tc.html, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	baseURL := mustParseURL(t, "https://crawler-test.com")
	tests := []struct {
		name     string
		html     string
		expected []string
	}{
		{
			name:     "relative image",
			html:     `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			expected: []string{"https://crawler-test.com/logo.png"},
		},
		{
			name:     "absolute image",
			html:     `<html><body><img src="https://cdn.crawler-test.com/logo.png"></body></html>`,
			expected: []string{"https://cdn.crawler-test.com/logo.png"},
		},
		{
			name: "all images",
			html: `<html><body>
				<img src="/logo.png" alt="Logo">
				<img src="images/banner.jpg" alt="Banner">
				<img src="https://crawler-test.com/avatar.webp" alt="Avatar">
			</body></html>`,
			expected: []string{
				"https://crawler-test.com/logo.png",
				"https://crawler-test.com/images/banner.jpg",
				"https://crawler-test.com/avatar.webp",
			},
		},
		{
			name:     "missing src ignored",
			html:     `<html><body><img alt="Missing"><img src=""></body></html>`,
			expected: []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getImagesFromHTML(tc.html, baseURL)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func mustParseURL(t *testing.T, rawURL string) *url.URL {
	t.Helper()
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("couldn't parse URL %q: %v", rawURL, err)
	}
	return parsedURL
}
