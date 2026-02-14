package key

type ValidatorIndexMap map[uint64]ValidatorData

type ValidatorData struct {
	NodeID   string
	PubKey   string
	Status   string
	Provider string
}

type Summary struct {
	Total              int
	ActiveOngoing      int
	ActiveExited       int
	ActiveSlashed      int
	ActiveExiting      int
	NotUsed            int
	ExitedUnslashed    int
	ExitedSlashed      int
	PendingInitialized int
	PendingQueued      int
	WithdrawalPossible int
	WithdrawalDone     int
}

type SummaryMap map[string]Summary

type keyJob struct {
	nodeID string
	batch  []string
}

type keyResult struct {
	nodeID       string
	activeKey    map[string]string
	nonActiveKey map[string]string
	err          error
}
