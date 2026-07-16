package main

import "testing"

func TestGetHeadingFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name:     "h1 basic",
			html:     "<html><body><h1>Test Title</h1></body></html>",
			expected: "Test Title",
		},
		{
			name:     "h2 fallback",
			html:     "<html><body><h2>Fallback Title</h2></body></html>",
			expected: "Fallback Title",
		},
		{
			name:     "h1 preferred over h2",
			html:     "<html><body><h1>Main Title</h1><h2>Fallback Title</h2></body></html>",
			expected: "Main Title",
		},
		{
			name:     "no heading",
			html:     "<html><body><p>No heading here.</p></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getHeadingFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name: "main paragraph priority",
			html: `<html><body>
				<p>Outside paragraph.</p>
				<main>
					<p>Main paragraph.</p>
				</main>
			</body></html>`,
			expected: "Main paragraph.",
		},
		{
			name:     "first paragraph fallback",
			html:     "<html><body><p>First paragraph.</p><p>Second paragraph.</p></body></html>",
			expected: "First paragraph.",
		},
		{
			name:     "first main paragraph",
			html:     "<html><body><main><p>First main paragraph.</p><p>Second main paragraph.</p></main></body></html>",
			expected: "First main paragraph.",
		},
		{
			name:     "no paragraph",
			html:     "<html><body><h1>No paragraph here.</h1></body></html>",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.html)
			if actual != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}
