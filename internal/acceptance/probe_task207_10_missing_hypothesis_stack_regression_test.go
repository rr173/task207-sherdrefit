package acceptance

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"task207-sherdrefit/internal/httpapi"
	"task207-sherdrefit/internal/service"
)

func TestBug10_MissingHypothesisReturnsNotFound(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/missing-hypothesis.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/hypotheses/missing/evidence", bytes.NewBufferString(`{"kind":"note","description":"x","supports":true}`))
	rec := httptest.NewRecorder()
	httpapi.New(app).Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
