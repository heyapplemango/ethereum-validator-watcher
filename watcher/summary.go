package watcher

import (
	"fmt"
	"sort"
	"strings"
)

func (w *Watcher) generateEpochPerformanceSummary(m map[int]EpochDuty, inclusionDelays map[string][]int) *EpochPerformanceSummary {
	summary := &EpochPerformanceSummary{
		Epoch:      uint64(w.chainWatcher.WatchEpoch),
		Validators: []ValidatorPerformanceSummary{},
	}

	nodePerformance := make(map[string]*ValidatorPerformanceSummary)

	for _, duty := range m {
		validator, exists := w.ourValidators[duty.ValidatorIndex]
		if !exists {
			continue
		}

		nodeID := validator.NodeID
		if nodePerformance[nodeID] == nil {
			nodePerformance[nodeID] = &ValidatorPerformanceSummary{
				NodeID:   nodeID,
				Provider: validator.Provider,
				PubKey:   validator.PubKey,
			}
		}

		perf := nodePerformance[nodeID]

		if duty.AttestationAttempt > 0 {
			perf.SourceVoteSuccess += int(duty.AttestationAttempt - duty.SourceVoteIncorrect)
			perf.SourceVoteFail += int(duty.SourceVoteIncorrect)
			perf.HeadVoteSuccess += int(duty.AttestationAttempt - duty.HeadVoteIncorrect)
			perf.HeadVoteFail += int(duty.HeadVoteIncorrect)
			perf.TargetVoteSuccess += int(duty.AttestationAttempt - duty.TargetVoteIncorrect)
			perf.TargetVoteFail += int(duty.TargetVoteIncorrect)
		}

		perf.SyncParticipated += int(duty.SyncContributionAttempt - duty.SyncContributionMissed)
		perf.SyncMissed += int(duty.SyncContributionMissed)

		perf.BlockProposed += int(duty.ProposalAttempt - duty.ProposalMissed)
		perf.BlockMissed += int(duty.ProposalMissed)
		perf.BlockEmpty += int(duty.ProposalEmpty)

		if duty.AttestationAttempt == 0 {
			perf.AttestationMissed += 1
		}
	}

	for nodeID, delays := range inclusionDelays {
		if perf := nodePerformance[nodeID]; perf != nil && len(delays) > 0 {
			sum := 0
			min := delays[0]
			max := delays[0]

			for _, delay := range delays {
				sum += delay
				if delay < min {
					min = delay
				}
				if delay > max {
					max = delay
				}
			}

			perf.InclusionDelayAvg = float64(sum) / float64(len(delays))
			perf.InclusionDelayMin = min
			perf.InclusionDelayMax = max
		}
	}

	for _, perf := range nodePerformance {
		totalHeadVotes := perf.HeadVoteSuccess + perf.HeadVoteFail
		if totalHeadVotes > 0 {
			perf.HeadVoteRate = float64(perf.HeadVoteSuccess) / float64(totalHeadVotes) * 100
		}

		totalSourceVotes := perf.SourceVoteSuccess + perf.SourceVoteFail
		if totalSourceVotes > 0 {
			perf.SourceVoteRate = float64(perf.SourceVoteSuccess) / float64(totalSourceVotes) * 100
		}

		totalTargetVotes := perf.TargetVoteSuccess + perf.TargetVoteFail
		if totalTargetVotes > 0 {
			perf.TargetVoteRate = float64(perf.TargetVoteSuccess) / float64(totalTargetVotes) * 100
		}

		totalSync := perf.SyncParticipated + perf.SyncMissed
		if totalSync > 0 {
			perf.SyncRate = float64(perf.SyncParticipated) / float64(totalSync) * 100
		}

		summary.Validators = append(summary.Validators, *perf)
	}

	return summary
}

func (w *Watcher) printEpochPerformanceTable(summary *EpochPerformanceSummary) {
	sort.Slice(summary.Validators, func(i, j int) bool {
		return summary.Validators[i].HeadVoteRate < summary.Validators[j].HeadVoteRate
	})

	separator := strings.Repeat("=", 140)
	fmt.Println(separator)
	fmt.Printf("📊 Epoch %d Performance Summary\n", summary.Epoch)
	fmt.Println(separator)

	fmt.Printf("%-35s %-10s %-11s %-11s %-8s %-8s %-8s %-10s %-7s %-7s %-7s\n",
		"NodeID",
		"HeadVote%", "SourceVote%", "TargetVote%",
		"DelayAvg", "DelayMin", "DelayMax",
		"SyncRate%", "AttMiss", "BlkMiss", "BlkProp")

	fmt.Println(separator)

	for _, val := range summary.Validators {
		fmt.Printf("%-35s %-10.1f %-11.1f %-11.1f %-8.1f %-8d %-8d %-10.1f %-7d %-7d %-7d\n",
			val.NodeID,
			val.HeadVoteRate,
			val.SourceVoteRate,
			val.TargetVoteRate,
			val.InclusionDelayAvg,
			val.InclusionDelayMin,
			val.InclusionDelayMax,
			val.SyncRate,
			val.AttestationMissed,
			val.BlockMissed,
			val.BlockProposed)
	}

	fmt.Println(separator)
}

func (w *Watcher) updateSuccessRateMetrics(summary *EpochPerformanceSummary) {
	for _, validator := range summary.Validators {
		nodeLabels := NodeLabels{
			Bucket:   validator.NodeID,
			Provider: validator.Provider,
		}
		labels := nodeLabels.toLabels(w.network)

		w.metrics.headVoteSuccessRate.WithLabelValues(labels...).Set(validator.HeadVoteRate)
		w.metrics.sourceVoteSuccessRate.WithLabelValues(labels...).Set(validator.SourceVoteRate)
		w.metrics.targetVoteSuccessRate.WithLabelValues(labels...).Set(validator.TargetVoteRate)
		w.metrics.syncParticipationRate.WithLabelValues(labels...).Set(validator.SyncRate)

		proposerEffectiveness := w.calculateProposerEffectiveness(validator)
		attesterEffectiveness := w.calculateAttesterEffectiveness(validator)
		validatorEffectiveness := w.calculateValidatorEffectiveness(proposerEffectiveness, attesterEffectiveness)

		w.metrics.proposerEffectiveness.WithLabelValues(labels...).Set(proposerEffectiveness)
		w.metrics.attesterEffectiveness.WithLabelValues(labels...).Set(attesterEffectiveness)
		w.metrics.validatorEffectiveness.WithLabelValues(labels...).Set(validatorEffectiveness)
	}
}
