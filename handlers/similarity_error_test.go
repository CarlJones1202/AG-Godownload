package handlers

import (
	"encoding/json"
	"gallery_api/services"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetSimilarImagesReturnsServiceUnavailableWithoutIndex(t *testing.T) {
	originalMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(originalMode)

	originalIndex := services.VectorIndex
	services.VectorIndex = &services.MemoryIndex{}
	defer func() { services.VectorIndex = originalIndex }()

	router := gin.New()
	router.GET("/similar/:id", GetSimilarImages)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/similar/1", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected HTTP %d, got %d: %s", http.StatusServiceUnavailable, response.Code, response.Body.String())
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error != services.ErrNoEmbeddingsIndexed.Error() {
		t.Fatalf("expected no-index error, got %q", body.Error)
	}
}
