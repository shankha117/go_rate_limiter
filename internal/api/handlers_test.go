package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	// Create a new Handler instance. In a real test, you might want to set up a mock Redis connection here.
	h := NewHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	w := httptest.NewRecorder()

	h.Health(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code 200, got %d", w.Code)
	}

	expectedBody := `{"status":"ok"}` + "\n" // json.Encoder adds a newline after encoding
	if w.Body.String() != expectedBody {
		t.Fatalf("Expected body %s, got %s", expectedBody, w.Body.String())
	}
}
