package watcher

import (
	"errors"
	"strconv"

	bc "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
	"github.com/a41-official/ethereum-watcher/chainwatcher"
	"github.com/a41-official/ethereum-watcher/key"
	log "github.com/sirupsen/logrus"
)

func (w *Watcher) watchAttestations(m map[int]EpochDuty) (map[string][]int, error) {
	epoch := w.chainWatcher.WatchEpoch
	validTargetEpoch := epoch
	validSourceEpoch := epoch - 1
	startSlot := epoch * 32
	endSlot := startSlot + 31

	watchAttestations := w.chainWatcher.Attestations[chainwatcher.WatchEpochIndex]
	latestAttestations := w.chainWatcher.Attestations[chainwatcher.NextEpochIndex]
	if watchAttestations == nil || latestAttestations == nil {
		return nil, errors.New("attestations are not available for watch or next epoch")
	}
	attestations := append(*watchAttestations, *latestAttestations...)

	validSourceRoot := w.getValidSourceCheckpointRoot(validSourceEpoch)
	validTargetRoot := w.getValidTargetCheckpointRoot(validTargetEpoch)

	attested := make(map[int]bool)
	inclusionDelays := make(map[string][]int)

	for _, attest := range attestations {
		if attest.Slot < startSlot || attest.Slot > endSlot {
			continue
		}

		voteSlot := w.chainWatcher.GetNonEmptySlot(attest.Slot)
		if voteSlot == nil {
			w.logger.WithField("slot", attest.Slot).Warn("no non-empty slot found for attestation")
			continue
		}
		validBlockRoot := voteSlot.BlockRoot

		inclusionDelay := attest.BlockSlot - attest.Slot
		for s := attest.Slot + 1; s < attest.BlockSlot; s++ {
			slot := w.chainWatcher.GetSlot(s)
			if w.chainWatcher.IsSlotEmpty(slot) {
				inclusionDelay--
			}
		}

		isSourceMatch := w.isSourceMatch(attest, validSourceEpoch, validSourceRoot)
		isTargetMatch := w.isTargetMatch(attest, validTargetEpoch, validTargetRoot)
		isHeadMatch := w.isHeadMatch(attest, validBlockRoot)

		for _, validatorIndex := range attest.Validators {
			if attested[validatorIndex] {
				continue
			}
			attested[validatorIndex] = true

			duty := m[validatorIndex]
			duty.AttestationAttempt += 1
			if !isSourceMatch {
				duty.SourceVoteIncorrect += 1
			}
			if !isHeadMatch {
				duty.HeadVoteIncorrect += 1
			}
			if !isTargetMatch {
				duty.TargetVoteIncorrect += 1
			}
			duty.AttestationInclusionDelay += uint16(inclusionDelay)
			m[validatorIndex] = duty

			ourValidatorData, exist := w.ourValidators[uint64(validatorIndex)]
			if exist {
				if inclusionDelay >= 4 {
					w.logger.WithFields(log.Fields{
						"pubkey": ourValidatorData.PubKey,
						"delay":  inclusionDelay,
					}).Warn("High inclusion delay detected")
				}

				inclusionDelays[ourValidatorData.NodeID] = append(inclusionDelays[ourValidatorData.NodeID], inclusionDelay)
			}
		}
	}

	for nodeID, delays := range inclusionDelays {
		sumDelay := 0
		minDelay, maxDelay := delays[0], delays[0]

		for _, delay := range delays {
			sumDelay += delay
			if delay < minDelay {
				minDelay = delay
			}
			if delay > maxDelay {
				maxDelay = delay
			}
		}

		avgDelay := float64(sumDelay) / float64(len(delays))

		validatorData := key.ValidatorData{
			NodeID:   nodeID,
			Provider: key.ExtractProvider(nodeID),
		}
		nodeLabels := ValidatorDataToNodeLabels(validatorData)
		labels := nodeLabels.toLabels(w.network)

		w.metrics.inclusionDelayMin.
			WithLabelValues(labels...).
			Set(float64(minDelay))
		w.metrics.inclusionDelayMax.
			WithLabelValues(labels...).
			Set(float64(maxDelay))
		w.metrics.inclusionDelayAvg.
			WithLabelValues(labels...).
			Set(avgDelay)
	}

	ourMissed := 0
	for index := range m {
		if attested[index] {
			continue
		}

		duty := m[index]
		duty.HeadVoteIncorrect += 1
		duty.SourceVoteIncorrect += 1
		duty.TargetVoteIncorrect += 1
		duty.AttestationAttempt += 1
		duty.AttestationInclusionDelay += 1
		m[index] = duty

		if validator, exist := w.ourValidators[uint64(index)]; exist {
			ourMissed++
			nodeLabels := ValidatorDataToNodeLabels(validator)
			w.metrics.missedAttestation.
				WithLabelValues(nodeLabels.toLabels(w.network)...).
				Inc()
		}
	}

	if len(w.ourValidators) == 0 {
		w.missedPercentage = 0
	} else {
		w.missedPercentage = float64(ourMissed) / float64(len(w.ourValidators)) * 100
	}

	return inclusionDelays, nil
}

func (w *Watcher) getValidSourceCheckpointRoot(epoch int) string {
	var checkpointEpoch int
	var checkpointRoot string

	if w.chainWatcher.FinalityCheckpoints != nil {
		if e, err := strconv.Atoi(w.chainWatcher.FinalityCheckpoints.Finalized.Epoch); err == nil {
			checkpointEpoch = e
			checkpointRoot = w.chainWatcher.FinalityCheckpoints.Finalized.Root
		}
	}

	return w.getValidCheckpointRoot(epoch, checkpointEpoch, checkpointRoot, "source")
}

func (w *Watcher) getValidTargetCheckpointRoot(epoch int) string {
	var checkpointEpoch int
	var checkpointRoot string

	if w.chainWatcher.FinalityCheckpoints != nil {
		if e, err := strconv.Atoi(w.chainWatcher.FinalityCheckpoints.PreviousJustified.Epoch); err == nil {
			checkpointEpoch = e
			checkpointRoot = w.chainWatcher.FinalityCheckpoints.PreviousJustified.Root
		}
	}

	return w.getValidCheckpointRoot(epoch, checkpointEpoch, checkpointRoot, "target")
}

func (w *Watcher) getValidCheckpointRoot(epoch, checkpointEpoch int, checkpointRoot, checkpointType string) string {
	slotNum := epoch * 32
	slot := w.chainWatcher.GetNonEmptySlot(slotNum)
	var cachedRoot string
	if slot != nil && slot.BlockRoot != "" && slot.BlockRoot != "0x00" {
		cachedRoot = slot.BlockRoot
	}

	var canonicalRoot string
	if checkpointEpoch == epoch {
		canonicalRoot = checkpointRoot
	}

	if cachedRoot != "" && canonicalRoot != "" {
		if cachedRoot != canonicalRoot {
			w.logger.WithFields(log.Fields{
				"epoch":          epoch,
				"type":           checkpointType,
				"cached_root":    truncateString(cachedRoot, 14),
				"canonical_root": truncateString(canonicalRoot, 14),
			}).Warn("Orphaned block detected, using canonical checkpoint root")
			return canonicalRoot
		}
		return canonicalRoot
	}

	if canonicalRoot != "" {
		return canonicalRoot
	}
	if cachedRoot != "" {
		return cachedRoot
	}

	w.logger.WithFields(log.Fields{
		"epoch": epoch,
		"type":  checkpointType,
	}).Error("Unable to determine checkpoint root")

	return ""
}

func (w *Watcher) isSourceMatch(attestation bc.Attestation, validSourceEpoch int, expectedRoot string) bool {
	if expectedRoot == "" {
		return true
	}
	return attestation.SourceEpoch == validSourceEpoch && attestation.SourceRoot == expectedRoot
}

func (w *Watcher) isTargetMatch(attestation bc.Attestation, validTargetEpoch int, expectedRoot string) bool {
	if expectedRoot == "" {
		return true
	}
	return attestation.TargetEpoch == validTargetEpoch && attestation.TargetRoot == expectedRoot
}

func (w *Watcher) isHeadMatch(attestation bc.Attestation, validBlockRoot string) bool {
	return attestation.BeaconBlockRoot == validBlockRoot
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
