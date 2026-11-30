package store

import (
	"context"
	"encoding/json"
)

func (s *Store) RecordAudit(ctx context.Context, actorID int64, action, target string, detail map[string]any, ip string) {
	raw, _ := json.Marshal(detail)
	_, _ = s.DB.Exec(ctx, `INSERT INTO audit_logs (actor_id, action, target, detail, ip)
		VALUES ($1,$2,$3,$4::jsonb,NULLIF($5,'')::inet)`, actorID, action, target, string(raw), ip)
}
