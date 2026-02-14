package watcher

// calculateProposerEffectiveness calculates RAVER v3.0 proposer effectiveness
// Formula: (non_empty_blocks + empty_blocks * 0.25) / total_proposer_slots
func (w *Watcher) calculateProposerEffectiveness(validator ValidatorPerformanceSummary) float64 {
	totalSlots := validator.BlockProposed + validator.BlockMissed + validator.BlockEmpty
	if totalSlots == 0 {
		return 0.0
	}

	score := float64(validator.BlockProposed) + float64(validator.BlockEmpty)*0.25
	return score / float64(totalSlots)
}

// calculateAttesterEffectiveness calculates RAVER v3.0 attester effectiveness
// Formula: (participation_rate * correctness_score) / aggregate_inclusion_delay
// Following ClickHouse implementation exactly
func (w *Watcher) calculateAttesterEffectiveness(validator ValidatorPerformanceSummary) float64 {
	totalVotes := validator.SourceVoteSuccess + validator.SourceVoteFail
	if totalVotes == 0 {
		return 0.0
	}

	participationRate := float64(validator.SourceVoteSuccess) / float64(totalVotes)

	// ClickHouse uses: (attempts - greatest(head_incorrect, target_incorrect)) / attempts.
	headIncorrectRate := (100.0 - validator.HeadVoteRate) / 100.0
	targetIncorrectRate := (100.0 - validator.TargetVoteRate) / 100.0

	worseIncorrectRate := headIncorrectRate
	if targetIncorrectRate > headIncorrectRate {
		worseIncorrectRate = targetIncorrectRate
	}

	correctnessScore := 1.0 - worseIncorrectRate

	if validator.InclusionDelayAvg <= 0 {
		return 0.0
	}

	return (participationRate * correctnessScore) / validator.InclusionDelayAvg
}

// calculateValidatorEffectiveness calculates RAVER v3.0 overall validator effectiveness
// Formula: (3/8 * proposer_effectiveness) + (5/8 * attester_effectiveness)
func (w *Watcher) calculateValidatorEffectiveness(proposerEff, attesterEff float64) float64 {
	if proposerEff == 0.0 {
		return attesterEff
	}

	return (3.0/8.0)*proposerEff + (5.0/8.0)*attesterEff
}
