# Self-hosting

Generate credentials with `sh scripts/init-local.sh` and use Docker Compose as described in the README. Configure TLS with the tls profile and a public hostname. Set strong secrets, disable demo mode, provision SMTP and Stripe, and restrict database and storage access. Back up PostgreSQL and object storage before upgrades. Run migrations before starting new services. Restore into a new database to verify backups.
