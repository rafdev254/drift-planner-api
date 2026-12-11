package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rafdev254/drift-planner-api/internal/timeutil"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(ctx context.Context) error {
	return s.err
}

func TestHealthHandlerCheck(t *testing.T) {
	clock, err := timeutil.NewClock("Asia/Jakarta")
	if err != nil {
		t.Fatalf("NewClock failed: %v", err)
	}

	t.Run("healthy database", func(t *testing.T) {
		h := NewHealthHandler(stubPinger{}, clock)
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		h.Check(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		var body healthResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.Status != "ok" || body.Database != "ok" || body.Timezone != "Asia/Jakarta" {
			t.Fatalf("unexpected response body: %+v", body)
		}
	})

	t.Run("unreachable database", func(t *testing.T) {
		h := NewHealthHandler(stubPinger{err: errors.New("connection refused")}, clock)
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		h.Check(rec, req)

		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("expected 503, got %d", rec.Code)
		}
		var body healthResponse
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.Status != "degraded" || body.Database != "unreachable" {
			t.Fatalf("unexpected response body: %+v", body)
		}
	})
}
