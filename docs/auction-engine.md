# Auction engine

Bids lock the lot row before checking eligibility and the database clock. Private maximum bids are ordered by amount descending, then submission time and user ID. The displayed price is the opening bid or the second maximum plus the increment, capped at the leading maximum. A qualifying bid in the soft-close window resets the deadline to the extension interval. Accepted requests and outbox events commit together. Request keys can be replayed with the same lot and amount. The engine resolves expired lots on restart and advances the next lot. Pausing records remaining time.

## Progression modes

Sequential mode opens one lot at a time. Concurrent mode fills the configured number of open slots. Staggered mode adds the configured interval to initial deadlines across open slots. Manual mode waits for an operator to open each next lot. Preview mode prevents starting or scheduling. Scheduled sales start when the database clock reaches the configured start time. Soft closes can change the published closing order.
