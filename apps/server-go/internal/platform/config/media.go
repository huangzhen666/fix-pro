package config

import (
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type MediaOSS struct {
	Bucket   string
	Region   string
	Endpoint string
	RAMRole  string
}

type MediaUploadLimits struct {
	AccountCount int64
	AccountBytes int64
	GlobalCount  int64
	GlobalBytes  int64
}

func LoadMediaUploadLimits() (MediaUploadLimits, error) {
	limits := MediaUploadLimits{
		AccountCount: 150,
		AccountBytes: 300 << 20,
		GlobalCount:  1500,
		GlobalBytes:  2 << 30,
	}
	for _, setting := range []struct {
		name  string
		value *int64
	}{
		{"MEDIA_UPLOAD_ACCOUNT_DAILY_COUNT", &limits.AccountCount},
		{"MEDIA_UPLOAD_ACCOUNT_DAILY_BYTES", &limits.AccountBytes},
		{"MEDIA_UPLOAD_GLOBAL_DAILY_COUNT", &limits.GlobalCount},
		{"MEDIA_UPLOAD_GLOBAL_DAILY_BYTES", &limits.GlobalBytes},
	} {
		if raw := strings.TrimSpace(os.Getenv(setting.name)); raw != "" {
			value, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || value <= 0 {
				return MediaUploadLimits{}, errors.New(setting.name + " must be a positive integer")
			}
			*setting.value = value
		}
	}
	return limits, nil
}

func LoadMediaOSS() MediaOSS {
	return MediaOSS{
		Bucket:   strings.TrimSpace(os.Getenv("MEDIA_OSS_BUCKET")),
		Region:   strings.TrimSpace(os.Getenv("MEDIA_OSS_REGION")),
		Endpoint: strings.TrimSpace(os.Getenv("MEDIA_OSS_ENDPOINT")),
		RAMRole:  strings.TrimSpace(os.Getenv("MEDIA_OSS_RAM_ROLE")),
	}
}

var ossBucket = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
var ossRegion = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)+$`)

func (c MediaOSS) Validate() error {
	if !ossBucket.MatchString(c.Bucket) {
		return errors.New("MEDIA_OSS_BUCKET must be a valid OSS bucket name")
	}
	if !ossRegion.MatchString(c.Region) {
		return errors.New("MEDIA_OSS_REGION must be a valid OSS region ID")
	}
	if c.Endpoint != "" {
		u, err := url.Parse(c.Endpoint)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			return errors.New("MEDIA_OSS_ENDPOINT must be an HTTPS service endpoint without credentials, path or query")
		}
	}
	return nil
}
