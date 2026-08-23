package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task207-sherdrefit/internal/service"
)

func TestHandlerServesHealthAndCreateBatch(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/router.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	h := New(app).Handler()

	health := httptest.NewRecorder()
	h.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", health.Code, http.StatusOK)
	}

	body := bytes.NewBufferString(`{"name":"Router batch","site":"Test site"}`)
	created := httptest.NewRecorder()
	h.ServeHTTP(created, httptest.NewRequest(http.MethodPost, "/api/batches", body))
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want %d: %s", created.Code, http.StatusCreated, created.Body.String())
	}
	var envelope struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Data.ID == "" || envelope.Data.Status != "recording" {
		t.Fatalf("unexpected created batch: %+v", envelope.Data)
	}
}
