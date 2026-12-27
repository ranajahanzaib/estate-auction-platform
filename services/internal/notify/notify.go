package notify

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Add records the in-app notification and queues an email once, in the caller's transaction.
func Add(ctx context.Context, tx pgx.Tx, user, kind, body, key string) error {
	tag, e := tx.Exec(ctx, "INSERT INTO notifications(user_id,kind,body,dedupe_key) VALUES($1,$2,$3,$4) ON CONFLICT(dedupe_key) DO NOTHING", user, kind, body, key)
	if e != nil || tag.RowsAffected() == 0 {
		return e
	}
	_, e = tx.Exec(ctx, `INSERT INTO email_jobs(recipient,subject,body) SELECT u.email,$2,$3 FROM users u LEFT JOIN notification_preferences p ON p.user_id=u.id WHERE u.id=$1 AND coalesce(p.email_enabled,true)`, user, "LotNight "+kind, body)
	return e
}
