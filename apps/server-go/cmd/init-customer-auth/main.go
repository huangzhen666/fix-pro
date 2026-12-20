package main

import (
	"context"
	"encoding/json"
	"flag"
	"github.com/fixpro/server/internal/customer"
	"github.com/fixpro/server/internal/platform/config"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/logging"
	"go.uber.org/zap"
	"os"
	"time"
)

func main() { os.Exit(run()) }
func run() int {
	l := logging.Bootstrap("fix-pro-init-customer-auth")
	defer func() { _ = l.Sync() }()
	execute := flag.Bool("execute", false, "clear customer test data once; stop application writers first")
	retry := flag.Bool("retry-media", false, "retry only media removals from committed manifest")
	enableLogin := flag.Bool("enable-login", false, "enable WeChat phone login while preserving existing data")
	flag.Parse()
	if *enableLogin && (*execute || *retry) {
		l.Error("choose -enable-login separately from test-data cleanup")
		return 1
	}
	c, e := config.Load()
	if e != nil {
		l.Error("initialization failed", logging.SafeError(e)...)
		return 1
	}
	if (*execute || *retry) && c.MediaDriver != "local" {
		l.Error("legacy customer test data cleanup requires local media storage")
		return 1
	}
	if *enableLogin {
		if c.WechatAppID == "" || c.WechatSecret == "" {
			l.Error("customer login requires WECHAT_MINI_APP_ID and WECHAT_MINI_APP_SECRET")
			return 1
		}
		if _, err := customer.NewMobileCodec(c.MobileEncryptionKey, c.MobileHashKey); err != nil {
			l.Error(err.Error())
			return 1
		}
	}
	c.Logging.Service = "fix-pro-init-customer-auth"
	configured, err := logging.New(c.Logging, nil)
	if err != nil {
		l.Error("invalid log configuration")
		return 1
	}
	l = configured
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	db, e := database.Open(ctx, c)
	if e != nil {
		l.Error("initialization failed", logging.SafeError(e)...)
		return 1
	}
	defer db.Close()
	if *enableLogin {
		if e = customer.EnablePhoneLogin(ctx, db, c.CustomerOrgID); e != nil {
			l.Error("enable customer phone login failed", logging.SafeError(e)...)
			return 1
		}
		l.Info("customer phone login enabled", zap.Int64("orgId", c.CustomerOrgID))
		return 0
	}
	out, e := customer.Initialize(ctx, db, c.MediaLocalRoot, *execute, *retry)
	// Raw object keys stay in the existing protected DB cleanup manifest.
	out.Objects = nil
	if err = json.NewEncoder(os.Stdout).Encode(out); err != nil {
		l.Error("report write failed")
		return 1
	}
	l.Info("initialization result", zap.String("module", "maintenance"), zap.String("event", "maintenance.initialization_completed"), zap.Bool("result", out.Completed))
	if e != nil {
		l.Error("initialization failed", logging.SafeError(e)...)
		return 1
	}
	return 0
}
