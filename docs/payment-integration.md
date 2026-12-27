# Payments

Set `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET` and `WEB_ORIGIN` in the API environment. Configure Stripe to deliver checkout session completion, asynchronous payment success, payment intent success, capturable updates, cancellation, and refund events to `/webhooks/stripe`.

The API validates webhook signatures, timestamps, invoice amounts and currency. Event IDs and provider payment references provide replay protection. Checkout can use automatic capture or a manual authorization. A manual authorization remains separate from a paid invoice until the capture webhook arrives. Authorization validity depends on Stripe and the payment method.

Operators can request refunds from the invoice ledger. Refund status is updated from verified webhooks. Processing fees are retrieved by the worker when available. Net proceeds are withheld when fees are unknown, refunds require allocation, or invoices remain unpaid.

Demo payments require both `DEMO_MODE=true` and a demo estate. Never expose demo credentials publicly. Live Stripe integration requires external account verification and testing.
