package catalog

import (
	"database/sql"
	"net/http"
	"sort"
	"strconv"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
)

type dispatchSkill struct {
	ID        string `json:"id"`
	Mandatory bool   `json:"mandatory"`
}
type dispatchOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type dispatchSettings struct {
	Options   []dispatchOption `json:"options,omitempty"`
	SlotLimit int              `json:"slotLimit"`
	Skills    []dispatchSkill  `json:"skills"`
}

func (h *Handler) DispatchSettings(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	skuID, err := id(r.PathValue("id"))
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	ctx := r.Context()
	tx, err := database.BeginTx(ctx, h.s.db)
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	defer tx.Rollback()
	out := dispatchSettings{Skills: []dispatchSkill{}}
	suffix := " FOR SHARE"
	if r.Method == http.MethodPut {
		suffix = " FOR UPDATE"
	}
	err = tx.QueryRowContext(ctx, `SELECT online_slot_limit FROM service_sku WHERE org_id=$1 AND id=$2`+suffix, p.OrgID, skuID).Scan(&out.SlotLimit)
	if err == sql.ErrNoRows {
		err = httpx.E("SKU_NOT_FOUND", "服务不存在", 404)
	}
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	if r.Method == http.MethodPut {
		if err = httpx.DecodeJSON(w, r, &out); err != nil {
			httpx.Failure(w, r, err)
			return
		}
		if err = saveDispatchSettings(r, tx, p.OrgID, skuID, out); err != nil {
			httpx.Failure(w, r, err)
			return
		}
	} else {
		rows, err := tx.QueryContext(ctx, `SELECT skill_id::text,mandatory FROM service_sku_skill_requirement WHERE org_id=$1 AND sku_id=$2 ORDER BY skill_id`, p.OrgID, skuID)
		if err != nil {
			httpx.Failure(w, r, err)
			return
		}
		for rows.Next() {
			var x dispatchSkill
			if err = rows.Scan(&x.ID, &x.Mandatory); err != nil {
				rows.Close()
				httpx.Failure(w, r, err)
				return
			}
			out.Skills = append(out.Skills, x)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			httpx.Failure(w, r, err)
			return
		}
	}
	out.Options = nil
	if r.Method == http.MethodGet {
		rows, e := tx.QueryContext(ctx, `SELECT id::text,name FROM worker_skill WHERE org_id=$1 AND status='ACTIVE' ORDER BY sort_order,id`, p.OrgID)
		if e != nil {
			httpx.Failure(w, r, e)
			return
		}
		for rows.Next() {
			var option dispatchOption
			if e = rows.Scan(&option.ID, &option.Name); e != nil {
				rows.Close()
				httpx.Failure(w, r, e)
				return
			}
			out.Options = append(out.Options, option)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			httpx.Failure(w, r, e)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		httpx.Failure(w, r, err)
		return
	}
	httpx.Success(w, r, out)
}

func saveDispatchSettings(r *http.Request, tx *sql.Tx, org, sku int64, in dispatchSettings) error {
	if in.SlotLimit < 0 || in.SlotLimit > 999 || len(in.Skills) > 100 {
		return httpx.E("VALIDATION_ERROR", "每时段接单上限须为0至999", 400)
	}
	ids := make([]int64, 0, len(in.Skills))
	values := map[int64]bool{}
	for _, entry := range in.Skills {
		skillID, err := strconv.ParseInt(entry.ID, 10, 64)
		if err != nil || skillID < 1 {
			return httpx.E("VALIDATION_ERROR", "请选择有效技能", 400)
		}
		if _, ok := values[skillID]; ok {
			return httpx.E("VALIDATION_ERROR", "技能选项重复", 400)
		}
		values[skillID] = entry.Mandatory
		ids = append(ids, skillID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	ctx := r.Context()
	for _, skillID := range ids {
		var status string
		err := tx.QueryRowContext(ctx, `SELECT status FROM worker_skill WHERE org_id=$1 AND id=$2 FOR SHARE`, org, skillID).Scan(&status)
		if err == sql.ErrNoRows || (err == nil && status != "ACTIVE") {
			return httpx.E("VALIDATION_ERROR", "请选择已启用的技能", 400)
		}
		if err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE service_sku SET online_slot_limit=$1 WHERE org_id=$2 AND id=$3`, in.SlotLimit, org, sku); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM service_sku_skill_requirement WHERE org_id=$1 AND sku_id=$2`, org, sku); err != nil {
		return err
	}
	for _, skillID := range ids {
		if _, err := tx.ExecContext(ctx, `INSERT INTO service_sku_skill_requirement(org_id,sku_id,skill_id,mandatory) VALUES($1,$2,$3,$4)`, org, sku, skillID, values[skillID]); err != nil {
			return err
		}
	}
	return nil
}
