package media

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

func TestOSSStorageStreamsMediaAndSupportsRangeRequests(t *testing.T) {
	const bucket = "private-media"
	const key = "work_order_evidence/test.mp4"
	const payload = "0123456789"
	var mu sync.Mutex
	var stored []byte
	var ranges []string
	endpoint := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path != "/"+bucket+"/"+key || !strings.HasPrefix(r.Header.Get("Authorization"), "OSS4-HMAC-SHA256 ") {
			t.Errorf("unexpected OSS request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.Method {
		case http.MethodPut:
			if r.Header.Get("Content-Type") != "video/mp4" || r.ContentLength != int64(len(payload)) {
				t.Error("uploaded object did not carry the expected type and size")
			}
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			stored = body
			w.WriteHeader(http.StatusOK)
		case http.MethodGet, http.MethodHead:
			if stored == nil {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if r.Method == http.MethodGet {
				ranges = append(ranges, r.Header.Get("Range"))
			}
			w.Header().Set("ETag", `"media-version"`)
			w.Header().Set("Content-Type", "video/mp4")
			http.ServeContent(w, r, "test.mp4", time.Time{}, bytes.NewReader(stored))
		case http.MethodDelete:
			stored = nil
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer endpoint.Close()

	options := oss.LoadDefaultConfig().
		WithRegion("cn-hangzhou").
		WithEndpoint(endpoint.URL).
		WithUsePathStyle(true).
		WithHttpClient(endpoint.Client()).
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test-id", "test-secret"))
	store := &ossStorage{bucket: bucket, client: oss.NewClient(options)}
	ctx := context.Background()
	size := int64(len(payload))
	if err := store.Put(ctx, key, "video/mp4", size, strings.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	f, err := store.Open(ctx, key, size)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/media/1", nil)
	req.Header.Set("Range", "bytes=3-6")
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(rec, req, "test.mp4", time.Time{}, f)
	if rec.Code != http.StatusPartialContent || rec.Header().Get("Content-Range") != "bytes 3-6/10" || rec.Body.String() != "3456" {
		t.Fatalf("range response = %d %q %q", rec.Code, rec.Header().Get("Content-Range"), rec.Body.String())
	}
	mu.Lock()
	if len(ranges) != 1 || !strings.HasPrefix(ranges[0], "bytes=3-") {
		t.Errorf("OSS range requests = %v", ranges)
	}
	mu.Unlock()

	if _, err := store.Open(ctx, key, size-1); !errors.Is(err, errSizeMismatch) {
		t.Fatalf("expected metadata mismatch, got %v", err)
	}
	if err := store.Remove(ctx, key); err != nil {
		t.Fatal(err)
	}
	if err := store.Remove(ctx, key); err != nil {
		t.Fatalf("retrying deletion: %v", err)
	}
	if _, err := store.Open(ctx, key, size); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected missing object, got %v", err)
	}
}
