package handlers

import (
	"encoding/json"
	"fmt"
	"gallery_api/database"
	"gallery_api/models"
	"gallery_api/services"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestStartGalleryDownloadAuditQueuesIncompleteGallery(t *testing.T) {
	testDB, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:gallery-audit-handler-%d?mode=memory&cache=shared", time.Now().UnixNano())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := testDB.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	originalDB := database.DB
	database.DB = testDB
	defer func() { database.DB = originalDB }()

	if err := testDB.AutoMigrate(&models.Source{}, &models.Gallery{}, &models.Image{}); err != nil {
		t.Fatal(err)
	}

	originalQueue := services.CrawlerTaskQueue
	services.CrawlerTaskQueue = services.NewTaskQueue()
	defer func() {
		services.CrawlerTaskQueue.Stop()
		services.CrawlerTaskQueue = originalQueue
	}()

	originalStatus := currentGalleryDownloadAuditStatus()
	galleryDownloadAuditState.Lock()
	galleryDownloadAuditState.status = galleryDownloadAuditStatus{}
	galleryDownloadAuditState.Unlock()
	defer func() {
		galleryDownloadAuditState.Lock()
		galleryDownloadAuditState.status = originalStatus
		galleryDownloadAuditState.Unlock()
	}()

	sourcePage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<div id="post_message_1"><a href="photo"><img src="thumb"></a></div>`))
	}))
	defer sourcePage.Close()

	source := models.Source{Name: "source", Location: sourcePage.URL}
	if err := testDB.Create(&source).Error; err != nil {
		t.Fatal(err)
	}
	gallery := models.Gallery{Name: "incomplete gallery", SourceID: &source.ID}
	if err := testDB.Create(&gallery).Error; err != nil {
		t.Fatal(err)
	}

	originalGinMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(originalGinMode)
	router := gin.New()
	router.POST("/admin/gallery-download-audit", StartGalleryDownloadAudit)
	router.GET("/admin/gallery-download-audit", GetGalleryDownloadAuditStatus)

	startResponse := httptest.NewRecorder()
	router.ServeHTTP(startResponse, httptest.NewRequest(http.MethodPost, "/admin/gallery-download-audit", nil))
	if startResponse.Code != http.StatusAccepted {
		t.Fatalf("start status = %d, want %d: %s", startResponse.Code, http.StatusAccepted, startResponse.Body.String())
	}

	deadline := time.Now().Add(5 * time.Second)
	var status galleryDownloadAuditStatus
	for time.Now().Before(deadline) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/gallery-download-audit", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("status endpoint returned %d: %s", response.Code, response.Body.String())
		}
		if err := json.Unmarshal(response.Body.Bytes(), &status); err != nil {
			t.Fatal(err)
		}
		if !status.Running {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if status.Running {
		t.Fatal("gallery audit did not finish before timeout")
	}
	if status.Checked != 1 || status.Requeued != 1 || status.Failures == nil || status.QueueFailures == nil {
		t.Fatalf("audit status = %+v, want one checked/requeued gallery and empty failure lists", status)
	}

	var queued models.Source
	if err := testDB.First(&queued, source.ID).Error; err != nil {
		t.Fatal(err)
	}
	if queued.Status != "queued" {
		t.Fatalf("source status = %q, want queued", queued.Status)
	}
}
