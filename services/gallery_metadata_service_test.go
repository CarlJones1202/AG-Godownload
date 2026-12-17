package services

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func TestParsePlayboyPlusAlgoliaConfig(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	apiKey := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("validUntil=%d&restrictIndices=all%%2A", now.Add(time.Hour).Unix())))
	page := fmt.Sprintf(`<script>window.env = {"api":{"algolia":{"applicationID":"app-id","apiKey":"%s"}}};</script>`, apiKey)

	config, cacheUntil, err := parsePlayboyPlusAlgoliaConfig(page, now)
	if err != nil {
		t.Fatalf("parsePlayboyPlusAlgoliaConfig returned an error: %v", err)
	}
	if config.applicationID != "app-id" || config.apiKey != apiKey {
		t.Fatalf("unexpected Algolia config: %#v", config)
	}
	if want := now.Add(30 * time.Minute); !cacheUntil.Equal(want) {
		t.Fatalf("cache expiry = %s, want %s", cacheUntil, want)
	}
}

func TestParsePlayboyPlusAlgoliaConfigRejectsInvalidPage(t *testing.T) {
	_, _, err := parsePlayboyPlusAlgoliaConfig("<html></html>", time.Now())
	if err == nil {
		t.Fatal("expected an error for a page without Algolia configuration")
	}
}

func TestParsePlayboyPlusAlgoliaConfigRejectsExpiredKey(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	apiKey := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("validUntil=%d", now.Add(-time.Hour).Unix())))
	page := fmt.Sprintf(`window.env = {"api":{"algolia":{"applicationID":"app-id","apiKey":"%s"}}};`, apiKey)

	_, _, err := parsePlayboyPlusAlgoliaConfig(page, now)
	if err == nil {
		t.Fatal("expected an error for an expired Algolia key")
	}
}

func TestIsGalleryResultExcludesMovieURLs(t *testing.T) {
	if isGalleryResult(GallerySearchResult{Title: "The Movie Night", URL: "https://example.com/model/name/movie/20261001/THE_MOVIE_NIGHT"}) {
		t.Fatal("movie URL must not be treated as a missing gallery")
	}
	if !isGalleryResult(GallerySearchResult{Title: "Summer Set", URL: "https://example.com/model/name/gallery/20261001/SUMMER_SET"}) {
		t.Fatal("gallery URL should remain eligible")
	}
}

func TestFindBestPersonFromSearchForRequiresExactNormalizedName(t *testing.T) {
	tests := []struct {
		name  string
		root  interface{}
		alias string
		want  bool
	}{
		{
			name:  "exact person",
			root:  []interface{}{map[string]interface{}{"name": "Lily Chey", "url": "/models/lily-chey"}},
			alias: "Lily Chey",
			want:  true,
		},
		{
			name:  "punctuation variant",
			root:  []interface{}{map[string]interface{}{"name": "Lily Chey", "url": "/models/lily-chey"}},
			alias: "Lily-Chey",
			want:  true,
		},
		{
			name:  "longer name containing alias",
			root:  []interface{}{map[string]interface{}{"name": "Lily Cheyenne", "url": "/models/lily-cheyenne"}},
			alias: "Lily Chey",
			want:  false,
		},
		{
			name:  "similar name",
			root:  []interface{}{map[string]interface{}{"name": "Lily Cher", "url": "/models/lily-cher"}},
			alias: "Lily Chey",
			want:  false,
		},
		{
			name:  "gallery result is not a person page",
			root:  []interface{}{map[string]interface{}{"name": "Lily Chey", "url": "/gallery/lily-chey"}},
			alias: "Lily Chey",
			want:  false,
		},
		{
			name:  "non-person search URL is rejected",
			root:  []interface{}{map[string]interface{}{"name": "Lily Chey", "url": "/search/lily-chey"}},
			alias: "Lily Chey",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, got := findBestPersonFromSearchFor(tt.root, tt.alias)
			if got != tt.want {
				t.Errorf("findBestPersonFromSearchFor() found person = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlayboyPlusGalleryNameRequiresPersonInTitle(t *testing.T) {
	galleryName, ok := PlayboyPlusGalleryName("Kate Jones in Exquisite Allure", "Kate Jones")
	if !ok || galleryName != "Exquisite Allure" {
		t.Fatalf("PlayboyPlusGalleryName = (%q, %t), want (%q, true)", galleryName, ok, "Exquisite Allure")
	}

	for _, title := range []string{
		"Kate Jones and Jane Doe in Exquisite Allure",
		"Exquisite Allure",
		"Kate Jones in ",
	} {
		if _, ok := PlayboyPlusGalleryName(title, "Kate Jones"); ok {
			t.Errorf("PlayboyPlusGalleryName(%q) unexpectedly accepted a mashup or invalid title", title)
		}
	}
}

func TestScanSourceForPersonRejectsVixenGalleryScan(t *testing.T) {
	_, err := ScanSourceForPerson(0, "Vixen", "")
	if err == nil {
		t.Fatal("expected Vixen gallery scan to return an explanatory error")
	}
}

func TestSupportsGalleryProviderRequiresSupportedSearchAndMetadataProvider(t *testing.T) {
	for _, provider := range []string{
		"MetArt", "MetartX", "PlayboyPlus", "SexArt", "LifeErotic",
		"EternalDesire", "MPLStudios", "VivThomas", "WowGirls", "RylskyArt",
		"Zishy", "EuroNudes", "Watch4Beauty", "Alsscan", "FemJoy",
	} {
		if !SupportsGalleryProvider(provider) {
			t.Errorf("SupportsGalleryProvider(%q) = false, want true", provider)
		}
	}

	for _, provider := range []string{"Vixen", "unknown"} {
		if SupportsGalleryProvider(provider) {
			t.Errorf("SupportsGalleryProvider(%q) = true, want false", provider)
		}
	}
}

func TestParseFemjoyGalleryDocument(t *testing.T) {
	html := `<html><head>
		<meta property="og:title" content="Alice in Summer - FemJoy">
		<meta property="og:description" content="A synthetic gallery description">
		<meta property="og:image" content="/content/thumb.jpg">
		<meta itemprop="datePublished" content="2024-06-12">
	</head><body><h1>Alice in Summer</h1></body></html>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("failed to parse synthetic FemJoy HTML: %v", err)
	}
	metadata := parseFemjoyGalleryDocument(doc, "https://www.femjoy.com/gal/123/summer")
	if metadata.Description != "A synthetic gallery description" {
		t.Fatalf("unexpected description: %q", metadata.Description)
	}
	if metadata.ThumbnailURL != "https://www.femjoy.com/content/thumb.jpg" {
		t.Fatalf("unexpected thumbnail: %q", metadata.ThumbnailURL)
	}
	if metadata.ReleaseDate.Format("2006-01-02") != "2024-06-12" {
		t.Fatalf("unexpected release date: %s", metadata.ReleaseDate)
	}
}

func TestParseFemjoyModelPage(t *testing.T) {
	html := `<div class="_thumbnails" id="photosets"><div class="_results _results_posts">
		<div class="post_item">
			<h3>Mar 7, 2020 146</h3><h1>Free</h1>
			<div class="post_image">
				<img src="https://c761afdd6a.mjedge.net/hw/assets/assets/images/no_gallery_cover.jpg">
				<img src="//c75600be0a.mjedge.net/hw/assets/studios/photo.jpg">
			</div>
			<a href="/post/9156"></a><a href="/post/9156">Free</a>
		</div>
		<div class="post_item">
			<h3>Jan 9, 2016 90</h3><h1>Wide Green</h1>
			<a href="/post/6120">Wide Green</a>
		</div>
	</div></div>
	<div class="_thumbnails" id="videos"><div class="_results _results_posts">
		<div class="post_item"><h1>Video</h1><a href="/post/12345">Video</a></div>
	</div></div>
	<a href="/gal/legacy-1">Legacy gallery</a>`
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		t.Fatalf("failed to parse synthetic FemJoy model HTML: %v", err)
	}

	results := parseFemjoyModelPage(doc, "mila k")
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3 photo galleries and the legacy gallery: %#v", len(results), results)
	}
	want := map[string]struct {
		title       string
		releaseDate string
		sourceID    string
	}{
		"https://www.femjoy.com/post/9156":    {"Free", "2020-03-07", "9156"},
		"https://www.femjoy.com/post/6120":    {"Wide Green", "2016-01-09", "6120"},
		"https://www.femjoy.com/gal/legacy-1": {"Legacy gallery", "", "legacy-1"},
	}
	for _, result := range results {
		expected, ok := want[result.URL]
		if !ok {
			t.Errorf("unexpected result URL %q (video posts must be excluded)", result.URL)
			continue
		}
		if result.Title != expected.title || result.ReleaseDate != expected.releaseDate || result.SourceID != expected.sourceID {
			t.Errorf("result for %s = title %q, date %q, source ID %q; want %q, %q, %q",
				result.URL, result.Title, result.ReleaseDate, result.SourceID,
				expected.title, expected.releaseDate, expected.sourceID)
		}
		if result.Provider != "FemJoy" || len(result.Models) != 1 || result.Models[0] != "Mila K" {
			t.Errorf("unexpected provider/model data for %s: %#v", result.URL, result)
		}
		if result.SourceID == "9156" {
			wantThumbnail := "https://c75600be0a.mjedge.net/hw/assets/studios/photo.jpg"
			if result.Thumbnail != wantThumbnail || result.ThumbnailURL != wantThumbnail {
				t.Errorf("thumbnail fields = %q and %q, want %q", result.Thumbnail, result.ThumbnailURL, wantThumbnail)
			}
		}
	}
}

func TestFemjoyThumbnailURLHostGuard(t *testing.T) {
	if got := femjoyThumbnailURL("//c75600be0a.mjedge.net/cover.jpg"); got != "https://c75600be0a.mjedge.net/cover.jpg" {
		t.Errorf("FemJoy CDN URL = %q, want https URL", got)
	}
	for _, raw := range []string{
		"http://c75600be0a.mjedge.net/cover.jpg",
		"https://mjedge.net.evil.example/cover.jpg",
		"https://example.com/cover.jpg",
	} {
		if got := femjoyThumbnailURL(raw); got != "" {
			t.Errorf("femjoyThumbnailURL(%q) = %q, want empty", raw, got)
		}
	}
}

func TestFemjoyGateAndHostGuards(t *testing.T) {
	for _, raw := range []string{
		"http://www.femjoy.com/gal/123/test",
		"https://example.com/gal/123/test",
	} {
		if isFemjoyURL(raw) {
			t.Errorf("isFemjoyURL(%q) = true, want false", raw)
		}
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(
		"<html><body><h1>Adult Entry</h1><p>I am of legal age</p></body></html>",
	))
	if err != nil {
		t.Fatalf("failed to parse synthetic gate: %v", err)
	}
	if !femjoyGateDetected(doc) {
		t.Fatal("FemJoy age gate was not detected")
	}
}

func TestPlayboyPlusActorFacetParams(t *testing.T) {
	params, err := playboyPlusActorFacetParams(122245)
	if err != nil {
		t.Fatalf("playboyPlusActorFacetParams returned an error: %v", err)
	}

	values, err := url.ParseQuery(params)
	if err != nil {
		t.Fatalf("failed to parse actor facet params: %v", err)
	}
	var filters [][]string
	if err := json.Unmarshal([]byte(values.Get("facetFilters")), &filters); err != nil {
		t.Fatalf("failed to decode actor facet filters: %v", err)
	}
	if want := [][]string{{"actors.actor_id:122245"}}; !reflect.DeepEqual(filters, want) {
		t.Fatalf("actor facet filters = %#v, want %#v", filters, want)
	}
}

func TestPlayboyPlusSearchHitUsesAlgoliaFieldNames(t *testing.T) {
	var hit playboyPlusSearchHit
	err := json.Unmarshal([]byte(`{
		"objectID":"177212-870-870",
		"title":"Kate Jones in Exquisite Allure",
		"url_title":"Kate-Jones-in-Exquisite-Allure",
		"date_online":"2019-03-20",
		"picture":"/177212/previews/177212_1.jpg",
		"actors":[{"name":"Kate Jones"}]
	}`), &hit)
	if err != nil {
		t.Fatalf("failed to decode photoset hit: %v", err)
	}
	if hit.URLTitle != "Kate-Jones-in-Exquisite-Allure" ||
		hit.ReleaseDate != "2019-03-20" ||
		hit.Thumbnail != "/177212/previews/177212_1.jpg" ||
		len(hit.Actors) != 1 || hit.Actors[0].Name != "Kate Jones" {
		t.Fatalf("unexpected decoded photoset hit: %#v", hit)
	}
	if got := absolutePlayboyPlusURL(hit.Thumbnail); got != "https://www.playboyplus.com/177212/previews/177212_1.jpg" {
		t.Fatalf("absolute thumbnail URL = %q", got)
	}
}
