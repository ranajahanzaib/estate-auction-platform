# Architecture

The Next.js frontend calls the Go API through same-origin rewrites. The API uses pgx connection pooling and Chi routing. The engine closes expired lots and advances auctions according to the configured progression mode. The worker creates consolidated invoices after settlement and delivers queued account email. PostgreSQL stores all authoritative state. S3-compatible storage holds re-encoded images when configured.
