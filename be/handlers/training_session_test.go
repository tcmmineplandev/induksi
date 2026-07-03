package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fe/config"

	"github.com/gin-gonic/gin"
)

// A simple test for the GetTrainingSessionDetail endpoint using Gin's testing features.
// Assumes that config.DB is connected if you run this with actual DB, or you can mock it.
// For the purpose of this demonstration, we'll test the route behavior when the code is missing or not found.
func TestGetTrainingSessionDetail_NotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Since we are not initializing the actual DB connection here,
	// config.DB will be nil or not pointing to a real DB, so it will likely fail or panic
	// unless we skip it or mock it. To safely test the handler structure without a real DB:
	// If config.DB is nil, the query will panic. In a real project, we would use a mock DB or test DB.
	if config.DB == nil {
		t.Skip("Database not connected, skipping TestGetTrainingSessionDetail_NotFound")
	}

	r := gin.Default()
	r.GET("/api/admin/sessions/:code/detail", GetTrainingSessionDetail)

	req, _ := http.NewRequest(http.MethodGet, "/api/admin/sessions/INVALIDCODE/detail", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404 Not Found, got %d", w.Code)
	}

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response JSON: %v", err)
	}

	if response["success"] == true {
		t.Errorf("Expected success false, got true")
	}
}
