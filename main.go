package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"sync"
)

func main() {
	args := os.Args[1:]

	if len(args) < 3 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", args[0])

	baseURL, err := url.Parse(args[0])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	maxConcurrency, err := strconv.Atoi(args[1])
	if err != nil || maxConcurrency < 1 {
		fmt.Println("invalid max concurrency")
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(args[2])
	if err != nil || maxPages < 1 {
		fmt.Println("invalid max pages")
		os.Exit(1)
	}

	cfg := config{
		pages:              map[string]PageData{},
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go cfg.crawlPage(args[0])
	cfg.wg.Wait()

	if err := writeJSONReport(cfg.pages, "report.json"); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for normalizedURL, pageData := range cfg.pages {
		fmt.Printf("%s\n", normalizedURL)
		fmt.Printf("  title: %s\n", pageData.Heading)
		fmt.Printf("  links: %d\n", len(pageData.OutgoingLinks))
		fmt.Printf("  images: %d\n", len(pageData.ImageURLs))
	}
}
