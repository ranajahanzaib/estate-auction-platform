# Security

Sessions use random tokens stored as hashes and HTTP-only SameSite cookies. Privileged endpoints check organization membership. Bid writes serialize on the lot row. Webhooks verify signatures and deduplicate events. Images are decoded and re-encoded to remove metadata. Enable secure cookies and TLS in production. Rate limiting is process-local. Review distributed limits, audit coverage, session handling, data retention and payment reconciliation before public deployment.
