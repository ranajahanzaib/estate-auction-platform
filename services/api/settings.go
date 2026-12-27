package main

import (
	"lotnight/internal/notify"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

func settings(r chi.Router) {
	r.Post("/estates/{id}/settings", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			Title, Description, Address, City, Timezone, Terms                string
			CoverImage, ContactEmail, PickupInstructions                      string
			PublicAddress, ApprovalRequired                                   bool
			PremiumBps, TaxBps, DurationSeconds, SoftWindow, ExtensionSeconds int
			CommissionBps                                                     int
			AuctionMode                                                       string
			ConcurrentLots, StaggerSeconds, PaymentDeadlineHours              int
			StartsAt, PreviewAt                                               *time.Time
		}
		if !decode(w, r, &in) {
			return
		}
		if in.CoverImage != "" && (!strings.HasPrefix(in.CoverImage, "/api/media/") || strings.Contains(in.CoverImage, "..")) {
			fail(w, 400)
			return
		}
		if in.PaymentDeadlineHours == 0 {
			in.PaymentDeadlineHours = 48
		}
		if in.PaymentDeadlineHours < 1 || in.PaymentDeadlineHours > 720 {
			fail(w, 400)
			return
		}
		if in.AuctionMode == "" {
			in.AuctionMode = "sequential"
		}
		if in.ConcurrentLots == 0 {
			in.ConcurrentLots = 1
		}
		if in.StaggerSeconds == 0 {
			in.StaggerSeconds = 10
		}
		if (in.AuctionMode != "sequential" && in.AuctionMode != "concurrent" && in.AuctionMode != "staggered" && in.AuctionMode != "preview" && in.AuctionMode != "manual") || in.ConcurrentLots < 1 || in.ConcurrentLots > 100 || in.StaggerSeconds < 1 || in.StaggerSeconds > 90 || in.CommissionBps < 0 || in.CommissionBps > 10000 || in.Title == "" || in.PremiumBps < 0 || in.PremiumBps > 10000 || in.TaxBps < 0 || in.TaxBps > 10000 || in.DurationSeconds < 60 || in.DurationSeconds > 90 || in.SoftWindow < 1 || in.SoftWindow > 60 || in.ExtensionSeconds < 1 || in.ExtensionSeconds > 120 {
			fail(w, 400)
			return
		}
		if _, e := time.LoadLocation(in.Timezone); e != nil {
			fail(w, 400)
			return
		}
		tx, e := db.Begin(r.Context())
		if e != nil {
			fail(w, 500)
			return
		}
		defer tx.Rollback(r.Context())
		if in.CoverImage != "" {
			var valid bool
			if tx.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM media WHERE estate_id=$1 AND '/api/media/'||id::text=$2)", id, in.CoverImage).Scan(&valid) != nil || !valid {
				fail(w, 400)
				return
			}
		}
		var oldTerms string
		var changed bool
		if tx.QueryRow(r.Context(), "SELECT terms,starts_at IS DISTINCT FROM $2::timestamptz FROM estates WHERE id=$1 FOR UPDATE", id, in.StartsAt).Scan(&oldTerms, &changed) != nil {
			fail(w, 404)
			return
		}
		var registered bool
		if tx.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM bidder_registrations WHERE estate_id=$1)", id).Scan(&registered) != nil {
			fail(w, 500)
			return
		}
		if registered && oldTerms != in.Terms {
			fail(w, 409)
			return
		}
		tag, e := tx.Exec(r.Context(), `UPDATE estates SET title=$2,description=$3,address=$4,city=$5,timezone=$6,terms=$7,public_address=$8,premium_bps=$9,tax_bps=$10,duration_seconds=$11,soft_window=$12,extension_seconds=$13,starts_at=$14,approval_required=$15,commission_bps=$16,auction_mode=$17,concurrent_lots=$18,stagger_seconds=$19,payment_deadline_hours=$20,cover_image=$21,contact_email=$22,pickup_instructions=$23,preview_at=$24 WHERE id=$1 AND state NOT IN ('Live','Settlement','Pickup','Disposition','Archived')`, id, in.Title, in.Description, in.Address, in.City, in.Timezone, in.Terms, in.PublicAddress, in.PremiumBps, in.TaxBps, in.DurationSeconds, in.SoftWindow, in.ExtensionSeconds, in.StartsAt, in.ApprovalRequired, in.CommissionBps, in.AuctionMode, in.ConcurrentLots, in.StaggerSeconds, in.PaymentDeadlineHours, in.CoverImage, in.ContactEmail, in.PickupInstructions, in.PreviewAt)
		if e != nil || tag.RowsAffected() != 1 {
			fail(w, 409)
			return
		}
		if changed {
			rows, err := tx.Query(r.Context(), "SELECT user_id::text FROM bidder_registrations WHERE estate_id=$1", id)
			if err != nil {
				fail(w, 500)
				return
			}
			var users []string
			for rows.Next() {
				var u string
				if rows.Scan(&u) != nil {
					rows.Close()
					fail(w, 500)
					return
				}
				users = append(users, u)
			}
			rows.Close()
			if rows.Err() != nil {
				fail(w, 500)
				return
			}
			event := token()
			for _, u := range users {
				if notify.Add(r.Context(), tx, u, "schedule change", "The auction schedule has changed. Check the sale for the updated time.", "schedule:"+event+":"+u) != nil {
					fail(w, 500)
					return
				}
			}
		}
		_, e = tx.Exec(r.Context(), "INSERT INTO audit_logs(estate_id,user_id,action) VALUES($1,$2,'estate settings updated')", id, uid(r))
		if e != nil || tx.Commit(r.Context()) != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
	r.Post("/estates/{id}/windows", func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !operator(r, id) {
			fail(w, 403)
			return
		}
		var in struct {
			StartsAt                                   time.Time
			Capacity, HeavyCapacity, RescheduleMinutes int
			LoadingAssistance                          bool
			Instructions, VehicleRestrictions          string
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Capacity < 1 || in.HeavyCapacity < 0 || in.HeavyCapacity > in.Capacity || in.RescheduleMinutes < 0 || !in.StartsAt.After(time.Now()) {
			fail(w, 400)
			return
		}
		_, e := db.Exec(r.Context(), "INSERT INTO pickup_windows(estate_id,starts_at,capacity,heavy_capacity,loading_assistance,instructions,vehicle_restrictions,reschedule_minutes) VALUES($1,$2,$3,$4,$5,$6,$7,$8)", id, in.StartsAt, in.Capacity, in.HeavyCapacity, in.LoadingAssistance, in.Instructions, in.VehicleRestrictions, in.RescheduleMinutes)
		if e != nil {
			fail(w, 500)
			return
		}
		respond(w, true)
	})
}
