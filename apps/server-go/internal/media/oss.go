package media

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"

	"github.com/fixpro/server/internal/platform/config"
)

type ossStorage struct {
	bucket string
	client *oss.Client
}

func NewOSS(ctx context.Context, db *sql.DB, cfg config.MediaOSS) (*Service, error) {
	limits, err := config.LoadMediaUploadLimits()
	if err != nil {
		return nil, err
	}
	client, err := NewOSSClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	store := &ossStorage{bucket: cfg.Bucket, client: client}
	return &Service{db: db, store: store, uploadLimits: &limits}, nil
}

func NewOSSClient(ctx context.Context, cfg config.MediaOSS) (*oss.Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	provider := credentials.NewEnvironmentVariableCredentialsProvider()
	if cfg.RAMRole != "" {
		provider = credentials.NewEcsRoleCredentialsProvider(credentials.EcsRamRole(cfg.RAMRole))
	}
	credentialsCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if _, err := provider.GetCredentials(credentialsCtx); err != nil {
		return nil, errors.New("OSS credentials unavailable: configure the ECS RAM role or OSS credential environment variables")
	}

	options := oss.LoadDefaultConfig().WithRegion(cfg.Region).WithCredentialsProvider(provider)
	if cfg.Endpoint != "" {
		options.WithEndpoint(cfg.Endpoint)
	}
	return oss.NewClient(options), nil
}

func (s *ossStorage) Put(ctx context.Context, key, contentType string, size int64, body io.ReadSeeker) error {
	if err := validateKey(key); err != nil {
		return err
	}
	_, err := s.client.PutObject(ctx, &oss.PutObjectRequest{
		Bucket:        &s.bucket,
		Key:           &key,
		ContentType:   &contentType,
		ContentLength: &size,
		Body:          body,
	})
	return ossOperationError("upload", err)
}

func (s *ossStorage) Open(ctx context.Context, key string, size int64) (readSeekCloser, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	// The SDK issues ranged reads through Seek, so ServeContent can handle
	// video playback without buffering the object or changing public URLs.
	f, err := s.client.OpenFile(ctx, s.bucket, key)
	if err != nil {
		if ossObjectMissing(err) || ossHeadNotFound(err) {
			return nil, fs.ErrNotExist
		}
		return nil, ossOperationError("open", err)
	}
	info, err := f.Stat()
	if err != nil || info.Size() != size {
		_ = f.Close()
		if err != nil {
			return nil, ossOperationError("stat", err)
		}
		return nil, errSizeMismatch
	}
	return f, nil
}

func (s *ossStorage) Remove(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	_, err := s.client.DeleteObject(ctx, &oss.DeleteObjectRequest{Bucket: &s.bucket, Key: &key})
	if ossObjectMissing(err) {
		return nil
	}
	return ossOperationError("delete", err)
}

func ossObjectMissing(err error) bool {
	var response *oss.ServiceError
	return errors.As(err, &response) && response.Code == "NoSuchKey"
}

// OSS HEAD responses can carry a 404 status without an XML error body.
func ossHeadNotFound(err error) bool {
	var response *oss.ServiceError
	return errors.As(err, &response) && response.StatusCode == 404 &&
		(response.Code == "" || response.Code == "BadErrorResponse")
}

func ossOperationError(operation string, err error) error {
	if err == nil {
		return nil
	}
	var response *oss.ServiceError
	if errors.As(err, &response) {
		return fmt.Errorf("OSS %s failed (HTTP %d, code %s, request ID %s)", operation, response.StatusCode, response.Code, response.RequestID)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	// SDK client errors can include endpoint or credential configuration values.
	return fmt.Errorf("OSS %s failed (%T)", operation, err)
}
