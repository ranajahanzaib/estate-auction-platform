package main

import (
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

func roleFor(r *http.Request, estate string, roles []string) bool {
	var ok bool
	db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM estates e JOIN organization_members m ON m.organization_id=e.organization_id WHERE e.id=$1 AND m.user_id=$2 AND m.role=ANY($3))`, estate, uid(r), roles).Scan(&ok)
	return ok
}
func catalogAccess(r *http.Request, estate string) bool {
	return roleFor(r, estate, []string{"admin", "operator", "cataloger"})
}
func instanceAdmin(r *http.Request) bool {
	var ok bool
	db.QueryRow(r.Context(), "SELECT instance_admin AND NOT suspended FROM users WHERE id=$1", uid(r)).Scan(&ok)
	return ok
}
func access(r chi.Router) {
	r.Get("/admin/organizations", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(o)),'[]') FROM organizations o`)
	})
	r.Post("/admin/organizations", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		var in struct{ Name string }
		if !decode(w, r, &in) {
			return
		}
		if in.Name == "" || len(in.Name) > 200 {
			fail(w, 400)
			return
		}
		_, e := db.Exec(r.Context(), "INSERT INTO organizations(name) VALUES($1)", in.Name)
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Get("/admin/users", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x)),'[]') FROM (SELECT id,email,suspended,verified,instance_admin FROM users)x`)
	})
	r.Get("/admin/audit-log", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		query(w, r, `SELECT coalesce(jsonb_agg(to_jsonb(x)),'[]') FROM (SELECT * FROM audit_logs ORDER BY id DESC LIMIT 500)x`)
	})
	r.Get("/admin/health", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		respond(w, map[string]bool{"database": db.Ping(r.Context()) == nil, "stripe_configured": osEnv("STRIPE_SECRET_KEY"), "smtp_configured": osEnv("SMTP_ADDR")})
	})
	r.Post("/admin/suspend", func(w http.ResponseWriter, r *http.Request) {
		if !instanceAdmin(r) {
			fail(w, 403)
			return
		}
		var in struct {
			User      string
			Suspended bool
		}
		if !decode(w, r, &in) {
			return
		}
		if in.User == uid(r) {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		_, e = tx.Exec(r.Context(), "UPDATE users SET suspended=$1 WHERE id=$2", in.Suspended, in.User)
		if e == nil && in.Suspended {
			_, e = tx.Exec(r.Context(), "DELETE FROM sessions WHERE user_id=$1", in.User)
		}
		if e == nil {
			_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(user_id,action) VALUES($1,$2)", uid(r), "user suspension changed: "+in.User)
		}
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/estates/{id}/team", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !roleFor(r, id, []string{"admin"}) {
			fail(w, 403)
			return
		}
		var in struct{ Email, Role string }
		if !decode(w, r, &in) {
			return
		}
		switch in.Role {
		case "operator", "cataloger", "attendant", "owner":
		default:
			fail(w, 400)
			return
		}
		tag, e := db.Exec(r.Context(), `INSERT INTO organization_members(organization_id,user_id,role) SELECT e.organization_id,u.id,$3 FROM estates e CROSS JOIN users u WHERE e.id=$1 AND u.email=$2 AND u.verified ON CONFLICT(organization_id,user_id) DO UPDATE SET role=EXCLUDED.role WHERE organization_members.role<>'admin'`, id, in.Email, in.Role)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		respond(w, true)
	})
}

func osEnv(k string) bool { return os.Getenv(k) != "" }
