package chainwatcher

import (
	"time"

	bcv1 "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
	bnv1 "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
	"github.com/a41-official/ethereum-watcher/committee"
	"github.com/a41-official/ethereum-watcher/slot"
	log "github.com/sirupsen/logrus"
)

type ChainWatcher struct {
	SlotService          *slot.Service
	SyncCommitteeService *committee.Service
	Logger               *log.Logger

	Epochs                [4]int
	Slots                 [4]*[]bcv1.Slot
	Attestations          [4]*[]bcv1.Attestation
	Committees            [4]*[]bnv1.Committee
	SyncCommitteesRewards [4]*[]bnv1.SyncCommitteeRewards

	WatchEpoch int
	NextEpoch  int

	EpochStartTime      time.Time
	FinalityCheckpoints *bnv1.FinalityCheckpoints
}
