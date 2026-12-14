package media

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/config"
	"github.com/fixpro/server/internal/platform/httpx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestUploadBudgetPostgres(t *testing.T) {
	dsn := os.Getenv("MEDIA_BUDGET_TEST_DSN")
	if dsn == "" {
		t.Skip("requires a migrated disposable MEDIA_BUDGET_TEST_DSN")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.HasSuffix(u.Path, "_test") {
		t.Fatal("requires a disposable test database")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	s := &Service{db: db, uploadLimits: &config.MediaUploadLimits{
		AccountCount: 2, AccountBytes: 8, GlobalCount: 20, GlobalBytes: 12,
	}}
	account := auth.Principal{OrgID: 1, Role: "WORKER", SubjectID: 21}
	other := auth.Principal{OrgID: 2, Role: "CUSTOMER", SubjectID: 21}
	upload := func(p auth.Principal, size int64, want string) {
		t.Helper()
		err := s.reserveUpload(ctx, p, size)
		if want == "" && err == nil {
			return
		}
		var failure *httpx.Error
		if !errors.As(err, &failure) || failure.Status != http.StatusTooManyRequests || failure.Code != want {
			t.Fatalf("reserve %d bytes: got %v, want %q", size, err, want)
		}
	}
	rollover := func() {
		t.Helper()
		if _, err := db.ExecContext(ctx, "UPDATE media_upload_budget SET upload_day = timezone('Asia/Shanghai', now())::date - 1"); err != nil {
			t.Fatal(err)
		}
	}
	upload(account, 5, "")
	upload(account, 4, "MEDIA_ACCOUNT_UPLOAD_LIMIT")
	upload(account, 3, "")
	upload(account, 1, "MEDIA_ACCOUNT_UPLOAD_LIMIT")
	upload(other, 5, "MEDIA_GLOBAL_UPLOAD_LIMIT")
	upload(other, 4, "")

	rollover()
	upload(account, 1, "")
	upload(account, 1, "")
	upload(account, 1, "MEDIA_ACCOUNT_UPLOAD_LIMIT")

	rollover()
	s.uploadLimits.GlobalCount = 5
	const attempts = 16
	outcomes := make(chan error, attempts)
	for i := range attempts {
		go func() {
			p := auth.Principal{OrgID: int64(i + 100), Role: "CUSTOMER", SubjectID: 1}
			outcomes <- s.reserveUpload(ctx, p, 1)
		}()
	}
	accepted := 0
	for range attempts {
		err := <-outcomes
		var failure *httpx.Error
		if err == nil {
			accepted++
		} else if !errors.As(err, &failure) || failure.Code != "MEDIA_GLOBAL_UPLOAD_LIMIT" {
			t.Errorf("parallel upload reservation: %v", err)
		}
	}
	if accepted != 5 {
		t.Fatalf("accepted %d concurrent reservations, want 5", accepted)
	}
}
