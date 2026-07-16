# Web Crawler

A Go CLI web crawler built for the Boot.dev crawler project.

It crawls internal links on a site, extracts page headings, first paragraphs, outgoing links, and image URLs, then writes the results to `report.json`.

## Run

```bash
go run . "https://learnwebscraping.dev/practice/ecommerce/" 3 25
```

Arguments:

```text
go run . URL maxConcurrency maxPages
```

## Test

```bash
go test ./...
```

## Build

```bash
go build -o crawler
./crawler "https://learnwebscraping.dev/practice/ecommerce/" 3 25
```
