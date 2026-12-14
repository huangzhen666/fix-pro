package fulfillment

import (
	"context"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/httpx"
	"net/http"
)

type WorkerCount struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value int64  `json:"value"`
}
type WorkerOverview struct {
	Summary []WorkerCount      `json:"summary"`
	Todos   []WorkOrderSummary `json:"todos"`
}

func (s *Service) WorkerOverview(ctx context.Context, p auth.Principal) (WorkerOverview, error) {
	out := WorkerOverview{Summary: []WorkerCount{{Key: "PENDING_ACCEPT", Label: "待接单"}, {Key: "arrival", Label: "待上门"}, {Key: "IN_SERVICE", Label: "服务中"}, {Key: "review", Label: "待审核/验收"}, {Key: "followup", Label: "待跟进"}}, Todos: []WorkOrderSummary{}}
	if p.Role != "WORKER" {
		return out, httpx.E("FORBIDDEN", "无权查看师傅待办", 403)
	}
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER(WHERE status='PENDING_ACCEPT'),COUNT(*) FILTER(WHERE status IN ('PENDING_ARRIVAL','ARRIVED')),COUNT(*) FILTER(WHERE status='IN_SERVICE'),COUNT(*) FILTER(WHERE status IN ('WAITING_COMPLETION_REVIEW','WAITING_QA_AUDIT','WAITING_DIRECTOR_AUDIT','WAITING_CUSTOMER_SERVICE_CONFIRMATION','WAITING_ACCEPTANCE')),COUNT(*) FILTER(WHERE status IN ('REWORK_REQUIRED','SECOND_VISIT_PENDING')) FROM work_order WHERE org_id=$1 AND assignee_id=$2`, p.OrgID, p.SubjectID).Scan(&out.Summary[0].Value, &out.Summary[1].Value, &out.Summary[2].Value, &out.Summary[3].Value, &out.Summary[4].Value)
	if err != nil {
		return out, err
	}
	page, err := s.WorkOrders(ctx, p.OrgID, "active", p.SubjectID, "", "", 1, 6)
	if err != nil {
		return out, err
	}
	out.Todos = page.Items
	return out, nil
}
func (h *Handler) WorkerOverview(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	out, err := h.service.WorkerOverview(r.Context(), p)
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	httpx.Success(w, r, out)
}
