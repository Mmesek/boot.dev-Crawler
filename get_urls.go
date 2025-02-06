package main

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

func getURLsFromHTML(htmlBody, rawBaseURL string) ([]string, error) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		return nil, err
	}

	var urls []string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					href, err := url.Parse(a.Val)
					if err != nil {
						continue
					}
					if href.Scheme == "" {
						href.Scheme = baseURL.Scheme
						href.Host = baseURL.Host
					}
					urls = append(urls, href.String())
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}

	r := strings.NewReader(htmlBody)
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	f(doc)

	return urls, nil
}
