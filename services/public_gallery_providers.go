package services

import (
	"encoding/base64"
	"fmt"
	"gallery_api/logger"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	zishyBaseURL     = "https://www.zishy.com"
	euroNudesBaseURL = "https://www.euronudes1.com"
	publicPageLimit  = 5 << 20
)

var zishyRatingPattern = regexp.MustCompile(`(?i)([0-5](?:\.\d+)?)\s*★`)

func fetchPublicProviderPage(pageURL, allowedHost string) (*goquery.Document, error) {
	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		return nil, fmt.Errorf("invalid provider URL: %w", err)
	}
	if !isAllowedPublicProviderURL(parsedURL, allowedHost) {
		return nil, fmt.Errorf("provider URL must use HTTPS on %s", allowedHost)
	}

	client := *GetHTTPClient(pageURL)
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !isAllowedPublicProviderURL(req.URL, allowedHost) {
			return fmt.Errorf("provider redirected outside %s", allowedHost)
		}
		if len(via) >= 10 {
			return fmt.Errorf("provider exceeded redirect limit")
		}
		return nil
	}
	resp, err := client.Get(pageURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch provider page: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provider returned status %d", resp.StatusCode)
	}
	if resp.Request != nil && resp.Request.URL != nil &&
		(!strings.EqualFold(resp.Request.URL.Scheme, "https") || !strings.EqualFold(resp.Request.URL.Hostname(), allowedHost)) {
		return nil, fmt.Errorf("provider redirected outside %s", allowedHost)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, publicPageLimit+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read provider page: %w", err)
	}
	if len(body) > publicPageLimit {
		return nil, fmt.Errorf("provider page exceeds %d-byte limit", publicPageLimit)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse provider page: %w", err)
	}
	return doc, nil
}

func providerAbsoluteURL(baseURL, rawURL, allowedHost string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	ref, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", fmt.Errorf("invalid result URL: %w", err)
	}
	absolute := base.ResolveReference(ref)
	if !isAllowedPublicProviderURL(absolute, allowedHost) {
		return "", fmt.Errorf("result URL is outside %s", allowedHost)
	}
	return absolute.String(), nil
}

func isAllowedPublicProviderURL(parsedURL *url.URL, allowedHost string) bool {
	if parsedURL == nil || parsedURL.User != nil ||
		!strings.EqualFold(parsedURL.Scheme, "https") ||
		!strings.EqualFold(parsedURL.Hostname(), allowedHost) {
		return false
	}
	return parsedURL.Port() == "" || parsedURL.Port() == "443"
}

func searchZishy(query string) ([]GallerySearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("Zishy search query is required")
	}
	searchParams := url.Values{
		"browse": {"1"},
		"q":      {query},
	}
	doc, err := fetchPublicProviderPage(zishyBaseURL+"/albums?"+searchParams.Encode(), "www.zishy.com")
	if err != nil {
		return nil, fmt.Errorf("Zishy search failed: %w", err)
	}
	results, err := parseZishySearchDocument(doc)
	if err != nil {
		return nil, err
	}

	searchParams.Set("media", "videos")
	videoDoc, err := fetchPublicProviderPage(zishyBaseURL+"/albums?"+searchParams.Encode(), "www.zishy.com")
	if err != nil {
		return nil, fmt.Errorf("Zishy video search failed: %w", err)
	}
	videoResults, err := parseZishySearchDocument(videoDoc)
	if err != nil {
		return nil, err
	}

	return excludeZishyVideoResults(results, videoResults), nil
}

func excludeZishyVideoResults(results, videoResults []GallerySearchResult) []GallerySearchResult {
	videoIDs := make(map[string]struct{}, len(videoResults))
	for _, result := range videoResults {
		if result.SourceID != "" {
			videoIDs[result.SourceID] = struct{}{}
		}
	}

	filtered := make([]GallerySearchResult, 0, len(results))
	for _, result := range results {
		if _, hasVideo := videoIDs[result.SourceID]; result.SourceID != "" && hasVideo {
			continue
		}
		filtered = append(filtered, result)
	}
	return filtered
}

func parseZishySearchDocument(doc *goquery.Document) ([]GallerySearchResult, error) {
	results := make([]GallerySearchResult, 0)
	doc.Find("article[data-album-id]").EachWithBreak(func(_ int, article *goquery.Selection) bool {
		if len(results) >= 30 {
			return false
		}
		anchor := article.Find("h3 a[href^='/albums/']").First()
		if anchor.Length() == 0 {
			anchor = article.Find("a.album-cover[href^='/albums/']").First()
		}
		href, ok := anchor.Attr("href")
		title := strings.TrimSpace(anchor.Text())
		if !ok || title == "" {
			return true
		}
		galleryURL, err := providerAbsoluteURL(zishyBaseURL, href, "www.zishy.com")
		if err != nil {
			logger.Warnf("[Zishy] Ignoring invalid album URL: %v", err)
			return true
		}
		thumbURL := ""
		if src, ok := article.Find("img").Last().Attr("src"); ok {
			thumbURL, _ = providerAbsoluteURL(zishyBaseURL, src, "www.zishy.com")
		}
		releaseDate := ""
		if date, ok := article.Find("time[datetime]").First().Attr("datetime"); ok {
			releaseDate = date
		}
		results = append(results, GallerySearchResult{
			Provider:    "Zishy",
			Title:       title,
			URL:         galleryURL,
			Thumbnail:   thumbURL,
			ReleaseDate: releaseDate,
			SourceID:    strings.TrimSpace(article.AttrOr("data-album-id", "")),
		})
		return true
	})
	return results, nil
}

func scrapeZishyGallery(urlStr string) (*GalleryMetadata, error) {
	doc, err := fetchPublicProviderPage(urlStr, "www.zishy.com")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Zishy gallery: %w", err)
	}
	return parseZishyGalleryDocument(doc, urlStr)
}

func parseZishyGalleryDocument(doc *goquery.Document, urlStr string) (*GalleryMetadata, error) {
	title := strings.TrimSpace(doc.Find(".album-detail h1").First().Text())
	if title == "" {
		return nil, fmt.Errorf("Zishy gallery page did not contain a title")
	}

	metadata := &GalleryMetadata{
		Provider:     "Zishy",
		SourceURL:    urlStr,
		Description:  strings.TrimSpace(doc.Find(".album-description").Text()),
		ThumbnailURL: "",
	}
	if src, ok := doc.Find(".album-opening img").First().Attr("src"); ok {
		metadata.ThumbnailURL, _ = providerAbsoluteURL(zishyBaseURL, src, "www.zishy.com")
	}
	if date, ok := doc.Find(".album-heading time[datetime]").First().Attr("datetime"); ok {
		metadata.ReleaseDate, _ = time.Parse("2006-01-02", date)
	}
	if rating := zishyRatingPattern.FindStringSubmatch(strings.TrimSpace(doc.Find("#album-rating p").First().Text())); len(rating) == 2 {
		metadata.Rating, _ = strconv.ParseFloat(rating[1], 64)
	}
	return metadata, nil
}

func euroNudesCatalogPath(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("EuroNudes search query is required")
	}
	first := strings.ToUpper(name[:1])
	switch {
	case first >= "A" && first <= "D":
		return "/categories/allgirls/", nil
	case first >= "E" && first <= "H":
		return "/categories/allgirls/girls_2.html", nil
	case first >= "I" && first <= "L":
		return "/categories/allgirls/girls_3.html", nil
	case first >= "M" && first <= "P":
		return "/categories/allgirls/girls_4.html", nil
	case first >= "Q" && first <= "T":
		return "/categories/allgirls/girls_5.html", nil
	case first >= "U" && first <= "Z":
		return "/categories/allgirls/girls_6.html", nil
	default:
		return "", fmt.Errorf("EuroNudes catalog supports Latin-letter model names")
	}
}

func searchEuroNudes(query string) ([]GallerySearchResult, error) {
	catalogPath, err := euroNudesCatalogPath(query)
	if err != nil {
		return nil, err
	}
	catalogURL := euroNudesBaseURL + catalogPath
	doc, err := fetchPublicProviderPage(catalogURL, "www.euronudes1.com")
	if err != nil {
		return nil, fmt.Errorf("EuroNudes catalog search failed: %w", err)
	}

	profiles := parseEuroNudesCatalog(doc, catalogURL, query)
	results := make([]GallerySearchResult, 0)
	for _, profile := range profiles {
		profileDoc, err := fetchPublicProviderPage(profile.url, "www.euronudes1.com")
		if err != nil {
			return nil, fmt.Errorf("EuroNudes model profile search failed: %w", err)
		}
		profileResults, err := parseEuroNudesProfile(profileDoc, profile.url, profile.name)
		if err != nil {
			return nil, err
		}
		results = append(results, profileResults...)
	}
	return results, nil
}

type euroNudesModelProfile struct {
	name string
	url  string
}

func parseEuroNudesCatalog(doc *goquery.Document, catalogURL, query string) []euroNudesModelProfile {
	profiles := make([]euroNudesModelProfile, 0, 2)
	targetName := normalizeGalleryName(query)
	doc.Find("td a[href*='/girlsoverview/']").Each(func(_ int, anchor *goquery.Selection) {
		name := strings.TrimSpace(anchor.Parent().Find("p b").First().Text())
		if name == "" || normalizeGalleryName(name) != targetName {
			return
		}
		href, ok := anchor.Attr("href")
		if !ok {
			return
		}
		profileURL, err := providerAbsoluteURL(catalogURL, href, "www.euronudes1.com")
		if err != nil {
			return
		}
		profiles = append(profiles, euroNudesModelProfile{name: name, url: profileURL})
	})
	return profiles
}

func parseEuroNudesProfile(doc *goquery.Document, profileURL, modelName string) ([]GallerySearchResult, error) {
	results := make([]GallerySearchResult, 0)
	doc.Find("a[href*='free.php'][href*='set=']").Each(func(_ int, anchor *goquery.Selection) {
		href, ok := anchor.Attr("href")
		if !ok {
			return
		}
		galleryURL, err := providerAbsoluteURL(profileURL, href, "www.euronudes1.com")
		if err != nil {
			return
		}
		parsed, err := url.Parse(galleryURL)
		if err != nil {
			return
		}
		setID := parsed.Query().Get("set")
		if setID == "" {
			return
		}
		thumbURL := ""
		if src, ok := anchor.Find("img").First().Attr("src"); ok {
			thumbURL, _ = providerAbsoluteURL(profileURL, src, "www.euronudes1.com")
		}
		results = append(results, GallerySearchResult{
			Provider:  "EuroNudes",
			Title:     modelName + " " + euroNudesSetName(setID),
			URL:       galleryURL,
			Thumbnail: thumbURL,
			Models:    []string{modelName},
			SourceID:  parsed.Query().Get("nude") + ":" + setID,
		})
	})
	if len(results) == 0 {
		return nil, fmt.Errorf("EuroNudes profile did not contain any public photo sets")
	}
	return results, nil
}

func euroNudesSetName(setID string) string {
	decoded, err := decodeEuroNudesSet(setID)
	if err == nil && strings.HasPrefix(strings.ToLower(decoded), "set") {
		return "Set " + strings.TrimPrefix(strings.ToLower(decoded), "set")
	}
	return "Photo Set"
}

func decodeEuroNudesSet(setID string) (string, error) {
	clean := strings.TrimRight(setID, ",")
	decoded, err := base64.RawStdEncoding.DecodeString(clean)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func scrapeEuroNudesGallery(urlStr string) (*GalleryMetadata, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid EuroNudes gallery URL: %w", err)
	}
	if !isAllowedPublicProviderURL(parsedURL, "www.euronudes1.com") {
		return nil, fmt.Errorf("EuroNudes gallery URL must use HTTPS on www.euronudes1.com")
	}
	nudeID := parsedURL.Query().Get("nude")
	setID := parsedURL.Query().Get("set")
	if nudeID == "" || setID == "" || !strings.HasPrefix(parsedURL.Path, "/girlsoverview/free.php") {
		return nil, fmt.Errorf("invalid EuroNudes gallery URL")
	}

	profileURL := euroNudesBaseURL + "/girlsoverview/?" + url.Values{"nude": {nudeID}}.Encode()
	doc, err := fetchPublicProviderPage(profileURL, "www.euronudes1.com")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch EuroNudes model profile: %w", err)
	}
	return parseEuroNudesGalleryMetadata(doc, profileURL, urlStr, setID)
}

func parseEuroNudesGalleryMetadata(doc *goquery.Document, profileURL, sourceURL, setID string) (*GalleryMetadata, error) {
	modelName := ""
	doc.Find("b").EachWithBreak(func(_ int, bold *goquery.Selection) bool {
		text := strings.TrimSpace(bold.Text())
		if strings.Contains(text, " - OVERVIEW PAGE") {
			modelName = strings.TrimSpace(strings.TrimSuffix(text, " - OVERVIEW PAGE"))
			return false
		}
		return true
	})
	if modelName == "" {
		return nil, fmt.Errorf("EuroNudes profile did not contain a model name")
	}

	var thumb string
	doc.Find("a[href*='free.php'][href*='set=']").EachWithBreak(func(_ int, anchor *goquery.Selection) bool {
		href, ok := anchor.Attr("href")
		if !ok {
			return true
		}
		setURL, err := providerAbsoluteURL(profileURL, href, "www.euronudes1.com")
		if err != nil {
			return true
		}
		setParsed, err := url.Parse(setURL)
		if err != nil || setParsed.Query().Get("set") != setID {
			return true
		}
		if src, ok := anchor.Find("img").First().Attr("src"); ok {
			thumb, _ = providerAbsoluteURL(profileURL, src, "www.euronudes1.com")
		}
		return false
	})
	if thumb == "" {
		return nil, fmt.Errorf("EuroNudes model profile did not contain the requested photo set")
	}

	return &GalleryMetadata{
		Provider:     "EuroNudes",
		Description:  modelName + " " + euroNudesSetName(setID),
		SourceURL:    sourceURL,
		ThumbnailURL: thumb,
	}, nil
}
