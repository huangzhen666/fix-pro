package app

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fixpro/server/internal/platform/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// The static overview path must never be interpreted as a work-order ID.
func TestWorkerOverviewUsesStaticRoute(t *testing.T) {
	db, err := sql.Open("pgx", "postgres://invalid:invalid@127.0.0.1:1/invalid?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	core, logs := observer.New(zap.InfoLevel)
	h, err := New(config.Config{Env: "local", MediaDriver: "local", MediaLocalRoot: t.TempDir()}, db, zap.New(core))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/worker/work-orders/overview", "/api/v1/worker/work-orders/overview?refresh=1"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		entries := logs.FilterMessage("request completed").All()
		if len(entries) == 0 {
			t.Fatal("no request completion log")
		}
		route := entries[len(entries)-1].ContextMap()["route"]
		if route != "GET /api/v1/worker/work-orders/overview" {
			t.Fatalf("overview matched the wrong route: %v", route)
		}
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("overview lost session protection: %d %s", w.Code, w.Body.String())
		}
	}
}
