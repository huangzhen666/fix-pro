package dashboard

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/httpx"
)

type Day struct {
	Date         string `json:"date"`
	Orders       int64  `json:"orders"`
	OrderAmount  int64  `json:"orderAmount"`
	PaidAmount   int64  `json:"paidAmount"`
	RefundAmount int64  `json:"refundAmount"`
	NewCustomers int64  `json:"newCustomers"`
}

type Overview struct {
	AsOf     time.Time        `json:"asOf"`
	Timezone string           `json:"timezone"`
	Today    Day              `json:"today"`
	Pending  map[string]int64 `json:"pending"`
	Trend    []Day            `json:"trend"`
}

type Service struct{ db *sql.DB }

func New(db *sql.DB) *Service { return &Service{db: db} }

// A single read snapshot keeps cards and daily rows consistent during payment updates.
func (s *Service) Overview(ctx context.Context, orgID int64, now time.Time) (Overview, error) {
	zone := time.FixedZone("Asia/Shanghai", 8*3600)
	local := now.In(zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, zone)
	start := today.AddDate(0, 0, -6)
	out := Overview{AsOf: now.UTC(), Timezone: "Asia/Shanghai", Pending: map[string]int64{}, Trend: []Day{}}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `WITH days AS (
	 SELECT ($2::timestamptz AT TIME ZONE 'Asia/Shanghai')::date + i AS day FROM generate_series(0,6) i
	), orders AS (
	 SELECT (created_at AT TIME ZONE 'Asia/Shanghai')::date AS day, count(*) orders, sum(total_amount) amount
	 FROM customer_order WHERE org_id=$1 AND created_at >= $2 AND created_at <= $3 GROUP BY 1
	), payments AS (
	 SELECT (paid_at AT TIME ZONE 'Asia/Shanghai')::date AS day, sum(amount) amount FROM payment_order
	 WHERE org_id=$1 AND channel='WECHAT' AND status='SUCCESS' AND paid_at >= $2 AND paid_at <= $3 GROUP BY 1
	), refunds AS (
	 SELECT (r.completed_at AT TIME ZONE 'Asia/Shanghai')::date AS day, sum(r.amount) amount
	 FROM payment_refund r JOIN payment_order p ON p.id=r.payment_id AND p.org_id=r.org_id
	 WHERE r.org_id=$1 AND p.channel='WECHAT' AND r.status='SUCCESS' AND r.completed_at >= $2 AND r.completed_at <= $3 GROUP BY 1
	), customers AS (
	 SELECT (created_at AT TIME ZONE 'Asia/Shanghai')::date AS day, count(*) amount FROM customer
	 WHERE org_id=$1 AND source_channel='WECHAT_MINI' AND created_at >= $2 AND created_at <= $3 GROUP BY 1
	)
	SELECT to_char(d.day,'YYYY-MM-DD'), COALESCE(o.orders,0),COALESCE(o.amount,0),COALESCE(p.amount,0),COALESCE(r.amount,0),COALESCE(c.amount,0)
	FROM days d LEFT JOIN orders o USING(day) LEFT JOIN payments p USING(day) LEFT JOIN refunds r USING(day) LEFT JOIN customers c USING(day) ORDER BY d.day`, orgID, start, now)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var day Day
		if err = rows.Scan(&day.Date, &day.Orders, &day.OrderAmount, &day.PaidAmount, &day.RefundAmount, &day.NewCustomers); err != nil {
			rows.Close()
			return out, err
		}
		out.Trend = append(out.Trend, day)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	out.Today = out.Trend[len(out.Trend)-1]
	rows, err = tx.QueryContext(ctx, `SELECT 'ORDER_PENDING_CONFIRMATION', count(*) FROM customer_order WHERE org_id=$1 AND status='PENDING_CONFIRMATION' AND created_at <= $2
 UNION ALL SELECT 'ORDER_READY',count(*) FROM customer_order o WHERE o.org_id=$1 AND o.status='PENDING_CONFIRMATION' AND o.created_at <= $2
 AND (NOT o.payment_required OR (o.paid_amount>=o.total_amount AND o.refunded_amount=0))
 AND NOT EXISTS(SELECT 1 FROM order_support_request sr WHERE sr.org_id=o.org_id AND sr.order_id=o.id AND sr.kind='CANCEL' AND sr.status='PENDING')
 AND NOT EXISTS(SELECT 1 FROM payment_order p JOIN payment_refund r ON r.payment_id=p.id AND r.org_id=p.org_id WHERE p.org_id=o.org_id AND p.order_id=o.id AND r.status IN ('PROCESSING','ABNORMAL'))
 UNION ALL SELECT 'ORDER_SUPPORT',count(DISTINCT order_id) FROM order_support_request WHERE org_id=$1 AND status='PENDING'
 UNION ALL SELECT 'REFUND_ISSUE',count(DISTINCT p.order_id) FROM payment_order p WHERE p.org_id=$1 AND (p.last_error='LATE_PAYMENT_REQUIRES_REFUND'
 OR EXISTS(SELECT 1 FROM payment_refund r WHERE r.org_id=p.org_id AND r.payment_id=p.id AND (r.status='ABNORMAL' OR (r.status='PROCESSING' AND (r.last_error IS NOT NULL OR r.created_at<=$2-INTERVAL '30 minutes')))))
 UNION ALL SELECT 'ACCEPT_SOON',count(*) FROM work_order WHERE org_id=$1 AND status='PENDING_ACCEPT'
 AND ((appointment_at AT TIME ZONE 'Asia/Shanghai')::date + NULLIF(appointment_slot,'')::time) AT TIME ZONE 'Asia/Shanghai' <= $2 + INTERVAL '30 minutes'
 UNION ALL SELECT 'EXPIRED_VISIT',count(*) FROM work_order WHERE org_id=$1 AND status='PENDING_DISPATCH'
 AND ((appointment_at AT TIME ZONE 'Asia/Shanghai')::date + NULLIF(appointment_slot,'')::time + INTERVAL '2 hours') AT TIME ZONE 'Asia/Shanghai' <= $2
	UNION ALL SELECT status,count(*) FROM work_order WHERE org_id=$1 AND created_at <= $2
	AND status IN ('PENDING_DISPATCH','PENDING_ACCEPT','IN_SERVICE','WAITING_QA_AUDIT','WAITING_DIRECTOR_AUDIT','WAITING_ACCEPTANCE','WAITING_CUSTOMER_SERVICE_CONFIRMATION','SECOND_VISIT_PENDING','REWORK_REQUIRED','WAITING_COMPLETION_REVIEW') GROUP BY status`, orgID, now)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var status string
		var count int64
		if err = rows.Scan(&status, &count); err != nil {
			rows.Close()
			return out, err
		}
		out.Pending[status] = count
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.From(r.Context())
	if !ok || p.Role != "ADMIN" || p.OrgID <= 0 {
		httpx.Failure(w, r, httpx.E("UNAUTHORIZED", "需要管理员登录", http.StatusUnauthorized))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	out, err := s.Overview(ctx, p.OrgID, time.Now())
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	httpx.Success(w, r, out)
}
