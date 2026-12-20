package config

import (
	"strings"
	"testing"
)

func TestDefaultAdminCredentials(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("APP_ADMIN_USERNAME", "")
	t.Setenv("APP_ADMIN_PASSWORD", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AdminUsername != "admin" || c.AdminPassword != "12345678" {
		t.Fatal("unexpected default administrator credentials")
	}
}

func setProductionConfig(t *testing.T) {
	t.Helper()
	for key, value := range map[string]string{
		"APP_ENV": "production", "APP_ADMIN_PASSWORD": "", "MEDIA_DRIVER": "oss",
		"MEDIA_OSS_BUCKET": "fixpro-private", "MEDIA_OSS_REGION": "cn-hangzhou", "MEDIA_OSS_ENDPOINT": "",
		"DB_DSN":             "postgres://test@db/fix_pro?sslmode=require",
		"WECHAT_MINI_APP_ID": "test-app", "WECHAT_MINI_APP_SECRET": "test-secret",
		"CUSTOMER_MOBILE_ENCRYPTION_KEY": "test-encryption", "CUSTOMER_MOBILE_HASH_KEY": "test-hash",
		"APP_ADMIN_BASIC_COMPAT": "false", "APP_ADMIN_COOKIE_SECURE": "true", "WORKER_DEV_TOKEN_ENABLED": "false",
		"APP_VERSION": "bootstrap-test", "GIT_COMMIT": "bootstrap-test", "LOG_INSTANCE_ID": "bootstrap-test", "LOG_FORMAT": "json",
	} {
		t.Setenv(key, value)
	}
}

func TestProductionDoesNotUseLocalPasswordFallback(t *testing.T) {
	setProductionConfig(t)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.AdminPassword != "" {
		t.Fatal("production must not supply a default administrator password")
	}
}

func TestProductionGuards(t *testing.T) {
	for _, tc := range []struct{ name, key, value, want string }{
		{"forbidden password", "APP_ADMIN_PASSWORD", "change-me-in-production", "default admin password"},
		{"forbidden local default", "APP_ADMIN_PASSWORD", DefaultAdminPassword, "default admin password"},
		{"local storage", "MEDIA_DRIVER", "local", "local media driver"},
		{"legacy unsupported driver", "MEDIA_DRIVER", "s3", "MEDIA_DRIVER must be local or oss"},
		{"database TLS", "DB_DSN", "postgres://test@db/fix_pro?sslmode=disable", "database TLS"},
		{"missing OSS bucket", "MEDIA_OSS_BUCKET", "", "MEDIA_OSS_BUCKET"},
		{"missing OSS region", "MEDIA_OSS_REGION", "", "MEDIA_OSS_REGION"},
		{"insecure OSS endpoint", "MEDIA_OSS_ENDPOINT", "http://oss-cn-hangzhou.aliyuncs.com", "MEDIA_OSS_ENDPOINT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setProductionConfig(t)
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted %q, got %v", tc.want, err)
			}
		})
	}
}

func TestPaymentMockRequiresLocalLoopback(t *testing.T) {
	for _, tc := range []struct {
		env, addr string
		ok        bool
	}{{"local", "127.0.0.1:8080", true}, {"local", "[::1]:8080", true}, {"local", ":8080", false}, {"local", "0.0.0.0:8080", false}, {"staging", "127.0.0.1:8080", false}, {"production", "127.0.0.1:8080", false}} {
		p := Payment{MockEnabled: true, OrderTTL: 15 * 60 * 1000000000}
		if err := p.Validate(tc.env, tc.addr); (err == nil) != tc.ok {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
}
