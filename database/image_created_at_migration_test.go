package database

import (
	"testing"
	"time"

	"gallery_api/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestBackfillImageCreatedAtFromLatestGallery(t *testing.T) {
	testDB, err := gorm.Open(sqlite.Open("file:image-created-at-migration?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()

	if err := testDB.AutoMigrate(&models.Image{}, &models.Gallery{}); err != nil {
		t.Fatalf("migrate test schema: %v", err)
	}

	olderDate := time.Date(2026, time.October, 27, 13, 43, 0, 0, time.UTC)
	newerDate := time.Date(2026, time.November, 20, 22, 15, 0, 0, time.UTC)
	galleries := []models.Gallery{
		{Name: "Older", CreatedAt: olderDate},
		{Name: "Newer", CreatedAt: newerDate},
	}
	if err := testDB.Create(&galleries).Error; err != nil {
		t.Fatalf("create galleries: %v", err)
	}

	images := []models.Image{
		{Filename: "backfill-null.jpg", Galleries: []*models.Gallery{&galleries[0], &galleries[1]}},
		{Filename: "backfill-zero.jpg", Galleries: []*models.Gallery{&galleries[0], &galleries[1]}},
		{Filename: "unlinked.jpg"},
		{Filename: "already-dated.jpg", CreatedAt: olderDate},
	}
	if err := testDB.Create(&images).Error; err != nil {
		t.Fatalf("create images: %v", err)
	}
	if err := testDB.Model(&models.Image{}).Where("id IN ?", []uint{images[0].ID, images[2].ID}).Update("created_at", nil).Error; err != nil {
		t.Fatalf("null image timestamps: %v", err)
	}
	if err := testDB.Model(&models.Image{}).Where("id = ?", images[1].ID).Update("created_at", "0001-01-01 00:00:00+00:00").Error; err != nil {
		t.Fatalf("set zero-date image timestamp: %v", err)
	}

	rowsAffected, err := backfillImageCreatedAtFromLatestGallery(testDB)
	if err != nil {
		t.Fatalf("backfill image timestamps: %v", err)
	}
	if rowsAffected != 2 {
		t.Fatalf("backfilled rows = %d, want 2", rowsAffected)
	}

	var backfilledNull, backfilledZero, unlinked, alreadyDated models.Image
	for i, image := range []struct {
		record *models.Image
		id     uint
	}{
		{record: &backfilledNull, id: images[0].ID},
		{record: &backfilledZero, id: images[1].ID},
	} {
		if err := testDB.First(image.record, image.id).Error; err != nil {
			t.Fatalf("load backfilled image %d: %v", i, err)
		}
		if !image.record.CreatedAt.Equal(newerDate) {
			t.Errorf("backfilled image %d created_at = %s, want latest gallery date %s", i, image.record.CreatedAt, newerDate)
		}
	}
	if err := testDB.First(&unlinked, images[2].ID).Error; err != nil {
		t.Fatalf("load unlinked image: %v", err)
	}
	if !unlinked.CreatedAt.IsZero() {
		t.Fatalf("unlinked image created_at = %s, want unchanged zero timestamp", unlinked.CreatedAt)
	}
	if err := testDB.First(&alreadyDated, images[3].ID).Error; err != nil {
		t.Fatalf("load already-dated image: %v", err)
	}
	if !alreadyDated.CreatedAt.Equal(olderDate) {
		t.Fatalf("existing created_at = %s, want unchanged %s", alreadyDated.CreatedAt, olderDate)
	}

	rowsAffected, err = backfillImageCreatedAtFromLatestGallery(testDB)
	if err != nil {
		t.Fatalf("repeat timestamp backfill: %v", err)
	}
	if rowsAffected != 0 {
		t.Fatalf("second backfill changed %d rows, want 0", rowsAffected)
	}
}
