package key

const NotUsed = "not_used"
const ActiveOngoing = "active_ongoing"
const ActiveExited = "active_exited"
const ActiveSlashed = "active_slashed"
const ExitedUnslashed = "exited_unslashed"
const ExitedSlashed = "exited_slashed"
const PendingInitialized = "pending_initialized"
const PendingQueued = "pending_queued"
const WithdrawalPossible = "withdrawal_possible"
const WithdrawalDone = "withdrawal_done"
const ActiveExiting = "active_exiting"

const batchSize = 100
const rateLimit = 4
const maxRetries = 4
