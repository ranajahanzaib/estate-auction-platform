package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func deliver(ctx context.Context, db *pgxpool.Pool) {
	if os.Getenv("SMTP_ADDR") == "" {
		return
	}
	tx, e := db.Begin(ctx)
	if e != nil {
		return
	}
	defer tx.Rollback(ctx)
	var id, to, subject, body string
	e = tx.QueryRow(ctx, `SELECT id::text,recipient,subject,body FROM email_jobs WHERE delivered_at IS NULL AND next_attempt<=now() ORDER BY next_attempt LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &to, &subject, &body)
	if e != nil {
		return
	}
	e = sendMail(to, subject, body)
	if e != nil {
		log.Print("email delivery failed")
		_, e = tx.Exec(ctx, "UPDATE email_jobs SET attempts=attempts+1,next_attempt=now()+interval '5 minutes' WHERE id=$1", id)
	} else {
		_, e = tx.Exec(ctx, "UPDATE email_jobs SET delivered_at=now(),body='' WHERE id=$1", id)
	}
	if e == nil {
		tx.Commit(ctx)
	}
}
func sendMail(to, subject, body string) error {
	addr := os.Getenv("SMTP_ADDR")
	host, _, e := net.SplitHostPort(addr)
	if e != nil {
		return e
	}
	conn, e := net.DialTimeout("tcp", addr, 10*time.Second)
	if e != nil {
		return e
	}
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	c, e := smtp.NewClient(conn, host)
	if e != nil {
		conn.Close()
		return e
	}
	defer c.Close()
	if ok, _ := c.Extension("STARTTLS"); ok {
		if e = c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); e != nil {
			return e
		}
	} else if os.Getenv("SMTP_ALLOW_PLAINTEXT") != "true" {
		return fmt.Errorf("SMTP requires TLS")
	}
	if u := os.Getenv("SMTP_USER"); u != "" {
		if e = c.Auth(smtp.PlainAuth("", u, os.Getenv("SMTP_PASSWORD"), host)); e != nil {
			return e
		}
	}
	from := os.Getenv("SMTP_FROM")
	if from == "" || strings.ContainsAny(to+from, "\r\n") {
		return fmt.Errorf("invalid address")
	}
	if e = c.Mail(from); e != nil {
		return e
	}
	if e = c.Rcpt(to); e != nil {
		return e
	}
	w, e := c.Data()
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", from, to, subject, body)
	if e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	return c.Quit()
}
