package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task207-sherdrefit/internal/service"
)

// TestAddEvidenceToMissingHypothesisReturns404 锁定「对不存在的拼接假设添加证据」
// 应返回 404 资源不存在错误，而非让请求因空指针解引用崩溃。
//
// 回归背景：AddEvidence 曾以 h, _ := hypotheses.Get(...) 丢弃错误，
// 而该 Get 在记录缺失时返回 (nil, nil)，随后 h.Status 触发 SIGSEGV，
// 经 ServeMux 冒泡为 panic。此用例以缺失 ID 直接打点，确保错误路径返回 404。
func TestAddEvidenceToMissingHypothesisReturns404(t *testing.T) {
	app, err := service.NewApp(t.TempDir() + "/missing_hyp.db")
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	h := New(app).Handler()

	body := bytes.NewBufferString(`{"kind":"refit_test","description":"refutes the join","supports":false}`)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/hypotheses/does-not-exist/evidence", body))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusNotFound, rec.Body.String())
	}
	var env struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if env.Code != "not_found" {
		t.Fatalf("code = %q, want %q", env.Code, "not_found")
	}
	if env.Error == "" {
		t.Fatalf("expected non-empty error message")
	}
}
