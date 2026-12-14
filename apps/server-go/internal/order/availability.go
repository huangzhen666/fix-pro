package order

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/fixpro/server/internal/platform/appointment"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/httpx"
)

const fullBookingSlots = `
 WITH bookings AS (
  SELECT id,appointment_slot FROM customer_order WHERE org_id=$1
  AND appointment_at >= $2 AND appointment_at < $2 + INTERVAL '1 day'
  AND status NOT IN ('CANCELLED','COMPLETED')
  AND (NOT payment_required OR paid_amount>0 OR payment_expires_at>now()
   OR EXISTS(SELECT 1 FROM payment_order p WHERE p.org_id=customer_order.org_id AND p.order_id=customer_order.id AND p.channel='WECHAT' AND p.status='PENDING'))
 )
 SELECT appointment_slot FROM bookings GROUP BY appointment_slot HAVING $3>0 AND COUNT(*) >= $3
 UNION
 SELECT b.appointment_slot FROM bookings b
 JOIN order_item i ON i.org_id=$1 AND i.order_id=b.id
 JOIN service_sku sku ON sku.org_id=i.org_id AND sku.id=i.sku_id
 WHERE sku.id=ANY($4::bigint[]) AND sku.online_slot_limit>0
 GROUP BY b.appointment_slot,sku.id,sku.online_slot_limit HAVING COUNT(DISTINCT b.id)>=sku.online_slot_limit`

type bookingReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s *Service) fullSlots(ctx context.Context, q bookingReader, org int64, day time.Time, skus []int64) ([]string, error) {
	rows, err := q.QueryContext(ctx, fullBookingSlots, org, day, s.bookingLimit, skus)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	full := []string{}
	for rows.Next() {
		var slot string
		if err = rows.Scan(&slot); err != nil {
			return nil, err
		}
		full = append(full, slot)
	}
	return full, rows.Err()
}

// Count unpaid holds for the duration of the payment window. Locking the slot
// serializes checks across customers as well as across different service SKUs.
func (s *Service) checkBookingCapacity(ctx context.Context, tx *sql.Tx, org int64, day time.Time, slot string, skus []int64) error {
	key := fmt.Sprintf("online-booking:%d:%s:%s", org, day.Format("2006-01-02"), slot)
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, key); err != nil {
		return err
	}
	full, err := s.fullSlots(ctx, tx, org, day, skus)
	if err != nil {
		return err
	}
	for _, value := range full {
		if value == slot {
			return httpx.E("BOOKING_SLOT_FULL", "这个时段已约满，请换一个期望上门时间", http.StatusConflict)
		}
	}
	return nil
}

func (h *Handler) Availability(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	day, err := time.ParseInLocation("2006-01-02", r.URL.Query().Get("date"), appointment.Location)
	if err != nil {
		httpx.Failure(w, r, httpx.E("VALIDATION_ERROR", "请选择有效的预约日期", 400))
		return
	}
	skus := []int64{}
	if selected := r.URL.Query().Get("skus"); selected != "" {
		for _, value := range strings.Split(selected, ",") {
			sku, err := strconv.ParseInt(value, 10, 64)
			if err != nil || sku <= 0 || len(skus) >= 100 {
				httpx.Failure(w, r, httpx.E("VALIDATION_ERROR", "服务选择无效", 400))
				return
			}
			skus = append(skus, sku)
		}
	}
	full, err := h.s.fullSlots(r.Context(), h.s.db, p.OrgID, day, skus)
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	httpx.Success(w, r, map[string]any{"fullSlots": full})
}
