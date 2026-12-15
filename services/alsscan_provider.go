package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	alsscanBaseURL        = "https://www.alsscan.com"
	alsscanSearchPageSize = 50
	alsscanMaxSearchPages = 10
)

type alsscanSearchResponse struct {
	Total int `json:"total"`
	Items []struct {
		Type string `json:"type"`
		Item struct {
			UUID                  string `json:"UUID"`
			Name                  string `json:"name"`
			Path                  string `json:"path"`
			PublishedAt           string `json:"publishedAt"`
			ThumbnailCoverPath    string `json:"thumbnailCoverPath"`
			ThumbnailCoverPathSFW string `json:"thumbnailCoverPathSfw"`
			Models                []struct {
				Name string `json:"name"`
			} `json:"models"`
		} `json:"item"`
	} `json:"items"`
}

func searchAlsscan(query string) ([]GallerySearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("Alsscan search query is required")
	}

	params := url.Values{
		"searchPhrase": {query},
		"pageSize":     {fmt.Sprint(alsscanSearchPageSize)},
		"sortBy":       {"latest-gallery"},
	}
	searchPage := func(page int) ([]GallerySearchResult, int, error) {
		params.Set("page", fmt.Sprint(page))
		apiURL := alsscanBaseURL + "/api/search-results?" + params.Encode()
		body, err := fetchAlsscanAPI(apiURL)
		if err != nil {
			return nil, 0, fmt.Errorf("Alsscan search page %d failed: %w", page, err)
		}
		return parseAlsscanSearchResponse(body)
	}

	results, total, err := searchPage(1)
	if err != nil {
		return nil, err
	}
	pageCount, err := alsscanSearchPageCount(total)
	if err != nil {
		return nil, err
	}

	for page := 2; page <= pageCount; page++ {
		pageResults, _, err := searchPage(page)
		if err != nil {
			return nil, err
		}
		results = append(results, pageResults...)
	}
	return results, nil
}

func alsscanSearchPageCount(total int) (int, error) {
	if total < 0 {
		return 0, fmt.Errorf("Alsscan search returned invalid result count %d", total)
	}
	if total > alsscanSearchPageSize*alsscanMaxSearchPages {
		return 0, fmt.Errorf("Alsscan search returned %d results; refusing to scan more than %d pages", total, alsscanMaxSearchPages)
	}
	if total == 0 {
		return 1, nil
	}
	return (total + alsscanSearchPageSize - 1) / alsscanSearchPageSize, nil
}

func parseAlsscanSearchResponse(body []byte) ([]GallerySearchResult, int, error) {
	var response alsscanSearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, 0, fmt.Errorf("failed to parse Alsscan search response: %w", err)
	}

	results := make([]GallerySearchResult, 0, len(response.Items))
	for _, entry := range response.Items {
		if !strings.EqualFold(entry.Type, "GALLERY") {
			continue
		}

		galleryURL, err := providerAbsoluteURL(alsscanBaseURL, entry.Item.Path, "www.alsscan.com")
		if err != nil {
			return nil, 0, fmt.Errorf("invalid Alsscan gallery URL: %w", err)
		}
		if _, _, err := alsscanGalleryPath(galleryURL); err != nil {
			return nil, 0, err
		}
		if strings.TrimSpace(entry.Item.Name) == "" {
			return nil, 0, fmt.Errorf("Alsscan gallery result did not contain a title")
		}

		modelNames := make([]string, 0, len(entry.Item.Models))
		for _, model := range entry.Item.Models {
			if name := strings.TrimSpace(model.Name); name != "" {
				modelNames = append(modelNames, name)
			}
		}

		releaseDate := ""
		if entry.Item.PublishedAt != "" {
			publishedAt, err := time.Parse(time.RFC3339, entry.Item.PublishedAt)
			if err != nil {
				return nil, 0, fmt.Errorf("invalid Alsscan release date %q: %w", entry.Item.PublishedAt, err)
			}
			releaseDate = publishedAt.Format("2006-01-02")
		}

		results = append(results, GallerySearchResult{
			Provider:    "Alsscan",
			Title:       entry.Item.Name,
			URL:         galleryURL,
			Thumbnail:   alsscanThumbnailURL(entry.Item.ThumbnailCoverPathSFW, entry.Item.ThumbnailCoverPath),
			ReleaseDate: releaseDate,
			SourceID:    entry.Item.UUID,
			Models:      modelNames,
		})
	}
	return results, response.Total, nil
}

func scrapeAlsscanGallery(sourceURL string) (*GalleryMetadata, error) {
	galleryName, galleryDate, err := alsscanGalleryPath(sourceURL)
	if err != nil {
		return nil, err
	}

	params := url.Values{
		"name": {galleryName},
		"date": {galleryDate},
	}
	apiURL := alsscanBaseURL + "/api/gallery?" + params.Encode()
	body, err := fetchAlsscanAPI(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Alsscan gallery metadata: %w", err)
	}
	return parseAlsscanGalleryMetadata(body, sourceURL, galleryDate)
}

func alsscanGalleryPath(sourceURL string) (string, string, error) {
	parsedURL, err := url.Parse(sourceURL)
	if err != nil {
		return "", "", fmt.Errorf("invalid Alsscan gallery URL: %w", err)
	}
	if !isAllowedPublicProviderURL(parsedURL, "www.alsscan.com") {
		return "", "", fmt.Errorf("Alsscan gallery URL must use HTTPS on www.alsscan.com")
	}

	pathParts := strings.Split(strings.Trim(parsedURL.Path, "/"), "/")
	if len(pathParts) != 5 || pathParts[0] != "model" || pathParts[1] == "" ||
		pathParts[2] != "gallery" || pathParts[4] == "" {
		return "", "", fmt.Errorf("invalid Alsscan gallery URL")
	}
	if _, err := time.Parse("20060102", pathParts[3]); err != nil {
		return "", "", fmt.Errorf("invalid Alsscan gallery date %q: %w", pathParts[3], err)
	}
	return pathParts[4], pathParts[3], nil
}

func parseAlsscanGalleryMetadata(body []byte, sourceURL, galleryDate string) (*GalleryMetadata, error) {
	var detail struct {
		Name                   string  `json:"name"`
		Description            string  `json:"description"`
		RatingAverage          float64 `json:"ratingAverage"`
		PublishedAt            string  `json:"publishedAt"`
		ThumbnailCoverPath     string  `json:"thumbnailCoverPath"`
		ThumbnailCoverPathSFW  string  `json:"thumbnailCoverPathSfw"`
		CoverCleanImagePath    string  `json:"coverCleanImagePath"`
		CoverCleanImagePathSFW string  `json:"coverCleanImagePathSfw"`
		CoverImagePath         string  `json:"coverImagePath"`
		CoverImagePathSFW      string  `json:"coverImagePathSfw"`
	}
	if err := json.Unmarshal(body, &detail); err != nil {
		return nil, fmt.Errorf("failed to parse Alsscan gallery metadata: %w", err)
	}
	if strings.TrimSpace(detail.Name) == "" {
		return nil, fmt.Errorf("Alsscan gallery metadata did not contain a title")
	}

	publishedAt, err := time.Parse("20060102", galleryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid Alsscan gallery date %q: %w", galleryDate, err)
	}
	if detail.PublishedAt != "" {
		publishedAt, err = time.Parse(time.RFC3339, detail.PublishedAt)
		if err != nil {
			return nil, fmt.Errorf("invalid Alsscan release date %q: %w", detail.PublishedAt, err)
		}
	}

	return &GalleryMetadata{
		Provider:    "Alsscan",
		Description: detail.Description,
		Rating:      detail.RatingAverage,
		ReleaseDate: publishedAt,
		SourceURL:   sourceURL,
		ThumbnailURL: alsscanThumbnailURL(
			detail.ThumbnailCoverPathSFW,
			detail.ThumbnailCoverPath,
			detail.CoverCleanImagePathSFW,
			detail.CoverCleanImagePath,
			detail.CoverImagePathSFW,
			detail.CoverImagePath,
		),
	}, nil
}

func alsscanThumbnailURL(paths ...string) string {
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			continue
		}
		if absolute, err := providerAbsoluteURL(alsscanBaseURL, path, "www.alsscan.com"); err == nil {
			return absolute
		}
	}
	return ""
}

func fetchAlsscanAPI(apiURL string) ([]byte, error) {
	parsedURL, err := url.Parse(apiURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Alsscan API URL: %w", err)
	}
	if !isAllowedPublicProviderURL(parsedURL, "www.alsscan.com") {
		return nil, fmt.Errorf("Alsscan API URL must use HTTPS on www.alsscan.com")
	}

	client := *GetHTTPClient(apiURL)
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !isAllowedPublicProviderURL(req.URL, "www.alsscan.com") {
			return fmt.Errorf("Alsscan API redirected outside www.alsscan.com")
		}
		if len(via) >= 10 {
			return fmt.Errorf("Alsscan API exceeded redirect limit")
		}
		return nil
	}
	response, err := client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Alsscan API: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Alsscan API returned status %d", response.StatusCode)
	}
	if response.Request != nil && response.Request.URL != nil &&
		(!strings.EqualFold(response.Request.URL.Scheme, "https") || !strings.EqualFold(response.Request.URL.Hostname(), "www.alsscan.com")) {
		return nil, fmt.Errorf("Alsscan API redirected outside www.alsscan.com")
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, publicPageLimit+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read Alsscan API response: %w", err)
	}
	if len(body) > publicPageLimit {
		return nil, fmt.Errorf("Alsscan API response exceeds %d-byte limit", publicPageLimit)
	}
	return body, nil
}
