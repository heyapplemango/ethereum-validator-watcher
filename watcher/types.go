package watcher

import (
	"time"
)

type EpochDuty struct {
	EpochDateTime             time.Time
	Epoch                     uint64
	ValidatorIndex            uint64
	ProposalMissed            uint16
	ProposalEmpty             uint16
	ProposalAttempt           uint16
	SyncContributionMissed    uint16
	SyncContributionAttempt   uint16
	SourceVoteIncorrect       uint16
	HeadVoteIncorrect         uint16
	TargetVoteIncorrect       uint16
	AttestationAttempt        uint16
	AttestationInclusionDelay uint16
}

type ValidatorPerformanceSummary struct {
	NodeID   string
	Provider string
	PubKey   string

	HeadVoteSuccess   int
	HeadVoteFail      int
	SourceVoteSuccess int
	SourceVoteFail    int
	TargetVoteSuccess int
	TargetVoteFail    int

	InclusionDelayAvg float64
	InclusionDelayMax int
	InclusionDelayMin int

	SyncParticipated int
	SyncMissed       int

	AttestationMissed int
	BlockMissed       int
	BlockProposed     int
	BlockEmpty        int

	HeadVoteRate   float64
	SourceVoteRate float64
	TargetVoteRate float64
	SyncRate       float64
}

type EpochPerformanceSummary struct {
	Epoch      uint64
	Validators []ValidatorPerformanceSummary
}
