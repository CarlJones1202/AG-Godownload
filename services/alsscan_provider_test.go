package services

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseAlsscanSearchResponse(t *testing.T) {
	body := []byte(`{
		"total": 2,
		"items": [
			{
				"type": "GALLERY",
				"item": {
					"UUID": "gallery-uuid",
					"name": "Snarky",
					"path": "/model/liz-ocean/gallery/20260728/SNARKY",
					"publishedAt": "2026-07-28T07:00:00.000Z",
					"thumbnailCoverPathSfw": "/media/sfw-cover.jpg",
					"thumbnailCoverPath": "/media/cover.jpg",
					"models": [{"name": "Liz Ocean"}]
				}
			},
			{
				"type": "MOVIE",
				"item": {
					"name": "Behind the Scenes",
					"path": "/model/liz-ocean/movie/20260727/BEHIND_THE_SCENES",
					"models": [{"name": "Liz Ocean"}]
				}
			}
		]
	}`)

	results, total, err := parseAlsscanSearchResponse(body)
	if err != nil {
		t.Fatalf("parseAlsscanSearchResponse() error = %v", err)
	}
	if total != 2 || len(results) != 1 {
		t.Fatalf("parseAlsscanSearchResponse() = %d results, total %d; want 1 result, total 2", len(results), total)
	}
	result := results[0]
	if result.Provider != "Alsscan" || result.Title != "Snarky" ||
		result.URL != "https://www.alsscan.com/model/liz-ocean/gallery/20260728/SNARKY" ||
		result.Thumbnail != "https://www.alsscan.com/media/sfw-cover.jpg" ||
		result.ReleaseDate != "2026-07-28" || result.SourceID != "gallery-uuid" ||
		len(result.Models) != 1 || result.Models[0] != "Liz Ocean" {
		t.Fatalf("unexpected Alsscan search result: %#v", result)
	}
}

func TestAlsscanSearchPageCountIsBounded(t *testing.T) {
	tests := []struct {
		total     int
		want      int
		wantError bool
	}{
		{total: 0, want: 1},
		{total: 79, want: 2},
		{total: alsscanSearchPageSize * alsscanMaxSearchPages, want: alsscanMaxSearchPages},
		{total: alsscanSearchPageSize*alsscanMaxSearchPages + 1, wantError: true},
		{total: -1, wantError: true},
	}

	for _, tt := range tests {
		got, err := alsscanSearchPageCount(tt.total)
		if (err != nil) != tt.wantError {
			t.Errorf("alsscanSearchPageCount(%d) error = %v, wantError %t", tt.total, err, tt.wantError)
		}
		if err == nil && got != tt.want {
			t.Errorf("alsscanSearchPageCount(%d) = %d, want %d", tt.total, got, tt.want)
		}
	}
}

func TestParseAlsscanSearchResponseRejectsUnsafeGalleryURL(t *testing.T) {
	body := []byte(`{
		"total": 1,
		"items": [{
			"type": "GALLERY",
			"item": {"name": "Gallery", "path": "https://example.com/model/liz/gallery/20260728/GALLERY"}
		}]
	}`)
	if _, _, err := parseAlsscanSearchResponse(body); err == nil {
		t.Fatal("expected an error for a gallery URL outside Alsscan")
	}
}

func TestParseAlsscanGalleryMetadata(t *testing.T) {
	body, err := json.Marshal(map[string]interface{}{
		"name":                  "Snarky",
		"description":           "Public gallery description",
		"ratingAverage":         9.5,
		"publishedAt":           "2026-07-28T07:00:00.000Z",
		"thumbnailCoverPathSfw": "/media/sfw-cover.jpg",
		"thumbnailCoverPath":    "/media/cover.jpg",
		"photos":                map[string]interface{}{"total": 127},
	})
	if err != nil {
		t.Fatalf("failed to marshal gallery fixture: %v", err)
	}

	sourceURL := "https://www.alsscan.com/model/liz-ocean/gallery/20260728/SNARKY"
	metadata, err := parseAlsscanGalleryMetadata(body, sourceURL, "20260728")
	if err != nil {
		t.Fatalf("parseAlsscanGalleryMetadata() error = %v", err)
	}
	if metadata.Provider != "Alsscan" || metadata.Description != "Public gallery description" ||
		metadata.Rating != 9.5 || !metadata.ReleaseDate.Equal(time.Date(2026, 7, 28, 7, 0, 0, 0, time.UTC)) ||
		metadata.SourceURL != sourceURL || metadata.ThumbnailURL != "https://www.alsscan.com/media/sfw-cover.jpg" {
		t.Fatalf("unexpected Alsscan gallery metadata: %#v", metadata)
	}
}

func TestAlsscanGalleryPathRequiresGalleryPageOnExpectedHost(t *testing.T) {
	for _, sourceURL := range []string{
		"https://example.com/model/liz-ocean/gallery/20260728/SNARKY",
		"https://www.alsscan.com/model/liz-ocean/movie/20260728/SNARKY",
		"https://www.alsscan.com/model/liz-ocean/gallery/not-a-date/SNARKY",
	} {
		if _, _, err := alsscanGalleryPath(sourceURL); err == nil {
			t.Errorf("alsscanGalleryPath(%q) succeeded, want an error", sourceURL)
		}
	}
}
