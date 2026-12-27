# WebSocket protocol

Connect to `/socket/{estateId}` through the web server with a valid session. Sale registration or operator membership is required. The server sends `connection.resynced` with a sequence and server time, then committed outbox events with `seq`, `kind` and `payload`. Sequence values are global and may have gaps between estates. Fetch the estate snapshot after reconnecting. Heartbeat failure closes the connection.
