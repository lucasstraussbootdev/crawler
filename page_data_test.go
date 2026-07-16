package main

import (
	"reflect"
	"testing"
)

func TestExtractPageData(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := `<html><body>
		<h1>Test Title</h1>
		<p>This is the first paragraph.</p>
		<a href="/link1">Link 1</a>
		<img src="/image1.jpg" alt="Image 1">
	</body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/link1"},
		ImageURLs:      []string{"https://crawler-test.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataFallbacks(t *testing.T) {
	inputURL := "https://crawler-test.com/blog/"
	inputBody := `<html><body>
		<p>Outside paragraph.</p>
		<h2>Fallback Heading</h2>
		<main>
			<p>Main paragraph.</p>
			<a href="../about">About</a>
			<img src="hero.png" alt="Hero">
		</main>
	</body></html>`

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com/blog/",
		Heading:        "Fallback Heading",
		FirstParagraph: "Main paragraph.",
		OutgoingLinks:  []string{"https://crawler-test.com/about"},
		ImageURLs:      []string{"https://crawler-test.com/blog/hero.png"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}

func TestExtractPageDataEmptyPage(t *testing.T) {
	inputURL := "https://crawler-test.com"
	inputBody := "<html><body></body></html>"

	actual := extractPageData(inputBody, inputURL)

	expected := PageData{
		URL:            "https://crawler-test.com",
		Heading:        "",
		FirstParagraph: "",
		OutgoingLinks:  []string{},
		ImageURLs:      []string{},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}
