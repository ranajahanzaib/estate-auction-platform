# Load testing

The Go load runner targets a demo estate only. Set LOAD_URL, LOAD_ESTATE, LOAD_LOT, LOAD_COOKIE and LOAD_ORIGIN, then run `go run ./loadtest` from services. The cookie must belong to a registered demo bidder. The runner opens 500 sockets and sends 50 concurrent bids. Use a disposable environment because bids are binding records.

## Local measurements

On the local macOS arm64 development host with PostgreSQL 18.7, the first run opened 468 of 500 sockets in 102 ms. The bid burst recorded 2 accepted and 48 rejected requests, with p50 15.6 ms and p95 27.0 ms. A second run opened 500 sockets in 41 ms. Its bids were all rejected, with p50 3.2 ms and p95 3.5 ms, after the first burst and deadline expiry.

These runs shared one bidder identity and did not measure 500 independent bidders or multiple active estates. Rate limiting and stale maximums affect the acceptance count. The runner closes sockets immediately after the burst, so sustained connection behavior and reconnection storms remain unverified. CPU and memory utilization were not recorded.
