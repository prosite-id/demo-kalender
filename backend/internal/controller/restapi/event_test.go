package restapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prosite-id/demo-kalender/backend/internal/controller/restapi"
	"github.com/prosite-id/demo-kalender/backend/internal/entity"
	"github.com/prosite-id/demo-kalender/backend/internal/repo/memory"
	"github.com/prosite-id/demo-kalender/backend/internal/usecase"
)

func newRouter() http.Handler {
	fixed := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	return restapi.NewRouter(usecase.NewEventService(memory.NewEvents(), func() time.Time { return fixed }))
}

func send(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestEventLifecycle(t *testing.T) {
	t.Parallel()
	h := newRouter()

	created := send(h, http.MethodPost, "/v1/events", `{"title":"Libur nasional","description":"Tahun baru","date":"2027-01-01"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("POST /v1/events = %d, want 201: %s", created.Code, created.Body)
	}
	var e entity.Event
	if err := json.Unmarshal(created.Body.Bytes(), &e); err != nil || e.ID == "" {
		t.Fatalf("created body %q: %v", created.Body, err)
	}

	january := send(h, http.MethodGet, "/v1/events?month=2027-01", "")
	if january.Code != http.StatusOK || !bytes.Contains(january.Body.Bytes(), []byte("Libur nasional")) {
		t.Fatalf("GET january = %d: %s", january.Code, january.Body)
	}
	february := send(h, http.MethodGet, "/v1/events?month=2027-02", "")
	if february.Code != http.StatusOK || bytes.Contains(february.Body.Bytes(), []byte("Libur nasional")) {
		t.Fatalf("GET february should not list the holiday: %d %s", february.Code, february.Body)
	}

	if rec := send(h, http.MethodDelete, "/v1/events/"+e.ID, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d, want 204", rec.Code)
	}
	if rec := send(h, http.MethodDelete, "/v1/events/"+e.ID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE = %d, want 404", rec.Code)
	}
}

func TestBadInputIsRejectedWithoutServerError(t *testing.T) {
	t.Parallel()
	h := newRouter()
	cases := []struct {
		name, method, target, body string
	}{
		{"not json", http.MethodPost, "/v1/events", `{"title":`},
		{"unknown field", http.MethodPost, "/v1/events", `{"title":"Rapat","tanggal":"2027-01-01"}`},
		{"blank title", http.MethodPost, "/v1/events", `{"title":" ","date":"2027-01-01"}`},
		{"bad date", http.MethodPost, "/v1/events", `{"title":"Rapat","date":"01/01/2027"}`},
		{"missing month", http.MethodGet, "/v1/events", ""},
		{"bad month", http.MethodGet, "/v1/events?month=2027-13", ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if rec := send(h, tt.method, tt.target, tt.body); rec.Code != http.StatusBadRequest {
				t.Fatalf("%s = %d, want 400: %s", tt.name, rec.Code, rec.Body)
			}
		})
	}
}

func TestHealthz(t *testing.T) {
	t.Parallel()
	if rec := send(newRouter(), http.MethodGet, "/healthz", ""); rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d, want 200", rec.Code)
	}
}
