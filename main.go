package main

import (
	"fmt"
	"os"
	"net/http"
	"net/url"
	"strings"
	"io"
	"sync"
	"strconv"
	"sort"
)

func getHTML(rawURL string) (string, error) {
	resp, err := http.Get(rawURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP status code: %d", resp.StatusCode)
	}

	if !strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
		return "", fmt.Errorf("response content-type is not text/html")
	}

	htmlBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(htmlBody), nil
}

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) map[string]int {
	// Make sure the rawCurrentURL is on the same domain as the rawBaseURL
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return pages
	}
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		return pages
	}
	if baseURL.Host != currentURL.Host {
		return pages
	}

	// Get a normalized version of the rawCurrentURL
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return pages
	}

	// If the pages map already has an entry for the normalized version of the current URL, just increment the count and be done
	if _, ok := pages[normalizedURL]; ok {
		pages[normalizedURL]++
		return pages
	}

	// Otherwise, add an entry to the pages map for the normalized version of the current URL, and set the count to 1
	pages[normalizedURL] = 1

	// Get the HTML from the current URL
	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		return pages
	}
	fmt.Println("Crawled:", rawCurrentURL)

	// Get all the URLs from the response body HTML
	urls, err := getURLsFromHTML(htmlBody, rawBaseURL)
	if err != nil {
		return pages
	}

	// Recursively crawl each URL on the page
	for _, url := range urls {
		pages = crawlPage(rawBaseURL, url, pages)
	}

	return pages
}
type config struct {
	pages              map[string]int
	baseURL            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func (cfg *config) crawlPage(rawCurrentURL string) {
	// Check if we've reached the max number of pages
	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	// Make sure the rawCurrentURL is on the same domain as the rawBaseURL
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		return
	}
	if cfg.baseURL.Host != currentURL.Host {
		return
	}

	// Get a normalized version of the rawCurrentURL
	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		return
	}

	// Add a page visit
	isFirst := cfg.addPageVisit(normalizedURL)
	if !isFirst {
		return
	}

	// Get the HTML from the current URL
	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		return
	}
	fmt.Println("Crawled:", rawCurrentURL)

	// Get all the URLs from the response body HTML
	urls, err := getURLsFromHTML(htmlBody, rawCurrentURL)
	if err != nil {
		return
	}

	// Recursively crawl each URL on the page
	for _, url := range urls {
		cfg.wg.Add(1)
		go func(url string) {
			defer func() {
				<-cfg.concurrencyControl
				cfg.wg.Done()
			}()
			cfg.concurrencyControl <- struct{}{}
			cfg.crawlPage(url)
		}(url)
	}
}

func (cfg *config) addPageVisit(normalizedURL string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	if _, ok := cfg.pages[normalizedURL]; ok {
		cfg.pages[normalizedURL]++
		return false
	}
	cfg.pages[normalizedURL] = 1
	return true
}

type page struct {
	url  string
	count int
}

func printReport(pages map[string]int, baseURL string) {
	fmt.Printf("=============================\n")
	fmt.Printf("  REPORT for %s\n", baseURL)
	fmt.Printf("=============================\n")

	var pageSlice []page
	for url, count := range pages {
		pageSlice = append(pageSlice, page{url, count})
	}

	sort.Slice(pageSlice, func(i, j int) bool {
		if pageSlice[i].count == pageSlice[j].count {
			return pageSlice[i].url < pageSlice[j].url
		}
		return pageSlice[i].count > pageSlice[j].count
	})

	for _, p := range pageSlice {
		fmt.Printf("Found %d internal links to %s\n", p.count, p.url)
	}
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("usage: ./crawler URL maxConcurrency maxPages")
		os.Exit(1)
	}

	baseURL, err := url.Parse(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	maxConcurrency, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	maxPages, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("starting crawl of: %s\n", baseURL)

	cfg := &config{
		pages:              make(map[string]int),
		baseURL:            baseURL,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Add(1)
	go func() {
		defer cfg.wg.Done()
		cfg.concurrencyControl <- struct{}{}
		cfg.crawlPage(baseURL.String())
	}()

	cfg.wg.Wait()
	printReport(cfg.pages, cfg.baseURL.String())
	//fmt.Println("Crawl complete. Pages crawled:")
	//for url, count := range cfg.pages {
	//	fmt.Printf("%s: %d\n", url, count)
	//}
}