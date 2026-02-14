package chainwatcher

import (
	"context"
	"fmt"
	"time"

	"github.com/a41-official/ethereum-watcher/committee"
	"github.com/a41-official/ethereum-watcher/slot"
	log "github.com/sirupsen/logrus"
)

type EpochNotUpdatedError struct {
	Message string
}

func (e *EpochNotUpdatedError) Error() string {
	return e.Message
}

func NewChainWatcher(slotService *slot.Service, syncCommitteeService *committee.Service, logger *log.Logger) *ChainWatcher {
	return &ChainWatcher{
		SlotService:          slotService,
		SyncCommitteeService: syncCommitteeService,
		Logger:               logger,
	}
}

func (cw *ChainWatcher) Init(ctx context.Context) error {
	justifiedEpochFromBeacon, err := cw.getJustifiedEpoch(ctx)
	if err != nil {
		return err
	}

	cw.WatchEpoch = justifiedEpochFromBeacon - 2
	cw.NextEpoch = cw.WatchEpoch + 1
	cw.Epochs = [4]int{cw.WatchEpoch - 2, cw.WatchEpoch - 1, cw.WatchEpoch, cw.NextEpoch}

	cw.EpochStartTime = time.Now()

	err = cw.initialDataLoad(ctx)
	if err != nil {
		return err
	}

	cw.Logger.Infof("🔧 Chain watcher initialized (watch epoch: %d)", cw.WatchEpoch)
	return nil
}

func (cw *ChainWatcher) initialDataLoad(ctx context.Context) error {
	for i, epoch := range cw.Epochs {
		committees, err := cw.getCommittees(ctx, epoch, fmt.Sprintf("Initial Epoch %d", i))
		if err != nil {
			return err
		}
		cw.Committees[i] = committees

		slots, err := cw.getSlots(ctx, epoch, fmt.Sprintf("Initial Epoch %d", i))
		if err != nil {
			return err
		}
		cw.Slots[i] = slots

		attestations, err := cw.getAttestations(ctx, slots, fmt.Sprintf("Initial Epoch %d", i))
		if err != nil {
			return err
		}
		cw.Attestations[i] = attestations

		syncCommitteeRewards, err := cw.getSyncCommitteeRewards(ctx, slots, fmt.Sprintf("Initial Epoch %d", i))
		if err != nil {
			return err
		}
		cw.SyncCommitteesRewards[i] = syncCommitteeRewards
	}

	return nil
}

func (cw *ChainWatcher) UpdateChain(ctx context.Context) error {
	justifiedEpoch, err := cw.getJustifiedEpoch(ctx)
	if err != nil {
		return fmt.Errorf("failed to get justified epoch: %w", err)
	}

	targetEpoch := justifiedEpoch - 2

	if targetEpoch > cw.WatchEpoch {
		cw.WatchEpoch += 1
		cw.NextEpoch = cw.WatchEpoch + 1
		cw.EpochStartTime = time.Now()

		for i := OldestEpochIndex; i <= NextEpochIndex; i++ {
			cw.Epochs[i] += 1
		}

		if err := cw.updateCommittees(ctx); err != nil {
			return err
		}
		if err := cw.updateSlots(ctx); err != nil {
			return err
		}
		if err := cw.updateAttestations(ctx); err != nil {
			return err
		}
		if err := cw.updateSyncCommitteeRewards(ctx); err != nil {
			return err
		}

		return nil
	}

	return &EpochNotUpdatedError{"Epoch is not yet updated"}
}
