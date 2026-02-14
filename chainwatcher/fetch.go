package chainwatcher

import (
	"context"
	"fmt"
	"strconv"

	bcv1 "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
	bnv1 "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
)

func (cw *ChainWatcher) getJustifiedEpoch(ctx context.Context) (int, error) {
	for i := 0; i < maxRetries; i++ {
		checkpoints, err := cw.SlotService.GetJustifiedFinalityCheckpoints(ctx)
		if err == nil {
			cw.FinalityCheckpoints = checkpoints
			return strconv.Atoi(checkpoints.CurrentJustified.Epoch)
		}
		if i == maxRetries-1 {
			cw.Logger.Warnf("Failed to get justified epoch after %d attempts: %v", maxRetries, err)
			break
		}
		if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
			return 0, sleepErr
		}
	}
	return 0, fmt.Errorf("failed to get justified epoch after %d retries", maxRetries)
}

func (cw *ChainWatcher) updateCommittees(ctx context.Context) error {
	newCommittees, err := cw.getCommittees(ctx, cw.Epochs[NextEpochIndex], "Next Epoch")
	if err != nil {
		return err
	}

	cw.Committees[OldestEpochIndex] = cw.Committees[PrevEpochIndex]
	cw.Committees[PrevEpochIndex] = cw.Committees[WatchEpochIndex]
	cw.Committees[WatchEpochIndex] = cw.Committees[NextEpochIndex]
	cw.Committees[NextEpochIndex] = newCommittees

	return nil
}

func (cw *ChainWatcher) getCommittees(ctx context.Context, epoch int, epochName string) (*[]bnv1.Committee, error) {
	for i := 0; i < maxRetries; i++ {
		committees, err := cw.SlotService.GetCommittees(ctx, epoch)
		if err == nil {
			if len(*committees) == 0 {
				cw.Logger.Warnf("No committees found for epoch %d", epoch)
				continue
			}
			return committees, nil
		}
		cw.Logger.Warnf("Failed to get committees (attempt %d/%d): %v", i+1, maxRetries, err)
		if i < maxRetries-1 {
			if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
				return nil, sleepErr
			}
		}
	}
	return nil, fmt.Errorf("failed to get %s committees after %d retries", epochName, maxRetries)
}

func (cw *ChainWatcher) updateSlots(ctx context.Context) error {
	newSlots, err := cw.getSlots(ctx, cw.Epochs[NextEpochIndex], "Next Epoch")
	if err != nil {
		return err
	}

	cw.Slots[OldestEpochIndex] = cw.Slots[PrevEpochIndex]
	cw.Slots[PrevEpochIndex] = cw.Slots[WatchEpochIndex]
	cw.Slots[WatchEpochIndex] = cw.Slots[NextEpochIndex]
	cw.Slots[NextEpochIndex] = newSlots

	return nil
}

func (cw *ChainWatcher) getSlots(ctx context.Context, epoch int, epochName string) (*[]bcv1.Slot, error) {
	for i := 0; i < maxRetries; i++ {
		slots, err := cw.SlotService.GetSlots(ctx, epoch)
		if err == nil {
			if len(*slots) != 32 {
				cw.Logger.Warnf("%s slot length is invalid: %d", epochName, len(*slots))
				continue
			}
			return slots, nil
		}
		cw.Logger.Warnf("Failed to get %s slots (attempt %d/%d): %v", epochName, i+1, maxRetries, err)
		if i < maxRetries-1 {
			if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
				return nil, sleepErr
			}
		}
	}
	return nil, fmt.Errorf("failed to get %s slots after %d retries", epochName, maxRetries)
}

func (cw *ChainWatcher) updateAttestations(ctx context.Context) error {
	newAttestations, err := cw.getAttestations(ctx, cw.Slots[NextEpochIndex], "Next Epoch")
	if err != nil {
		return err
	}

	cw.Attestations[OldestEpochIndex] = cw.Attestations[PrevEpochIndex]
	cw.Attestations[PrevEpochIndex] = cw.Attestations[WatchEpochIndex]
	cw.Attestations[WatchEpochIndex] = cw.Attestations[NextEpochIndex]
	cw.Attestations[NextEpochIndex] = newAttestations

	return nil
}

func (cw *ChainWatcher) getAttestations(ctx context.Context, slots *[]bcv1.Slot, epochName string) (*[]bcv1.Attestation, error) {
	if slots == nil || len(*slots) == 0 {
		return nil, fmt.Errorf("no slots available for %s", epochName)
	}

	epoch := (*slots)[0].Epoch

	for i := 0; i < maxRetries; i++ {
		attestations, err := cw.SlotService.GetEpochAttestations(ctx, slots)
		if err == nil {
			if len(*attestations) == 0 {
				cw.Logger.Debugf("No attestations found for %s epoch %d", epochName, epoch)
				continue
			}
			return attestations, nil
		}

		if i == maxRetries-1 {
			cw.Logger.WithError(err).Errorf("Failed to get %s attestations for epoch %d after %d retries", epochName, epoch, maxRetries)
		}

		if i < maxRetries-1 {
			if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
				return nil, sleepErr
			}
		}
	}

	return nil, fmt.Errorf("failed to get %s attestations for epoch %d after %d retries", epochName, epoch, maxRetries)
}

func (cw *ChainWatcher) updateSyncCommitteeRewards(ctx context.Context) error {
	newSyncCommitteeRewards, err := cw.getSyncCommitteeRewards(ctx, cw.Slots[NextEpochIndex], "Next Epoch")
	if err != nil {
		return err
	}

	cw.SyncCommitteesRewards[OldestEpochIndex] = cw.SyncCommitteesRewards[PrevEpochIndex]
	cw.SyncCommitteesRewards[PrevEpochIndex] = cw.SyncCommitteesRewards[WatchEpochIndex]
	cw.SyncCommitteesRewards[WatchEpochIndex] = cw.SyncCommitteesRewards[NextEpochIndex]
	cw.SyncCommitteesRewards[NextEpochIndex] = newSyncCommitteeRewards

	return nil
}

func (cw *ChainWatcher) getSyncCommitteeRewards(ctx context.Context, slots *[]bcv1.Slot, epochName string) (*[]bnv1.SyncCommitteeRewards, error) {
	if slots == nil || len(*slots) == 0 {
		return nil, fmt.Errorf("no slots available for %s", epochName)
	}

	epoch := (*slots)[0].Epoch
	syncCommittee := make([]string, 0)
	epochRewards := make([]bnv1.SyncCommitteeRewards, 0)

	for i := 0; i < maxRetries; i++ {
		member, err := cw.SyncCommitteeService.GetSyncCommitteeValidators(ctx, epoch)
		if err == nil {
			if len(member) == 0 {
				cw.Logger.Warnf("No latest sync committee found for %s epoch", epochName)
				continue
			}
			syncCommittee = member
			break
		}
		cw.Logger.Warnf("Failed to get %s sync committee (attempt %d/%d): %v", epochName, i+1, maxRetries, err)
		if i < maxRetries-1 {
			if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
				return nil, sleepErr
			}
		}
	}

	if len(syncCommittee) == 0 {
		return nil, fmt.Errorf("failed to get %s sync committee after %d retries", epochName, maxRetries)
	}

	for _, s := range *slots {
		if cw.IsSlotEmpty(&s) {
			cw.Logger.Debugf("Skipping sync committee rewards for missed/orphaned slot %d", s.Slot)
			continue
		}

		slotSuccess := false
		for i := 0; i < maxRetries; i++ {
			slotRewards, err := cw.SyncCommitteeService.GetValidatorSlotSyncCommitteeRewards(ctx, s.Slot, syncCommittee)
			if err == nil {
				if len(*slotRewards) == 0 {
					cw.Logger.Debugf("No %s sync committee rewards found for slot %d", epochName, s.Slot)
				} else {
					epochRewards = append(epochRewards, *slotRewards)
				}
				slotSuccess = true
				break
			}

			if i == maxRetries-1 {
				cw.Logger.Warnf("Failed to get %s sync committee rewards for slot %d after %d attempts: %v", epochName, s.Slot, maxRetries, err)
			} else if i < maxRetries-1 {
				if sleepErr := sleepWithContext(ctx, retryInterval); sleepErr != nil {
					return nil, sleepErr
				}
			}
		}
		if !slotSuccess {
			cw.Logger.Debugf("⚠️ Skipping sync committee rewards for slot %d after %d failed attempts", s.Slot, maxRetries)
		}
	}

	return &epochRewards, nil
}
