package acceptance

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"task207-sherdrefit/internal/httpapi"
	"task207-sherdrefit/internal/service"
)

func TestBug03_MissingBatchReturnsNotFound(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/missing-batch.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	rec := httptest.NewRecorder()
	httpapi.New(app).Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/batches/missing/matches/compute", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}
