package services

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestParseWatch4BeautyModelSitemap(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<urlset>
			<url><loc>https://watch4beauty.com/models/chloe-moss</loc></url>
			<url><loc>https://watch4beauty.com/models/chloe</loc></url>
			<url><loc>https://example.com/models/chloe-moss</loc></url>
			<url><loc>https://watch4beauty.com/models/chloe-moss/extra</loc></url>
		</urlset>`))
	if err != nil {
		t.Fatal(err)
	}

	got := parseWatch4BeautyModelSitemap(doc, "chloe-moss")
	if len(got) != 1 || got[0] != "https://watch4beauty.com/models/chloe-moss" {
		t.Fatalf("parseWatch4BeautyModelSitemap() = %#v, want the exact public model page", got)
	}
}

func TestParseWatch4BeautyModelPageReturnsGalleryLinksOnly(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<h1>Chloe Moss</h1>
		<a href="/updates/first-gallery">First gallery</a>
		<a href="/updates/second-gallery"><img src="/api/covers/issues/example.jpg"></a>
		<a href="/updates/second-gallery/0">Gallery pagination</a>
		<a href="/stories/model-story">Model story</a>
		<a href="https://example.com/updates/external">External link</a>`))
	if err != nil {
		t.Fatal(err)
	}

	got, err := parseWatch4BeautyModelPage(doc, "https://watch4beauty.com/models/chloe-moss", "Chloe Moss")
	if err != nil {
		t.Fatalf("parseWatch4BeautyModelPage() error = %v", err)
	}
	if len(got) != 2 || got[0].Provider != "Watch4Beauty" ||
		got[0].Title != "First gallery" ||
		got[0].URL != "https://watch4beauty.com/updates/first-gallery" ||
		got[0].Models[0] != "Chloe Moss" ||
		got[1].Title != "second gallery" {
		t.Fatalf("unexpected Watch4Beauty gallery results: %#v", got)
	}
	for _, result := range got {
		if strings.Contains(result.Thumbnail, "/api/") || strings.Contains(result.ThumbnailURL, "/api/") {
			t.Fatalf("Watch4Beauty result included a disallowed API thumbnail: %#v", result)
		}
	}
}

func TestParseWatch4BeautyGalleryMetadata(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`
		<div class="issue-page-detail">
			<div class="issue-detail">
				<h1>New Talent Chloe Moss</h1>
				<p>72 photos and video</p>
				<p>Chloe arrives for a photo shoot and shares her story with the camera.</p>
				<p>Published 2026.12.14</p>
				<p>This gallery is locked exclusively for members. Join now to view.</p>
			</div>
		</div>`))
	if err != nil {
		t.Fatal(err)
	}

	sourceURL := "https://watch4beauty.com/updates/new-talent-chloe-moss"
	got, err := parseWatch4BeautyGalleryMetadata(doc, sourceURL)
	if err != nil {
		t.Fatalf("parseWatch4BeautyGalleryMetadata() error = %v", err)
	}
	if got.Provider != "Watch4Beauty" || got.SourceURL != sourceURL ||
		got.Description != "Chloe arrives for a photo shoot and shares her story with the camera." ||
		got.ReleaseDate.Format("2006-01-02") != "2026-12-14" ||
		got.ThumbnailURL != "" {
		t.Fatalf("unexpected Watch4Beauty metadata: %#v", got)
	}
}

func TestScrapeWatch4BeautyGalleryRejectsNonPublicPageURLs(t *testing.T) {
	for _, sourceURL := range []string{
		"http://watch4beauty.com/updates/a-gallery",
		"https://example.com/updates/a-gallery",
		"https://watch4beauty.com/api/media/a-gallery",
	} {
		if _, err := scrapeWatch4BeautyGallery(sourceURL); err == nil {
			t.Errorf("scrapeWatch4BeautyGallery(%q) succeeded, want an explanatory error", sourceURL)
		}
	}
}
