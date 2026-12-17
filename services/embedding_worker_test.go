package services

import (
	"gallery_api/database"
	"gallery_api/models"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestRequeueFailedMissingEmbeddingsOnlyRetriesEligibleCurrentModel(t *testing.T) {
	testDB, err := gorm.Open(sqlite.Open("file:requeue-failed-embeddings?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	defer sqlDB.Close()

	for _, statement := range []string{
		"CREATE TABLE images (id INTEGER PRIMARY KEY, type TEXT, file_exists BOOLEAN, deleted_at DATETIME)",
		"CREATE TABLE embed_queues (id INTEGER PRIMARY KEY, image_id INTEGER UNIQUE, status TEXT, attempts INTEGER, created_at DATETIME, updated_at DATETIME)",
		"CREATE TABLE image_embeddings (id INTEGER PRIMARY KEY, image_id INTEGER UNIQUE, embedder TEXT)",
		"INSERT INTO images VALUES (1, 'image', 1, NULL), (2, 'image', 1, NULL), (3, 'image', 1, NULL), (4, 'video', 1, NULL)",
		"INSERT INTO embed_queues (id, image_id, status, attempts) VALUES (1, 1, 'failed', 4), (2, 2, 'failed', 4), (3, 3, 'deferred', 0), (4, 4, 'failed', 4)",
		"INSERT INTO image_embeddings VALUES (1, 2, 'active-model')",
	} {
		if err := testDB.Exec(statement).Error; err != nil {
			t.Fatalf("prepare test database: %v", err)
		}
	}

	originalDB := database.DB
	database.DB = testDB
	defer func() { database.DB = originalDB }()

	originalEmbedder := activeEmbedder
	activeEmbedder = &LowLevelEmbedder{name: "active-model", dim: 1}
	defer func() { activeEmbedder = originalEmbedder }()

	for len(EmbedWorkQueue) > 0 {
		<-EmbedWorkQueue
	}
	defer func() {
		for len(EmbedWorkQueue) > 0 {
			<-EmbedWorkQueue
		}
	}()

	retried, err := RequeueFailedMissingEmbeddings()
	if err != nil {
		t.Fatalf("requeue failed embeddings: %v", err)
	}
	if retried != 1 {
		t.Fatalf("expected one eligible failed embedding to be retried, got %d", retried)
	}

	var queue models.EmbedQueue
	if err := testDB.Where("image_id = ?", 1).First(&queue).Error; err != nil {
		t.Fatalf("load retried queue row: %v", err)
	}
	if queue.Status != "pending" || queue.Attempts != 0 {
		t.Fatalf("expected retry to reset status and attempts, got status=%q attempts=%d", queue.Status, queue.Attempts)
	}
	select {
	case id := <-EmbedWorkQueue:
		if id != 1 {
			t.Fatalf("expected image 1 to be queued, got %d", id)
		}
	default:
		t.Fatal("expected retried image to be submitted to the worker queue")
	}
}
