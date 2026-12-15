package services

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestParseZishySearchDocument(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<div class="album-grid">
			<article data-album-id="2507">
				<a class="album-cover" href="/albums/2507-alice-nekrasova-neon-summer">
					<img src="/photos/146270/preview?size=small">
				</a>
				<h3><a href="/albums/2507-alice-nekrasova-neon-summer">Alice Nekrasova Neon Summer</a></h3>
				<p class="gallery-meta"><time datetime="2025-06-18">Jun 18, 2025</time></p>
			</article>
		</div>`))
	if err != nil {
		t.Fatal(err)
	}

	got, err := parseZishySearchDocument(doc)
	if err != nil {
		t.Fatalf("parseZishySearchDocument() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("parseZishySearchDocument() returned %d results, want 1", len(got))
	}
	result := got[0]
	if result.Provider != "Zishy" || result.Title != "Alice Nekrasova Neon Summer" ||
		result.URL != "https://www.zishy.com/albums/2507-alice-nekrasova-neon-summer" ||
		result.Thumbnail != "https://www.zishy.com/photos/146270/preview?size=small" ||
		result.ReleaseDate != "2025-06-18" || result.SourceID != "2507" {
		t.Fatalf("unexpected Zishy search result: %#v", result)
	}
}

func TestExcludeZishyVideoResults(t *testing.T) {
	results := []GallerySearchResult{
		{Title: "Alice Nekrasova Neon Vid", SourceID: "2508"},
		{Title: "Alice Nekrasova Neon Summer", SourceID: "2507"},
	}
	videoResults := []GallerySearchResult{
		{Title: "Alice Nekrasova Neon Vid", SourceID: "2508"},
	}

	got := excludeZishyVideoResults(results, videoResults)
	if len(got) != 1 || got[0].SourceID != "2507" {
		t.Fatalf("excludeZishyVideoResults() = %#v, want only album 2507", got)
	}
}

func TestParseZishyGalleryDocument(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<section class="album-detail">
			<header class="album-heading">
				<h1>Alice Nekrasova Neon Summer</h1>
				<time datetime="2025-06-18">Jun 18, 2025</time>
			</header>
			<a class="album-opening"><img src="/photos/146300/preview"></a>
			<div class="album-description"><p>Gallery description.</p></div>
		</section>
		<section id="album-rating"><p>4.66 ★ · 53 ratings</p></section>`))
	if err != nil {
		t.Fatal(err)
	}

	got, err := parseZishyGalleryDocument(doc, "https://www.zishy.com/albums/2507-alice-nekrasova-neon-summer")
	if err != nil {
		t.Fatalf("parseZishyGalleryDocument() error = %v", err)
	}
	if got.Provider != "Zishy" || got.Description != "Gallery description." ||
		got.ThumbnailURL != "https://www.zishy.com/photos/146300/preview" ||
		got.Rating != 4.66 || got.ReleaseDate.Format("2006-01-02") != "2025-06-18" {
		t.Fatalf("unexpected Zishy metadata: %#v", got)
	}
}

func TestEuroNudesCatalogPath(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{name: "Alice A", want: "/categories/allgirls/"},
		{name: "Kata A", want: "/categories/allgirls/girls_3.html"},
		{name: "Ildiko K", want: "/categories/allgirls/girls_3.html"},
		{name: "Mia P", want: "/categories/allgirls/girls_4.html"},
		{name: "Uma Z", want: "/categories/allgirls/girls_6.html"},
	}
	for _, test := range tests {
		got, err := euroNudesCatalogPath(test.name)
		if err != nil {
			t.Errorf("euroNudesCatalogPath(%q) error = %v", test.name, err)
		} else if got != test.want {
			t.Errorf("euroNudesCatalogPath(%q) = %q, want %q", test.name, got, test.want)
		}
	}
	if _, err := euroNudesCatalogPath(""); err == nil {
		t.Error("euroNudesCatalogPath(empty) succeeded, want an explanatory error")
	}
}

func TestParseEuroNudesCatalogAndPhotoSets(t *testing.T) {
	catalog, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<table><tr><td>
			<a href="/girlsoverview/?nude=MmJmNzE4Mjcw"><img class="en_thumb"></a>
			<p><b>Kata A.</b><br>559 Pictures</p>
		</td><td>
			<a href="/girlsoverview/?nude=another"><img class="en_thumb"></a>
			<p><b>Kata B.</b><br>20 Pictures</p>
		</td></tr></table>`))
	if err != nil {
		t.Fatal(err)
	}
	profiles := parseEuroNudesCatalog(catalog, "https://www.euronudes1.com/categories/allgirls/girls_5.html", "Kata A")
	if len(profiles) != 1 || profiles[0].name != "Kata A." ||
		profiles[0].url != "https://www.euronudes1.com/girlsoverview/?nude=MmJmNzE4Mjcw" {
		t.Fatalf("unexpected EuroNudes catalog matches: %#v", profiles)
	}

	profile, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<b>Kata A. - OVERVIEW PAGE</b>
		<a href="free.php?nude=MmJmNzE4Mjcw&amp;set=c2V0MQ,,">
			<img src="free_pics/thumbs/kata_set1.jpg">
		</a>
		<a href="free.php?nude=MmJmNzE4Mjcw&amp;set=c2V0Mg,,">
			<img src="free_pics/thumbs/kata_set2.jpg">
		</a>`))
	if err != nil {
		t.Fatal(err)
	}
	galleries, err := parseEuroNudesProfile(profile, profiles[0].url, profiles[0].name)
	if err != nil {
		t.Fatalf("parseEuroNudesProfile() error = %v", err)
	}
	if len(galleries) != 2 || galleries[0].Title != "Kata A. Set 1" ||
		galleries[0].Models[0] != "Kata A." ||
		galleries[0].URL != "https://www.euronudes1.com/girlsoverview/free.php?nude=MmJmNzE4Mjcw&set=c2V0MQ,," {
		t.Fatalf("unexpected EuroNudes gallery results: %#v", galleries)
	}

	metadata, err := parseEuroNudesGalleryMetadata(profile, profiles[0].url, galleries[0].URL, "c2V0MQ,,")
	if err != nil {
		t.Fatalf("parseEuroNudesGalleryMetadata() error = %v", err)
	}
	if metadata.Provider != "EuroNudes" || metadata.Description != "Kata A. Set 1" ||
		metadata.ThumbnailURL != "https://www.euronudes1.com/girlsoverview/free_pics/thumbs/kata_set1.jpg" {
		t.Fatalf("unexpected EuroNudes metadata: %#v", metadata)
	}
}

func TestPublicProviderURLsRejectExternalHosts(t *testing.T) {
	if _, err := providerAbsoluteURL(zishyBaseURL, "https://example.com/gallery", "www.zishy.com"); err == nil {
		t.Fatal("providerAbsoluteURL accepted an external host")
	}
	if _, err := fetchPublicProviderPage("http://www.zishy.com/albums", "www.zishy.com"); err == nil {
		t.Fatal("fetchPublicProviderPage accepted a non-HTTPS URL")
	}
	if _, err := fetchPublicProviderPage("https://www.zishy.com:8443/albums", "www.zishy.com"); err == nil {
		t.Fatal("fetchPublicProviderPage accepted a nonstandard port")
	}
	if _, err := scrapeEuroNudesGallery("https://example.com/girlsoverview/free.php?nude=1&set=set1"); err == nil {
		t.Fatal("scrapeEuroNudesGallery accepted an external gallery URL")
	}
}
