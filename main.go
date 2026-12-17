package main

import (
	"context"
	"gallery_api/config"
	"gallery_api/database"
	"gallery_api/handlers"
	"gallery_api/logger"
	"gallery_api/services"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	httpShutdownTimeout   = 5 * time.Second
	workerShutdownTimeout = 30 * time.Second
)

type shutdownWaitResult int

const (
	shutdownCompleted shutdownWaitResult = iota
	shutdownTimedOut
	shutdownInterrupted
)

func waitForShutdownStep(done <-chan struct{}, interrupts <-chan os.Signal, timeout time.Duration) (shutdownWaitResult, os.Signal) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-done:
		return shutdownCompleted, nil
	case sig := <-interrupts:
		return shutdownInterrupted, sig
	case <-timer.C:
		return shutdownTimedOut, nil
	}
}

func main() {
	// Load Configuration
	config.Load()

	// Configure logger from config
	logger.SetLevelFromString(config.Global.LogLevel)

	// Initialize Database
	database.Connect(config.Global.DatabaseDSN())
	database.Migrate()
	database.MigrateData()

	// Clean up duplicate scan results from previous runs
	if err := services.CleanupDuplicateScans(); err != nil {
		logger.Warnf("Failed to cleanup duplicate scans: %v", err)
	}
	if err := services.RestorePendingScans(); err != nil {
		logger.Errorf("Failed to restore pending person scans: %v", err)
	}

	// Ensure uploads directory exists
	if err := services.EnsureUploadsDir(); err != nil {
		logger.Fatal("Failed to create uploads directory:", err)
	}

	// Run startup verification tasks sequentially to avoid memory thrashing.
	// Order matters: file_exists must be synced first (the recovery passes
	// below select on it instead of re-stat'ing), duplicates are removed
	// before any re-downloads start, and both bulk recoveries are launched
	// before the slower metadata/thumbnail passes so downloads begin within
	// seconds of process start and those passes run alongside them.
	go func() {
		services.RunMissingFileRecovery()

		logger.Info("Starting scanning for missing video metadata...")
		if err := services.ScanMissingMetadata(database.DB, false); err != nil {
			logger.Error("Video metadata scan failed:", err)
		} else {
			logger.Info("Video metadata scan completed successfully")
		}

		logger.Info("Starting migration for missing provider thumbnails...")
		if err := services.MigrateMissingProviderThumbnails(); err != nil {
			logger.Error("Provider thumbnail migration failed:", err)
		}

		if valid, fixed, err := services.ValidateProviderThumbnails(); err != nil {
			logger.Error("Provider thumbnail validation failed:", err)
		} else {
			logger.Infof("Provider thumbnail validation: %d valid, %d fixed/updated", valid, fixed)
		}

		logger.Info("Syncing retroactive video titles to source names...")
		if updated, err := services.SyncVideoTitlesToSourceNames(); err != nil {
			logger.Error("Video title sync failed:", err)
		} else {
			logger.Infof("Video title sync complete, %d videos updated", updated)
		}
	}()

	// Restore queued/interrupted crawls before workers begin processing.
	if err := services.RequeuePendingCrawls(); err != nil {
		logger.Errorf("Failed to re-queue pending crawls: %v", err)
	}

	// Start video worker
	services.StartVideoWorker()

	// Start workers
	services.StartCrawlerWorker()
	services.StartWebSocketHub()
	services.StartScanWorker()
	services.StartDailyScanScheduler()

	// Content similarity: build vector index, load taste profile, start embedder
	if err := services.InitEmbedding(); err != nil {
		logger.Fatal("Embedding initialization failed:", err)
	}
	if err := services.DefaultProfile.Rebuild(); err != nil {
		logger.Error("Taste profile rebuild failed:", err)
	}
	services.StartEmbeddingWorker()
	logger.Info("Background workers started")

	r := gin.Default()

	// Routes
	r.POST("/sources", handlers.CreateSource)
	r.GET("/sources", handlers.GetSources)
	r.GET("/sources/guess-name", handlers.GuessName)
	// Retry endpoints
	r.GET("/admin/failed-images", handlers.GetFailedImages)
	r.POST("/admin/failed-images/:id/retry", handlers.RetryImage)
	r.POST("/admin/failed-images/retry-all", handlers.RetryAllImages)
	r.GET("/admin/failed-sources", handlers.GetFailedSources)
	r.POST("/admin/failed-sources/:id/retry", handlers.RetrySource)
	r.POST("/admin/failed-sources/retry-all", handlers.RetryAllSources)
	r.GET("/admin/gallery-download-audit", handlers.GetGalleryDownloadAuditStatus)
	r.POST("/admin/gallery-download-audit", handlers.StartGalleryDownloadAudit)
	r.POST("/sources/:id/crawl", handlers.CrawlSource)
	r.DELETE("/sources/:id", handlers.DeleteSource)
	r.PATCH("/sources/:id/priority", handlers.UpdateSourcePriority)
	r.POST("/sources/bulk-import", handlers.BulkImportSources)
	r.GET("/downloads/status", handlers.GetDownloadStatus)
	r.GET("/ws", services.HandleWebSocket)
	// Maintenance: cleanup duplicate images
	r.POST("/cleanup-dupes", handlers.CleanupDupes)
	// Maintenance: purge known hotlinking-placeholder images (imagetwist etc.)
	r.POST("/purge-placeholders", handlers.PurgePlaceholders)
	r.POST("/admin/sync-file-exists", handlers.SyncFileExists)

	r.POST("/galleries", handlers.CreateGallery)
	r.GET("/galleries", handlers.GetGalleries)
	r.GET("/galleries/:id", handlers.GetGallery)
	r.POST("/galleries/:id/images", handlers.AddImageToGallery)
	r.DELETE("/galleries/:id", handlers.DeleteGallery)
	r.PUT("/galleries/:id", handlers.UpdateGallery)
	r.GET("/galleries/:id/people", handlers.GetGalleryPeople)
	r.GET("/galleries/:id/search-metadata", handlers.SearchGalleryMetadata)
	r.POST("/galleries/:id/scrape-metadata", handlers.ScrapeGalleryMetadata)
	r.POST("/galleries/:id/update-provider", handlers.UpdateGalleryProvider)

	r.POST("/people", handlers.CreatePerson)
	r.GET("/people", handlers.GetPeople)
	r.GET("/people/:id", handlers.GetPerson)
	r.PUT("/people/:id", handlers.UpdatePerson)
	r.DELETE("/people/:id", handlers.DeletePerson)
	r.POST("/people/:id/link-galleries", handlers.LinkPersonToGalleries)
	r.POST("/people/:id/galleries/:galleryId", handlers.LinkGalleryToPerson)
	r.DELETE("/people/:id/galleries/:galleryId", handlers.UnlinkGalleryFromPerson)
	r.POST("/people/:id/images/:imageId", handlers.LinkImageToPerson)
	r.DELETE("/people/:id/images/:imageId", handlers.UnlinkImageFromPerson)
	r.GET("/people/:id/images", handlers.GetPersonImages)
	r.POST("/people/:id/profile-image", handlers.SetPersonProfileImage)
	r.DELETE("/people/:id/profile-image", handlers.ClearPersonProfileImage)

	// New identifier system routes
	r.GET("/identifiers/sources", handlers.ListIdentifierSources)
	r.GET("/identifiers/:source/search", handlers.SearchIdentifier)
	r.GET("/people/:id/identifiers", handlers.GetPersonIdentifiers)
	r.POST("/people/:id/identifiers", handlers.LinkIdentifier)
	r.DELETE("/people/:id/identifiers/:identifierId", handlers.UnlinkIdentifier)

	// Auto-tag routes
	r.POST("/people/:id/auto-tag", handlers.AutoTagPerson)
	r.POST("/people/:id/auto-tag/apply", handlers.ApplyAutoTagSuggestions)
	r.POST("/people/:id/exclude-gallery/:galleryId", handlers.ExcludeGalleryFromPerson)
	r.POST("/people/:id/exclude-video/:imageId", handlers.ExcludeVideoFromPerson)
	r.GET("/people/:id/exclusions", handlers.GetPersonExclusions)
	r.DELETE("/people/:id/exclusions/:exclusionId", handlers.RemoveExclusion)

	// Provider alias routes
	r.GET("/people/:id/provider-aliases", handlers.GetProviderAliases)
	r.POST("/people/:id/provider-alias-import-preview", handlers.PreviewIndexxxProviderAliases)
	r.POST("/people/:id/provider-aliases", handlers.CreateProviderAlias)
	r.DELETE("/people/:id/provider-aliases/:aliasId", handlers.DeleteProviderAlias)

	// Person scan routes
	r.POST("/people/:id/scan", handlers.TriggerPersonScan)
	r.GET("/people/:id/scans", handlers.GetPersonScanResults)
	r.POST("/people/:id/link-found-gallery", handlers.LinkFoundGallery)
	r.POST("/people/:id/link-unsure-gallery", handlers.LinkUnsureGallery)
	r.POST("/people/:id/exclude-scan-result", handlers.ExcludeScanResult)

	// Admin: all missing galleries across all people
	r.GET("/admin/missing-galleries", handlers.GetAllMissingGalleries)
	r.POST("/admin/recheck-missing-galleries", handlers.RecheckAllPeople)
	r.GET("/admin/missing-galleries/not-wanted", handlers.GetNotWantedGalleries)
	r.DELETE("/admin/missing-galleries/not-wanted/:id", handlers.RemoveNotWantedGallery)

	// ViperGirls search results for missing galleries
	r.GET("/admin/vipergirls/search", handlers.SearchVipergirls)
	r.POST("/admin/vipergirls/scrape", handlers.ScrapeVipergirls)

	// Old StashDB routes (kept for backward compatibility)
	r.GET("/stashdb/search", handlers.SearchStashDB)
	r.POST("/people/:id/stashdb/link", handlers.LinkStashDB)

	// Stats routes
	r.GET("/api/stats", handlers.GetDashboardStats)

	// Database export/restore (support both /export/db and /api/export/db)
	r.GET("/export/db", handlers.ExportDB)
	r.POST("/import/db", handlers.ImportDB)
	r.GET("/api/export/db", handlers.ExportDB)
	r.POST("/api/import/db", handlers.ImportDB)
	r.GET("/people/:id/stats", handlers.GetPersonStats)

	// Source scan routes
	r.GET("/people/:id/scan", handlers.ScanPersonFromSource)

	// Tag routes
	r.GET("/tags", handlers.GetTags)
	r.GET("/tags/top", handlers.GetTopTags)
	r.GET("/tags/search", handlers.SearchTags)
	r.POST("/tags", handlers.CreateTag)
	r.POST("/images/:imageId/tags/:tagId", handlers.LinkTagToImage)
	r.DELETE("/images/:imageId/tags/:tagId", handlers.UnlinkTagFromImage)

	// Image routes
	r.DELETE("/images/:imageId", handlers.DeleteImage)
	r.POST("/images/:imageId/favorite", handlers.ToggleFavorite)
	r.PATCH("/images/:imageId/vr-mode", handlers.UpdateImageVrMode)
	r.PATCH("/images/:imageId/thumbnail-time", handlers.UpdateVideoThumbnailTime)
	r.PATCH("/images/:imageId/title", handlers.UpdateImageTitle)
	r.GET("/images", handlers.GetImages)
	r.GET("/search/color", handlers.SearchByColor)
	r.GET("/colors/top", handlers.GetTopColors)

	// Content similarity + ratings
	r.GET("/similar/:id", handlers.GetSimilarImages)
	r.GET("/similar", handlers.GetSimilarImages) // ?ids=<base64 JSON array>
	r.POST("/recommendations/events", handlers.RecordRecommendationEvent)
	r.GET("/admin/recommendations/metrics", handlers.GetRecommendationMetrics)
	r.PUT("/ratings/:imageId", handlers.SetImageRating)
	r.GET("/ratings/:imageId", handlers.GetImageRating)
	r.DELETE("/ratings/:imageId", handlers.ClearImageRating)
	r.POST("/profile/reset", handlers.ResetProfile)
	r.POST("/admin/embed/backfill", handlers.BackfillEmbeddings)
	r.GET("/admin/embed/status", handlers.GetEmbedStatus)

	// Static file serving
	r.GET("/thumbnails/*filepath", handlers.ServeThumbnail)
	r.GET("/images/*filepath", handlers.ServeImage)
	r.Static("/person-images", "./uploads/person_images")

	srv := &http.Server{
		Addr:         ":" + config.Global.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // no write timeout — crawls/uploads can be long
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting on :" + config.Global.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for the first interrupt; another one will force termination.
	quit := make(chan os.Signal, 2)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(quit)
	sig := <-quit
	logger.Infof("Received signal %v, shutting down gracefully...", sig)

	// Step 1: Stop accepting HTTP requests, but don't let long handlers hold up
	// shutdown indefinitely.
	ctx, cancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
	httpStopped := make(chan struct{})
	var httpShutdownErr error
	go func() {
		httpShutdownErr = srv.Shutdown(ctx)
		close(httpStopped)
	}()
	result, secondSignal := waitForShutdownStep(httpStopped, quit, httpShutdownTimeout)
	cancel()
	if result == shutdownInterrupted {
		logger.Errorf("Received second signal %v; forcing immediate shutdown", secondSignal)
		os.Exit(1)
	}
	if result == shutdownTimedOut {
		logger.Errorf("HTTP server did not stop within %s; closing active connections", httpShutdownTimeout)
		if err := srv.Close(); err != nil && err != http.ErrServerClosed {
			logger.Errorf("HTTP server force-close error: %v", err)
		}
	} else if httpShutdownErr != nil {
		logger.Errorf("HTTP server shutdown error: %v", httpShutdownErr)
	}

	// Step 2: Stop workers from starting queued sources and allow active work a
	// bounded time to finish. Sources still marked crawling/queued are restored
	// by RequeuePendingCrawls on the next startup.
	workersStopped := make(chan struct{})
	go func() {
		services.StopWorkers()
		close(workersStopped)
	}()
	result, secondSignal = waitForShutdownStep(workersStopped, quit, workerShutdownTimeout)
	if result == shutdownInterrupted {
		logger.Errorf("Received second signal %v; forcing immediate shutdown", secondSignal)
		os.Exit(1)
	}
	if result == shutdownTimedOut {
		logger.Errorf("Background workers did not stop within %s; forcing process exit. Crawls still queued or active will be recovered on restart.", workerShutdownTimeout)
		os.Exit(1)
	}

	// PostgreSQL is an external service managed by start-db.ps1/stop-db.ps1.
	// Stopping the API must not close or stop that database server.
	logger.Info("API shutdown complete; PostgreSQL left running")
}
