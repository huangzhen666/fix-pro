package app

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/fixpro/server/internal/address"
	"github.com/fixpro/server/internal/admin"
	"github.com/fixpro/server/internal/authorization"
	"github.com/fixpro/server/internal/cart"
	"github.com/fixpro/server/internal/catalog"
	"github.com/fixpro/server/internal/customer"
	"github.com/fixpro/server/internal/dashboard"
	"github.com/fixpro/server/internal/fulfillment"
	"github.com/fixpro/server/internal/media"
	"github.com/fixpro/server/internal/order"
	"github.com/fixpro/server/internal/payment"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/config"
	"github.com/fixpro/server/internal/platform/httpx"
	"github.com/fixpro/server/internal/platform/logging"
	"github.com/fixpro/server/internal/platform/wechat"
	"github.com/fixpro/server/internal/workforce"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"time"
)

func New(c config.Config, db *sql.DB, log *zap.Logger) (http.Handler, error) {
	return NewWithContext(context.Background(), c, db, log)
}
func NewWithContext(parent context.Context, c config.Config, db *sql.DB, log *zap.Logger) (http.Handler, error) {
	if c.Payment.OrderTTL == 0 {
		c.Payment.OrderTTL = 15 * time.Minute
	}
	if err := c.Payment.Validate(c.Env, c.HTTPAddr); err != nil {
		return nil, err
	}
	if c.Logging.Level == "" {
		c.Logging = logging.Defaults()
	}
	var mobileCodec *customer.MobileCodec
	if c.MobileEncryptionKey != "" || c.MobileHashKey != "" {
		var err error
		mobileCodec, err = customer.NewMobileCodec(c.MobileEncryptionKey, c.MobileHashKey)
		if err != nil {
			return nil, err
		}
	}
	customerService := customer.New(db, wechat.New(c.WechatAppID, c.WechatSecret), mobileCodec, c.CustomerOrgID, c.WechatAppID, c.CustomerTTL)
	customerAPI := customer.NewHandler(customerService)
	mux := http.NewServeMux()
	cat := catalog.NewHandler(catalog.New(db))
	crt := cart.NewHandler(cart.New(db))
	var ms *media.Service
	var e error
	switch c.MediaDriver {
	case "local":
		if c.Env == "production" {
			return nil, fmt.Errorf("production local media driver is forbidden")
		}
		ms, e = media.New(db, c.MediaLocalRoot)
	case "oss":
		ms, e = media.NewOSS(parent, db, c.MediaOSS)
	default:
		return nil, fmt.Errorf("unsupported media driver %q", c.MediaDriver)
	}
	if e != nil {
		return nil, e
	}
	med := media.NewHandler(ms)
	orderService := order.New(db)
	orderService.SetPaymentTTL(c.Payment.OrderTTL)
	orderService.SetBookingLimit(c.BookingSlotLimit)
	ord := order.NewHandler(orderService)
	paymentService := payment.New(db, c.Payment, c.Env)
	pay := payment.NewHandler(paymentService)
	addr := address.NewHandler(address.New(db))
	fulService := fulfillment.New(db, ms)
	ful := fulfillment.NewHandler(fulService)
	runFulfillmentTimers := func() {
		for _, job := range []struct {
			name string
			fn   func(context.Context) error
		}{{"payment_reconcile", paymentService.Reconcile}, {"avatar_cleanup", ms.CollectAvatars}, {"auto_recall", fulService.AutoRecallUnstartedDue}, {"auto_acceptance", fulService.AutoAcceptDue}, {"evidence_retention", ms.CollectEvidence}} {
			if parent.Err() != nil {
				return
			}
			logging.RunJob(parent, log, c.Logging, job.name, job.fn)
		}
	}
	jobsDone := make(chan struct{})
	go func() {
		defer close(jobsDone)
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		runFulfillmentTimers()
		previous := db.Stats()
		for {
			select {
			case <-parent.Done():
				return
			case <-ticker.C:
				runFulfillmentTimers()
				current := db.Stats()
				ctx := logging.Context(parent, log, c.Logging, "")
				logging.Event(ctx, "database", "db.pool.snapshot", zap.Int("open", current.OpenConnections), zap.Int("inUse", current.InUse), zap.Int("idle", current.Idle), zap.Int64("waitCount", current.WaitCount), zap.Int64("waitDurationMs", current.WaitDuration.Milliseconds()), zap.Int64("waitCountDelta", current.WaitCount-previous.WaitCount), zap.Int64("waitDurationMsDelta", (current.WaitDuration-previous.WaitDuration).Milliseconds()))
				previous = current
			}
		}
	}()
	workerSessions := auth.NewWorkerSessionStore(db, c.WorkerDevTokenEnabled)
	workService := workforce.New(db)
	work := workforce.NewHandler(workService)
	work.SetWorkerSessionStore(workerSessions)
	workerAuth := workforce.NewAuthHandler(workService, workerSessions)
	authorizer := authorization.New(db)
	sessions := auth.NewSessionStore(db, c.AdminCookieSecure)
	adminAPI := admin.NewHandler(db, sessions, authorizer)
	mux.HandleFunc("GET /actuator/health", func(w http.ResponseWriter, r *http.Request) {
		if e := db.PingContext(r.Context()); e != nil {
			httpx.Failure(w, r, e)
			return
		}
		httpx.Success(w, r, map[string]string{"status": "UP"})
	})
	mux.HandleFunc("GET /api/v1/public/ping", func(w http.ResponseWriter, r *http.Request) {
		httpx.Success(w, r, map[string]string{"message": "pong"})
	})
	mux.HandleFunc("GET /api/v1/public/media/{id}", med.Public)
	mux.HandleFunc("GET /api/v1/catalog/services", cat.PublicList)
	mux.HandleFunc("GET /api/v1/catalog/services/{id}", cat.PublicDetail)
	mux.HandleFunc("GET /api/v1/catalog/categories", cat.PublicGroups)
	admin := func(h http.HandlerFunc) http.Handler {
		protected := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := auth.From(r.Context())
			if !ok {
				httpx.Failure(w, r, httpx.E("UNAUTHORIZED", "需要管理员登录", http.StatusUnauthorized))
				return
			}
			if p.SessionAuthenticated && p.MustChangePassword && r.URL.Path != "/api/v1/admin/auth/me" && r.URL.Path != "/api/v1/admin/auth/password" && r.URL.Path != "/api/v1/admin/auth/logout" {
				httpx.Failure(w, r, httpx.E("PASSWORD_CHANGE_REQUIRED", "首次登录请先修改密码", http.StatusLocked))
				return
			}
			if !p.LegacyBasic {
				code := adminPermission(r)
				allowed, err := authorizer.Check(r.Context(), authorization.Subject{UserID: p.AdminUserID, OrgID: p.OrgID, PlatformSuperAdmin: p.PlatformSuperAdmin}, code)
				if err != nil {
					httpx.Failure(w, r, err)
					return
				}
				if allowed && strings.HasPrefix(r.URL.Path, "/api/v1/admin/customers/") && strings.HasSuffix(r.URL.Path, "/orders") {
					allowed, err = authorizer.Check(r.Context(), authorization.Subject{UserID: p.AdminUserID, OrgID: p.OrgID, PlatformSuperAdmin: p.PlatformSuperAdmin}, "order.view")
					if err != nil {
						httpx.Failure(w, r, err)
						return
					}
				}
				if !allowed {
					httpx.Failure(w, r, httpx.E("FORBIDDEN", "没有执行该操作的权限", http.StatusForbidden))
					return
				}
			}
			h.ServeHTTP(w, r)
		})
		return auth.AdminSessionOrBasic(c.Env, sessions, c.AdminUsername, c.AdminPassword, c.AdminBasicCompat, protected)
	}
	// Authentication endpoints are intentionally outside the business permission boundary.
	mux.HandleFunc("POST /api/v1/admin/auth/login", adminAPI.Login)
	mux.Handle("POST /api/v1/admin/auth/logout", auth.AdminSessionOrBasic(c.Env, sessions, c.AdminUsername, c.AdminPassword, c.AdminBasicCompat, http.HandlerFunc(adminAPI.Logout)))
	mux.Handle("GET /api/v1/admin/auth/me", auth.AdminSessionOrBasic(c.Env, sessions, c.AdminUsername, c.AdminPassword, c.AdminBasicCompat, http.HandlerFunc(adminAPI.Me)))
	mux.Handle("POST /api/v1/admin/auth/password", auth.AdminSessionOrBasic(c.Env, sessions, c.AdminUsername, c.AdminPassword, false, http.HandlerFunc(adminAPI.ChangePassword)))
	mux.Handle("GET /api/v1/admin/permissions", admin(adminAPI.Permissions))
	mux.Handle("GET /api/v1/admin/roles", admin(adminAPI.Roles))
	mux.Handle("GET /api/v1/admin/roles/{id}", admin(adminAPI.RoleDetail))
	mux.Handle("POST /api/v1/admin/roles", admin(adminAPI.CreateRole))
	mux.Handle("PUT /api/v1/admin/roles/{id}", admin(adminAPI.UpdateRole))
	mux.Handle("DELETE /api/v1/admin/roles/{id}", admin(adminAPI.DeleteRole))
	mux.Handle("GET /api/v1/admin/users", admin(adminAPI.Users))
	mux.Handle("POST /api/v1/admin/users", admin(adminAPI.CreateUser))
	mux.Handle("PUT /api/v1/admin/users/{id}", admin(adminAPI.UpdateUser))
	mux.Handle("POST /api/v1/admin/users/{id}/status", admin(adminAPI.SetUserStatus))
	mux.Handle("POST /api/v1/admin/users/{id}/reset-password", admin(adminAPI.ResetPassword))
	mux.Handle("GET /api/v1/admin/users/{id}/permissions", admin(adminAPI.EffectivePermissions))
	mux.Handle("GET /api/v1/admin/audit-logs", admin(adminAPI.AuditLogs))
	mux.Handle("GET /api/v1/admin/dashboard", admin(dashboard.New(db).ServeHTTP))
	mux.Handle("POST /api/v1/admin/media/images", admin(med.UploadSKU))
	mux.Handle("POST /api/v1/admin/media/worker", admin(med.UploadWorker))
	mux.Handle("GET /api/v1/admin/media/{id}/content", admin(med.Protected))
	mux.Handle("DELETE /api/v1/admin/media/{id}", admin(med.Delete))
	mux.Handle("GET /api/v1/admin/catalog/categories", admin(cat.Categories))
	mux.Handle("POST /api/v1/admin/catalog/categories", admin(cat.CreateCategory))
	mux.Handle("PUT /api/v1/admin/catalog/categories/{id}", admin(cat.UpdateCategory))
	mux.Handle("POST /api/v1/admin/catalog/categories/{id}/status", admin(cat.CategoryStatus))
	mux.Handle("GET /api/v1/admin/catalog/skus", admin(cat.AdminList))
	mux.Handle("GET /api/v1/admin/catalog/skus/{id}", admin(cat.AdminDetail))
	mux.Handle("GET /api/v1/admin/catalog/skus/{id}/dispatch-settings", admin(cat.DispatchSettings))
	mux.Handle("PUT /api/v1/admin/catalog/skus/{id}/dispatch-settings", admin(cat.DispatchSettings))
	mux.Handle("POST /api/v1/admin/catalog/skus", admin(cat.Create))
	mux.Handle("PUT /api/v1/admin/catalog/skus/{id}", admin(cat.Update))
	mux.Handle("POST /api/v1/admin/catalog/skus/{id}/publish", admin(cat.Publish))
	mux.Handle("POST /api/v1/admin/catalog/skus/{id}/off-shelf", admin(cat.OffShelf))
	mux.Handle("GET /api/v1/admin/orders/{id}/support", admin(ful.OrderSupport))
	mux.Handle("POST /api/v1/admin/orders/{id}/support", admin(ful.OrderSupport))
	mux.Handle("GET /api/v1/admin/orders/{id}/payment", admin(pay.Overview))
	mux.Handle("POST /api/v1/admin/orders/{id}/refunds", admin(pay.Refund))
	mux.Handle("GET /api/v1/admin/orders", admin(ord.List))
	mux.Handle("GET /api/v1/admin/orders/{id}", admin(ord.Detail))
	mux.Handle("POST /api/v1/admin/orders/{id}/confirm", admin(ful.ConfirmOrder))
	mux.Handle("POST /api/v1/admin/orders/{id}/reject", admin(ful.RejectOrder))
	mux.Handle("GET /api/v1/admin/worker-trades", admin(work.Trades))
	mux.Handle("POST /api/v1/admin/worker-trades", admin(work.CreateTrade))
	mux.Handle("PUT /api/v1/admin/worker-trades/{id}", admin(work.UpdateTrade))
	mux.Handle("POST /api/v1/admin/worker-trades/{id}/status", admin(work.TradeStatus))
	mux.Handle("DELETE /api/v1/admin/worker-trades/{id}", admin(work.DeleteTrade))
	mux.Handle("GET /api/v1/admin/worker-skills", admin(work.Skills))
	mux.Handle("POST /api/v1/admin/worker-skills", admin(work.CreateSkill))
	mux.Handle("PUT /api/v1/admin/worker-skills/{id}", admin(work.UpdateSkill))
	mux.Handle("POST /api/v1/admin/worker-skills/{id}/status", admin(work.SkillStatus))
	mux.Handle("DELETE /api/v1/admin/worker-skills/{id}", admin(work.DeleteSkill))
	mux.Handle("GET /api/v1/admin/workers", admin(work.Workers))
	mux.Handle("POST /api/v1/admin/workers", admin(work.SaveWorker))
	mux.Handle("GET /api/v1/admin/workers/{id}", admin(work.Worker))
	mux.Handle("PUT /api/v1/admin/workers/{id}", admin(work.SaveWorker))
	mux.Handle("POST /api/v1/admin/workers/{id}/activate", admin(work.Activate))
	mux.Handle("POST /api/v1/admin/workers/{id}/disable", admin(work.Disable))
	mux.Handle("POST /api/v1/admin/workers/{id}/reset-password", admin(work.ResetPassword))
	mux.Handle("GET /api/v1/admin/workers/candidates", admin(work.Candidates))
	mux.Handle("GET /api/v1/admin/work-orders", admin(ful.WorkOrders))
	mux.Handle("GET /api/v1/admin/work-orders/{id}", admin(ful.AdminWorkOrderDetail))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/followup", admin(ful.ScheduleFollowup))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/assign", admin(ful.Assign))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/reassign", admin(ful.Reassign))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/recall", admin(ful.Recall))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/reschedule", admin(ful.Reschedule))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/completion-review", admin(ful.ReviewCompletion))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/internal-review", admin(ful.InternalReview))
	mux.Handle("POST /api/v1/admin/work-orders/{id}/customer-service-confirmation", admin(ful.CustomerServiceConfirmation))
	mux.Handle("GET /api/v1/admin/work-orders/{id}/timeline", admin(ful.WorkOrderTimeline))
	mux.HandleFunc("POST /api/v1/worker/auth/login", workerAuth.Login)
	workerAuthEndpoint := func(h http.HandlerFunc) http.Handler { return auth.WorkerSession(workerSessions, h) }
	mux.Handle("GET /api/v1/worker/auth/me", workerAuthEndpoint(workerAuth.Me))
	mux.Handle("POST /api/v1/worker/auth/logout", workerAuthEndpoint(workerAuth.Logout))
	mux.Handle("POST /api/v1/worker/auth/password", workerAuthEndpoint(workerAuth.ChangePassword))
	worker := func(h http.HandlerFunc) http.Handler {
		protected := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := auth.From(r.Context())
			if !ok || p.Role != "WORKER" {
				httpx.Failure(w, r, httpx.E("WORKER_SESSION_INVALID", "需要师傅登录", http.StatusUnauthorized))
				return
			}
			if p.MustChangePassword {
				httpx.Failure(w, r, httpx.E("WORKER_PASSWORD_CHANGE_REQUIRED", "首次登录请先修改密码", http.StatusLocked))
				return
			}
			h.ServeHTTP(w, r)
		})
		return auth.WorkerSession(workerSessions, protected)
	}
	mux.Handle("GET /api/v1/worker/work-orders", worker(ful.WorkerList))
	mux.Handle("GET /api/v1/worker/work-orders/{id}", worker(ful.WorkerWorkOrder))
	mux.Handle("GET /api/v1/worker/media/{id}/content", worker(med.Protected))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/{command}", worker(ful.WorkerCommand))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/reschedule", worker(ful.WorkerReschedule))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/return", worker(ful.WorkerReturn))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/media/images", worker(ful.UploadEvidence))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/evidence", worker(ful.BindEvidence))
	mux.Handle("PUT /api/v1/worker/work-orders/{id}/evidence/{evidenceId}", worker(ful.ReplaceEvidence))
	mux.Handle("DELETE /api/v1/worker/work-orders/{id}/evidence/{evidenceId}", worker(ful.DeleteEvidence))
	mux.Handle("GET /api/v1/worker/work-orders/overview", worker(ful.WorkerOverview))
	mux.Handle("POST /api/v1/worker/work-orders/{id}/submit-completion", worker(ful.SubmitCompletion))
	mux.Handle("GET /api/v1/admin/customers/overview", admin(customerAPI.Overview))
	mux.Handle("GET /api/v1/admin/customers", admin(customerAPI.Customers))
	mux.Handle("GET /api/v1/admin/customers/{id}", admin(customerAPI.AdminDetail))
	mux.Handle("GET /api/v1/admin/customers/{id}/orders", admin(customerAPI.AdminOrders))
	mux.Handle("GET /api/v1/admin/customers/{id}/avatar/content", admin(med.CustomerAvatar))
	mux.HandleFunc("POST /api/v1/mini/auth/phone/login", customerAPI.Login)
	customer := func(h http.HandlerFunc) http.Handler {
		return auth.Customer(customerService, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/v1/mini/orders") {
				p, _ := auth.From(r.Context())
				if err := paymentService.ExpireDue(r.Context(), p); err != nil {
					httpx.Failure(w, r, err)
					return
				}
			}
			rw := &customerResponse{ResponseWriter: w, status: 200}
			h(rw, r)
			path := r.URL.Path
			if rw.status >= 200 && rw.status < 300 && (strings.HasPrefix(path, "/api/v1/mini/orders") || strings.HasPrefix(path, "/api/v1/mini/work-orders") || strings.HasPrefix(path, "/api/v1/mini/addresses") || strings.HasPrefix(path, "/api/v1/mini/cart") || path == "/api/v1/mini/profile" || path == "/api/v1/mini/checkout/contact") && r.Header.Get("X-Customer-Interaction") == "1" && !strings.Contains(path, "/auth/") && !strings.Contains(path, "/media/") {
				p, _ := auth.From(r.Context())
				customerService.Touch(r.Context(), p)
			}
		}))
	}
	mux.Handle("POST /api/v1/mini/auth/session/verify", customer(customerAPI.Verify))
	mux.Handle("GET /api/v1/mini/auth/me", customer(customerAPI.Me))
	mux.Handle("GET /api/v1/mini/profile", customer(customerAPI.Profile))
	mux.Handle("PUT /api/v1/mini/profile", customer(customerAPI.Update))
	mux.Handle("GET /api/v1/mini/checkout/availability", customer(ord.Availability))
	mux.Handle("GET /api/v1/mini/checkout/contact", customer(customerAPI.Contact))
	mux.Handle("POST /api/v1/mini/media/avatar", customer(med.UploadAvatar))
	mux.Handle("POST /api/v1/mini/media/demand", customer(med.UploadDemand))
	mux.Handle("GET /api/v1/mini/media/{id}/content", customer(med.Protected))
	mux.Handle("DELETE /api/v1/mini/media/{id}", customer(med.Delete))
	mux.Handle("GET /api/v1/mini/cart", customer(crt.Get))
	mux.Handle("POST /api/v1/mini/cart/items", customer(crt.Add))
	mux.Handle("PATCH /api/v1/mini/cart/items/{id}", customer(crt.Quantity))
	mux.Handle("POST /api/v1/mini/cart/items/{id}/confirm", customer(crt.Confirm))
	mux.Handle("PUT /api/v1/mini/cart/items/{id}/demand", customer(crt.Demand))
	mux.Handle("DELETE /api/v1/mini/cart/items/{id}", customer(crt.Delete))
	mux.Handle("GET /api/v1/mini/orders/counts", customer(pay.Counts))
	mux.Handle("POST /api/v1/mini/orders/{id}/support", customer(ful.OrderSupport))
	mux.Handle("POST /api/v1/mini/orders/{id}/cancel", customer(pay.Cancel))
	mux.Handle("GET /api/v1/mini/orders/{id}/payment", customer(pay.Overview))
	mux.Handle("POST /api/v1/mini/orders/{id}/payment", customer(pay.Prepare))
	if c.Env == "local" && c.Payment.MockEnabled {
		mux.Handle("POST /api/v1/mini/orders/{id}/payment/mock", customer(pay.Mock))
	}
	mux.HandleFunc("POST /api/v1/internal/payment/{action}", pay.Internal)
	mux.Handle("POST /api/v1/mini/orders", customer(ord.Create))
	mux.Handle("GET /api/v1/mini/orders/{id}/demand", customer(ord.Demand))
	mux.Handle("PUT /api/v1/mini/orders/{id}/demand", customer(ord.Demand))
	mux.Handle("POST /api/v1/mini/orders/{id}/repeat", customer(ord.Repeat))
	mux.Handle("GET /api/v1/mini/addresses", customer(addr.List))
	mux.Handle("POST /api/v1/mini/addresses", customer(addr.Create))
	mux.Handle("PUT /api/v1/mini/addresses/{id}", customer(addr.Update))
	mux.Handle("POST /api/v1/mini/addresses/{id}/default", customer(addr.SetDefault))
	mux.Handle("DELETE /api/v1/mini/addresses/{id}", customer(addr.Delete))
	mux.Handle("GET /api/v1/mini/orders", customer(ful.CustomerOrders))
	mux.Handle("GET /api/v1/mini/orders/{id}", customer(ful.CustomerOrder))
	mux.Handle("GET /api/v1/mini/work-orders/{id}", customer(ful.CustomerWorkOrder))
	mux.Handle("POST /api/v1/mini/work-orders/{id}/acceptance", customer(ful.CustomerAcceptance))
	mux.Handle("POST /api/v1/mini/work-orders/{id}/rating", customer(ful.SubmitRating))
	mux.Handle("GET /api/v1/mini/work-orders/{id}/timeline", customer(ful.WorkOrderTimeline))
	return &runningApplication{Handler: httpx.MiddlewareConfig(log, c.Logging, c.CORSAllowedOrigins, mux), done: jobsDone}, nil
}

func adminPermission(r *http.Request) string {
	path := r.URL.Path
	switch {
	case path == "/api/v1/admin/dashboard":
		return "dashboard.view"
	case strings.HasPrefix(path, "/api/v1/admin/customers"):
		return "customer.view"
	case strings.HasPrefix(path, "/api/v1/admin/auth/"):
		return ""
	case path == "/api/v1/admin/permissions":
		return "admin.role.view"
	case strings.HasPrefix(path, "/api/v1/admin/roles"):
		if r.Method == http.MethodGet {
			return "admin.role.view"
		}
		if r.Method == http.MethodPost {
			return "admin.role.create"
		}
		if r.Method == http.MethodDelete {
			return "admin.role.delete"
		}
		return "admin.role.update"
	case strings.HasPrefix(path, "/api/v1/admin/users"):
		if strings.HasSuffix(path, "/reset-password") {
			return "admin.user.reset_password"
		}
		if strings.HasSuffix(path, "/status") {
			return "admin.user.disable"
		}
		if r.Method == http.MethodGet {
			return "admin.user.view"
		}
		if r.Method == http.MethodPost {
			return "admin.user.create"
		}
		if r.Method == http.MethodDelete {
			return "admin.user.disable"
		}
		return "admin.user.update"
	case strings.HasPrefix(path, "/api/v1/admin/catalog/categories"):
		if r.Method == http.MethodGet {
			return "catalog.category.view"
		}
		return "catalog.category.manage"
	case strings.HasPrefix(path, "/api/v1/admin/catalog/skus"):
		if strings.HasSuffix(path, "/publish") || strings.HasSuffix(path, "/off-shelf") {
			return "catalog.sku.publish"
		}
		if r.Method == http.MethodGet {
			return "catalog.sku.view"
		}
		if r.Method == http.MethodPost {
			return "catalog.sku.create"
		}
		return "catalog.sku.update"
	case strings.HasPrefix(path, "/api/v1/admin/orders"):
		if r.Method == http.MethodPost && strings.HasSuffix(path, "/support") {
			return "fulfillment.customer_service"
		}
		if strings.HasSuffix(path, "/refunds") {
			return "payment.refund"
		}
		if strings.HasSuffix(path, "/confirm") || strings.HasSuffix(path, "/reject") {
			return "order.confirm"
		}
		return "order.view"
	case strings.HasPrefix(path, "/api/v1/admin/work-orders"):
		switch {
		case strings.HasSuffix(path, "/followup"), strings.HasSuffix(path, "/assign"), strings.HasSuffix(path, "/reassign"), strings.HasSuffix(path, "/recall"):
			return "fulfillment.dispatch"
		case strings.HasSuffix(path, "/reschedule"):
			return "fulfillment.reschedule"
		case strings.HasSuffix(path, "/completion-review"):
			return "fulfillment.qa_review"
		case strings.HasSuffix(path, "/internal-review"):
			if r.URL.Query().Get("level") == "QA" {
				return "fulfillment.qa_review"
			}
			return "fulfillment.director_review"
		case strings.HasSuffix(path, "/customer-service-confirmation"):
			return "fulfillment.customer_service"
		default:
			return "fulfillment.view"
		}
	case strings.HasPrefix(path, "/api/v1/admin/workers"):
		if strings.HasSuffix(path, "/reset-password") {
			return "worker.reset_password"
		}
		if r.Method == http.MethodGet {
			return "worker.view"
		}
		return "worker.manage"
	case strings.HasPrefix(path, "/api/v1/admin/worker-trades"), strings.HasPrefix(path, "/api/v1/admin/worker-skills"):
		if r.Method == http.MethodGet {
			return "worker.skill.view"
		}
		return "worker.skill.manage"
	case strings.HasPrefix(path, "/api/v1/admin/media"):
		return "media.manage"
	case strings.HasPrefix(path, "/api/v1/admin/audit-logs"):
		return "audit.view"
	default:
		// New admin routes must be explicitly added to the permission matrix.
		return "__route_not_registered__"
	}
}

type customerResponse struct {
	http.ResponseWriter
	status int
}

func (w *customerResponse) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

type runningApplication struct {
	http.Handler
	done <-chan struct{}
}

func (a *runningApplication) Wait(ctx context.Context) error {
	select {
	case <-a.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
