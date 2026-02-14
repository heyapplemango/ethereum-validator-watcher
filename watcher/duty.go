package watcher

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/a41-official/ethereum-watcher/chainwatcher"
	log "github.com/sirupsen/logrus"
)

func (w *Watcher) watchValidatorDuty() error {
	w.metrics.ResetValidatorDuty()

	m := make(map[int]EpochDuty)
	if err := w.setupDutyMap(m); err != nil {
		return fmt.Errorf("failed to setup duty map: %w", err)
	}

	if err := w.watchProposal(m); err != nil {
		return fmt.Errorf("failed to watch missed blocks: %w", err)
	}

	inclusionDelays, err := w.watchAttestations(m)
	if err != nil {
		return fmt.Errorf("failed to watch attestations: %w", err)
	}

	if err := w.watchSyncContributionParticipation(m); err != nil {
		return fmt.Errorf("failed to watch missed sync contributions: %w", err)
	}

	summary := w.generateEpochPerformanceSummary(m, inclusionDelays)
	w.printEpochPerformanceTable(summary)

	w.updateSuccessRateMetrics(summary)

	return nil
}

func (w *Watcher) setupDutyMap(m map[int]EpochDuty) error {
	committees := w.chainWatcher.Committees[chainwatcher.WatchEpochIndex]
	if committees == nil || len(*committees) == 0 {
		return errors.New("no committees available")
	}

	for _, com := range *committees {
		for _, indexStr := range com.Validators {
			index, err := strconv.Atoi(indexStr)
			if err != nil {
				w.logger.WithError(err).Errorf("Failed to parse index for validator %s", indexStr)
				continue
			}

			m[index] = EpochDuty{
				EpochDateTime:  w.chainWatcher.EpochStartTime,
				Epoch:          uint64(w.chainWatcher.WatchEpoch),
				ValidatorIndex: uint64(index),
			}
		}
	}

	return nil
}

func (w *Watcher) watchProposal(m map[int]EpochDuty) error {
	slots := w.chainWatcher.Slots[chainwatcher.WatchEpochIndex]
	if slots == nil || len(*slots) == 0 {
		return errors.New("no slots available")
	}

	for _, slot := range *slots {
		ourValidator, ok := w.ourValidators[uint64(slot.Proposer)]
		duty := m[slot.Proposer]

		duty.ProposalAttempt += 1

		if slot.ExecBlockHash == "" {
			duty.ProposalMissed += 1
			if ok {
				w.logger.WithFields(log.Fields{
					"validator": slot.Proposer,
					"slot":      slot.Slot,
				}).Error("❌Missed block❌")
				nodeLabels := ValidatorDataToNodeLabels(ourValidator)
				w.metrics.missedBlock.
					WithLabelValues(nodeLabels.toLabels(w.network)...).
					Inc()
			}
		} else if slot.ExecTxCount == 0 {
			duty.ProposalEmpty += 1
			if ok {
				w.logger.WithFields(log.Fields{
					"validator": slot.Proposer,
					"slot":      slot.Slot,
				}).Error("🫥Empty block🫥")
			}
		} else {
			if ok {
				nodeLabels := ValidatorDataToNodeLabels(ourValidator)
				w.metrics.proposedBlock.
					WithLabelValues(nodeLabels.toLabels(w.network)...).
					Inc()
			}
		}

		m[slot.Proposer] = duty
	}

	return nil
}

func (w *Watcher) watchSyncContributionParticipation(m map[int]EpochDuty) error {
	slotsRewards := w.chainWatcher.SyncCommitteesRewards[chainwatcher.WatchEpochIndex]
	if slotsRewards == nil {
		return errors.New("sync committee rewards are not available")
	}

	for _, rewards := range *slotsRewards {
		for _, reward := range rewards {
			validatorIndex, err := strconv.Atoi(reward.ValidatorIndex)
			if err != nil {
				w.logger.WithError(err).Errorf("Failed to parse validator index for validator %s", reward.ValidatorIndex)
				continue
			}
			amount, err := strconv.Atoi(reward.Reward)
			if err != nil {
				w.logger.WithError(err).Errorf("Failed to parse reward amount for validator %s", reward.ValidatorIndex)
				continue
			}

			duty, exist := m[validatorIndex]
			if !exist {
				// Protocol edge case: exited validators can still appear in sync committee reward responses.
				duty.EpochDateTime = w.chainWatcher.EpochStartTime
				duty.Epoch = uint64(w.chainWatcher.WatchEpoch)
				duty.ValidatorIndex = uint64(validatorIndex)
			}
			duty.SyncContributionAttempt += 1
			if amount <= 0 {
				duty.SyncContributionMissed += 1
			}
			m[validatorIndex] = duty
		}
	}

	return nil
}
