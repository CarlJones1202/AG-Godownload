package services

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const watch4BeautyBaseURL = "https://watch4beauty.com"

var (
	watch4BeautyPublishedPattern = regexp.MustCompile(`(?i)\bPublished\s+(\d{4}\.\d{2}\.\d{2})`)
	watch4BeautyRequestLimiter   struct {
		sync.Mutex
		lastRequest time.Time
	}
)

func fetchWatch4BeautyPage(pageURL string) (*goquery.Document, error) {
	watch4BeautyRequestLimiter.Lock()
	defer watch4BeautyRequestLimiter.Unlock()

	if wait := time.Until(watch4BeautyRequestLimiter.lastRequest.Add(time.Second)); wait > 0 {
		time.Sleep(wait)
	}
	doc, err := fetchPublicProviderPage(pageURL, "watch4beauty.com")
	watch4BeautyRequestLimiter.lastRequest = time.Now()
	return doc, err
}

func searchWatch4Beauty(query string) ([]GallerySearchResult, error) {
	querySlug := providerNameSlug(query)
	if querySlug == "" {
		return nil, fmt.Errorf("Watch4Beauty search query is required")
	}

	sitemapURL := watch4BeautyBaseURL + "/sitemap-models.xml"
	sitemap, err := fetchWatch4BeautyPage(sitemapURL)
	if err != nil {
		return nil, fmt.Errorf("Watch4Beauty model sitemap search failed: %w", err)
	}
	modelURLs := parseWatch4BeautyModelSitemap(sitemap, querySlug)

	results := make([]GallerySearchResult, 0)
	for _, modelURL := range modelURLs {
		modelDoc, err := fetchWatch4BeautyPage(modelURL)
		if err != nil {
			return nil, fmt.Errorf("Watch4Beauty model page search failed: %w", err)
		}
		modelResults, err := parseWatch4BeautyModelPage(modelDoc, modelURL, query)
		if err != nil {
			return nil, err
		}
		results = append(results, modelResults...)
	}
	return results, nil
}

func providerNameSlug(name string) string {
	words := extractNameWords(name)
	return strings.Join(words, "-")
}

func parseWatch4BeautyModelSitemap(doc *goquery.Document, querySlug string) []string {
	modelURLs := make([]string, 0, 1)
	doc.Find("loc").Each(func(_ int, location *goquery.Selection) {
		modelURL := strings.TrimSpace(location.Text())
		parsedURL, err := url.Parse(modelURL)
		if err != nil || !isAllowedPublicProviderURL(parsedURL, "watch4beauty.com") {
			return
		}
		pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
		if len(pathParts) != 2 || pathParts[0] != "models" || pathParts[1] != querySlug {
			return
		}
		modelURLs = append(modelURLs, parsedURL.String())
	})
	return modelURLs
}

func parseWatch4BeautyModelPage(doc *goquery.Document, modelURL, query string) ([]GallerySearchResult, error) {
	modelName := strings.TrimSpace(doc.Find("h1").First().Text())
	if modelName == "" {
		return nil, fmt.Errorf("Watch4Beauty model page did not contain a model name")
	}
	if normalizeGalleryName(modelName) != normalizeGalleryName(query) {
		return nil, fmt.Errorf("Watch4Beauty model page name %q did not match search alias %q", modelName, query)
	}

	results := make([]GallerySearchResult, 0)
	seen := make(map[string]bool)
	doc.Find("a[href^='/updates/']").Each(func(_ int, anchor *goquery.Selection) {
		href, ok := anchor.Attr("href")
		if !ok {
			return
		}
		galleryURL, err := providerAbsoluteURL(modelURL, href, "watch4beauty.com")
		if err != nil {
			return
		}
		parsedURL, err := url.Parse(galleryURL)
		if err != nil {
			return
		}
		pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
		if len(pathParts) != 2 || pathParts[0] != "updates" || seen[galleryURL] {
			return
		}
		seen[galleryURL] = true

		slug := pathParts[1]
		title := strings.TrimSpace(anchor.AttrOr("title", ""))
		if title == "" {
			title = strings.TrimSpace(anchor.Text())
		}
		if title == "" {
			title = strings.ReplaceAll(slug, "-", " ")
		}
		results = append(results, GallerySearchResult{
			Provider: "Watch4Beauty",
			Title:    title,
			URL:      galleryURL,
			SourceID: slug,
			Models:   []string{modelName},
		})
	})
	return results, nil
}

func scrapeWatch4BeautyGallery(sourceURL string) (*GalleryMetadata, error) {
	parsedURL, err := url.Parse(sourceURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Watch4Beauty gallery URL: %w", err)
	}
	if !isAllowedPublicProviderURL(parsedURL, "watch4beauty.com") {
		return nil, fmt.Errorf("Watch4Beauty gallery URL must use HTTPS on watch4beauty.com")
	}
	pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(pathParts) != 2 || pathParts[0] != "updates" {
		return nil, fmt.Errorf("invalid Watch4Beauty gallery URL")
	}

	doc, err := fetchWatch4BeautyPage(sourceURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Watch4Beauty gallery page: %w", err)
	}
	return parseWatch4BeautyGalleryMetadata(doc, sourceURL)
}

func parseWatch4BeautyGalleryMetadata(doc *goquery.Document, sourceURL string) (*GalleryMetadata, error) {
	title := strings.TrimSpace(doc.Find(".issue-page-detail h1").First().Text())
	if title == "" {
		return nil, fmt.Errorf("Watch4Beauty gallery page did not contain a title")
	}

	pageText := doc.Find(".issue-page-detail").Text()
	metadata := &GalleryMetadata{
		Provider:  "Watch4Beauty",
		SourceURL: sourceURL,
	}
	if published := watch4BeautyPublishedPattern.FindStringSubmatch(pageText); len(published) == 2 {
		metadata.ReleaseDate, _ = time.Parse("2006.01.02", published[1])
	}
	metadata.Description = watch4BeautyGalleryDescription(doc)
	return metadata, nil
}

func watch4BeautyGalleryDescription(doc *goquery.Document) string {
	description := ""
	doc.Find(".issue-page-detail p").Each(func(_ int, paragraph *goquery.Selection) {
		text := strings.TrimSpace(paragraph.Text())
		lowerText := strings.ToLower(text)
		if text == "" || strings.HasPrefix(lowerText, "published ") ||
			strings.Contains(lowerText, "this gallery is locked") ||
			strings.Contains(lowerText, "join now to view") {
			return
		}
		if len(text) > len(description) {
			description = text
		}
	})
	return description
}
