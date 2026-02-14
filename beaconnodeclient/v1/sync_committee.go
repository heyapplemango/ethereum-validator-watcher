package v1

type SyncCommittee struct {
	Validators []string `json:"validators"`
}

type SyncCommitteeReward struct {
	ValidatorIndex string `json:"validator_index"`
	Reward         string `json:"reward"`
}

type SyncCommitteeRewards = []SyncCommitteeReward
