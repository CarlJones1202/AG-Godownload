package handlers

import (
	"gallery_api/database"
	"gallery_api/models"
	"gallery_api/services"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type galleryDownloadAuditFailure struct {
	GalleryID uint   `json:"gallery_id"`
	Error     string `json:"error"`
}

type galleryDownloadAuditStatus struct {
	Running        bool                          `json:"running"`
	Started        bool                          `json:"started"`
	Total          int                           `json:"total"`
	Processed      int                           `json:"processed"`
	Checked        int                           `json:"checked"`
	Matched        int                           `json:"matched"`
	Requeued       int                           `json:"requeued"`
	AlreadyPending int                           `json:"already_pending"`
	Skipped        int                           `json:"skipped"`
	Failures       []galleryDownloadAuditFailure `json:"failures"`
	QueueFailures  []galleryDownloadAuditFailure `json:"queue_failures"`
	Error          string                        `json:"error,omitempty"`
}

var galleryDownloadAuditState struct {
	sync.RWMutex
	status galleryDownloadAuditStatus
}

func GetGalleryDownloadAuditStatus(c *gin.Context) {
	galleryDownloadAuditState.RLock()
	status := galleryDownloadAuditState.status
	status.Failures = append([]galleryDownloadAuditFailure{}, status.Failures...)
	status.QueueFailures = append([]galleryDownloadAuditFailure{}, status.QueueFailures...)
	galleryDownloadAuditState.RUnlock()

	c.JSON(http.StatusOK, status)
}

func StartGalleryDownloadAudit(c *gin.Context) {
	galleryDownloadAuditState.Lock()
	if galleryDownloadAuditState.status.Running {
		galleryDownloadAuditState.Unlock()
		c.JSON(http.StatusConflict, gin.H{"error": "A gallery download audit is already running"})
		return
	}
	galleryDownloadAuditState.status = galleryDownloadAuditStatus{
		Running:       true,
		Started:       true,
		Failures:      []galleryDownloadAuditFailure{},
		QueueFailures: []galleryDownloadAuditFailure{},
	}
	galleryDownloadAuditState.Unlock()

	go runGalleryDownloadAudit()
	c.JSON(http.StatusAccepted, currentGalleryDownloadAuditStatus())
}

func currentGalleryDownloadAuditStatus() galleryDownloadAuditStatus {
	galleryDownloadAuditState.RLock()
	defer galleryDownloadAuditState.RUnlock()
	return galleryDownloadAuditState.status
}

func runGalleryDownloadAudit() {
	batch, err := services.AuditAllGallerySourcesWithProgress(func(completed, total int) {
		galleryDownloadAuditState.Lock()
		galleryDownloadAuditState.status.Processed = completed
		galleryDownloadAuditState.status.Total = total
		galleryDownloadAuditState.Unlock()
	})
	if err != nil {
		galleryDownloadAuditState.Lock()
		galleryDownloadAuditState.status.Error = err.Error()
		galleryDownloadAuditState.status.Running = false
		galleryDownloadAuditState.Unlock()
		return
	}

	galleryDownloadAuditState.Lock()
	galleryDownloadAuditState.status.Total = batch.Total
	galleryDownloadAuditState.status.Checked = len(batch.Audits)
	galleryDownloadAuditState.status.Skipped = batch.Skipped
	galleryDownloadAuditState.status.Failures = make([]galleryDownloadAuditFailure, 0, len(batch.Failures))
	for _, failure := range batch.Failures {
		galleryDownloadAuditState.status.Failures = append(galleryDownloadAuditState.status.Failures, galleryDownloadAuditFailure{
			GalleryID: failure.GalleryID,
			Error:     failure.Err.Error(),
		})
	}
	galleryDownloadAuditState.Unlock()

	for _, audit := range batch.Audits {
		if !audit.SourceRequeued {
			galleryDownloadAuditState.Lock()
			if audit.SourcePending {
				galleryDownloadAuditState.status.AlreadyPending++
			} else {
				galleryDownloadAuditState.status.Matched++
			}
			galleryDownloadAuditState.Unlock()
			continue
		}

		var source models.Source
		if err := database.DB.Select("id", "location").First(&source, audit.SourceID).Error; err != nil {
			appendGalleryDownloadAuditQueueFailure(audit.GalleryID, err.Error())
			continue
		}
		if err := services.QueueSource(source); err != nil {
			appendGalleryDownloadAuditQueueFailure(audit.GalleryID, err.Error())
			continue
		}
		galleryDownloadAuditState.Lock()
		galleryDownloadAuditState.status.Requeued++
		galleryDownloadAuditState.Unlock()
	}

	galleryDownloadAuditState.Lock()
	galleryDownloadAuditState.status.Running = false
	galleryDownloadAuditState.Unlock()
}

func appendGalleryDownloadAuditQueueFailure(galleryID uint, message string) {
	galleryDownloadAuditState.Lock()
	galleryDownloadAuditState.status.QueueFailures = append(
		galleryDownloadAuditState.status.QueueFailures,
		galleryDownloadAuditFailure{GalleryID: galleryID, Error: message},
	)
	galleryDownloadAuditState.Unlock()
}
