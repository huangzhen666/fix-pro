package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"

	"github.com/fixpro/server/internal/media"
	"github.com/fixpro/server/internal/platform/config"
)

func main() {
	apply := flag.Bool("apply", false, "set or tighten the strict quota and verify it")
	maxGiB := flag.Int64("max-gib", 10, "maximum acceptable bucket capacity in GiB")
	flag.Parse()
	if flag.NArg() != 0 || *maxGiB <= 0 || *maxGiB > (1<<33)-1 {
		fmt.Fprintln(os.Stderr, "provide a positive -max-gib value")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := run(ctx, config.LoadMediaOSS(), *maxGiB<<30, *apply); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config.MediaOSS, maxBytes int64, apply bool) error {
	client, err := media.NewOSSClient(ctx, cfg)
	if err != nil {
		return err
	}
	req := &oss.GetBucketStorageQuotaRequest{Bucket: &cfg.Bucket}
	result, err := client.GetBucketStorageQuota(ctx, req)
	var serviceErr *oss.ServiceError
	if errors.As(err, &serviceErr) && serviceErr.StatusCode == 404 && serviceErr.Code == "NoSuchBucketStorageQuotaConfiguration" {
		result = &oss.GetBucketStorageQuotaResult{}
		fmt.Printf("Bucket %s (%s): no storage quota configured\n", cfg.Bucket, cfg.Region)
	} else if err != nil {
		return quotaError("get", err)
	}
	if apply && !quotaWithin(result.QuotaConfiguration, maxBytes) {
		limit := maxBytes
		if q := result.QuotaConfiguration; q != nil {
			if current := oss.ToInt64(q.StorageQuota); current > 0 && current < limit {
				limit = current
			}
		}
		_, err = client.PutBucketStorageQuota(ctx, &oss.PutBucketStorageQuotaRequest{
			Bucket: &cfg.Bucket,
			QuotaConfiguration: &oss.QuotaConfiguration{
				StorageQuota: &limit,
				Mode:         oss.StorageQuotaModeStrict,
			},
		})
		if err != nil {
			return quotaError("put", err)
		}
		maxBytes = limit
		result, err = client.GetBucketStorageQuota(ctx, req)
		if err != nil {
			return quotaError("verify", err)
		}
	}
	if q := result.QuotaConfiguration; q != nil {
		fmt.Printf("Bucket %s (%s): mode=%q quota_bytes=%d", cfg.Bucket, cfg.Region, q.Mode, oss.ToInt64(q.StorageQuota))
		if q.CurrentUsage != nil {
			fmt.Printf(" usage_bytes=%d", *q.CurrentUsage)
		}
		fmt.Println()
	}
	if !quotaWithin(result.QuotaConfiguration, maxBytes) {
		return fmt.Errorf("expected a strict storage quota of at most %d bytes", maxBytes)
	}
	return nil
}

func quotaWithin(q *oss.QuotaConfiguration, maxBytes int64) bool {
	return q != nil && q.StorageQuota != nil && *q.StorageQuota > 0 &&
		*q.StorageQuota <= maxBytes && q.Mode == oss.StorageQuotaModeStrict
}

func quotaError(operation string, err error) error {
	var response *oss.ServiceError
	if errors.As(err, &response) {
		return fmt.Errorf("OSS quota %s failed (HTTP %d, code %s, EC %s, request ID %s)",
			operation, response.StatusCode, response.Code, response.EC, response.RequestID)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("OSS quota %s timed out", operation)
	}
	return fmt.Errorf("OSS quota %s failed (%T)", operation, err)
}
