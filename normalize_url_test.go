package main

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name     string
		inputURL string
		expected string
	}{
		{
			name:     "remove https scheme",
			inputURL: "https://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove http scheme",
			inputURL: "http://www.boot.dev/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "remove trailing slash",
			inputURL: "https://www.boot.dev/blog/path/",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "normalize root path",
			inputURL: "https://www.boot.dev/",
			expected: "www.boot.dev",
		},
		{
			name:     "lowercase host",
			inputURL: "https://WWW.BOOT.DEV/blog/path",
			expected: "www.boot.dev/blog/path",
		},
		{
			name:     "keep nested path",
			inputURL: "https://www.boot.dev/blog/path/to/page",
			expected: "www.boot.dev/blog/path/to/page",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := normalizeURL(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestNormalizeURLInvalid(t *testing.T) {
	_, err := normalizeURL("not-a-url")
	if err == nil {
		t.Errorf("expected error for URL without host")
	}
}
