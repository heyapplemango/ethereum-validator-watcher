package watcher

import (
	"github.com/a41-official/ethereum-watcher/key"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	keyStatus              *prometheus.GaugeVec
	epoch                  *prometheus.GaugeVec
	missedAttestation      *prometheus.CounterVec
	missedBlock            *prometheus.CounterVec
	proposedBlock          *prometheus.CounterVec
	headVoteSuccessRate    *prometheus.GaugeVec
	sourceVoteSuccessRate  *prometheus.GaugeVec
	targetVoteSuccessRate  *prometheus.GaugeVec
	syncParticipationRate  *prometheus.GaugeVec
	inclusionDelayMax      *prometheus.GaugeVec
	inclusionDelayMin      *prometheus.GaugeVec
	inclusionDelayAvg      *prometheus.GaugeVec
	proposerEffectiveness  *prometheus.GaugeVec
	attesterEffectiveness  *prometheus.GaugeVec
	validatorEffectiveness *prometheus.GaugeVec
}

func NewWatcherMetrics(reg prometheus.Registerer) *Metrics {
	keyStatus := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "key_status",
		Help:      "Status of a key.",
	}, []string{"bucket", "provider", "status"})

	epoch := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "epoch",
		Help:      "Watch Epoch.",
	}, []string{"network"})

	proposedBlock := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
		Namespace: "ethereum_watcher",
		Name:      "proposed_block_total",
		Help:      "Total proposed blocks by node.",
	}, []string{"network", "bucket", "provider"})

	missedAttestation := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
		Namespace: "ethereum_watcher",
		Name:      "missed_attestations_total",
		Help:      "Total missed attestations by node.",
	}, []string{"network", "bucket", "provider"})

	missedBlock := promauto.With(reg).NewCounterVec(prometheus.CounterOpts{
		Namespace: "ethereum_watcher",
		Name:      "missed_block_total",
		Help:      "Total missed blocks by node.",
	}, []string{"network", "bucket", "provider"})

	headVoteSuccessRate := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "head_vote_success_rate",
		Help:      "Head vote success rate percentage by node.",
	}, []string{"network", "bucket", "provider"})

	sourceVoteSuccessRate := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "source_vote_success_rate",
		Help:      "Source vote success rate percentage by node.",
	}, []string{"network", "bucket", "provider"})

	targetVoteSuccessRate := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "target_vote_success_rate",
		Help:      "Target vote success rate percentage by node.",
	}, []string{"network", "bucket", "provider"})

	syncParticipationRate := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "sync_participation_rate",
		Help:      "Sync committee participation rate percentage by node.",
	}, []string{"network", "bucket", "provider"})

	inclusionDelayMax := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "inclusion_delay_max",
		Help:      "Max inclusion delay for a validators label.",
	}, []string{"network", "bucket", "provider"})

	inclusionDelayMin := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "inclusion_delay_min",
		Help:      "Min inclusion delay for a validators label.",
	}, []string{"network", "bucket", "provider"})

	inclusionDelayAvg := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "inclusion_delay_avg",
		Help:      "Avg inclusion delay for a validators label.",
	}, []string{"network", "bucket", "provider"})

	proposerEffectiveness := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "proposer_effectiveness",
		Help:      "RAVER v3.0 proposer effectiveness score",
	}, []string{"network", "bucket", "provider"})

	attesterEffectiveness := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "attester_effectiveness",
		Help:      "RAVER v3.0 attester effectiveness score",
	}, []string{"network", "bucket", "provider"})

	validatorEffectiveness := promauto.With(reg).NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "ethereum_watcher",
		Name:      "validator_effectiveness",
		Help:      "RAVER v3.0 overall validator effectiveness score",
	}, []string{"network", "bucket", "provider"})

	return &Metrics{
		keyStatus:              keyStatus,
		epoch:                  epoch,
		missedAttestation:      missedAttestation,
		missedBlock:            missedBlock,
		proposedBlock:          proposedBlock,
		headVoteSuccessRate:    headVoteSuccessRate,
		sourceVoteSuccessRate:  sourceVoteSuccessRate,
		targetVoteSuccessRate:  targetVoteSuccessRate,
		syncParticipationRate:  syncParticipationRate,
		inclusionDelayMax:      inclusionDelayMax,
		inclusionDelayMin:      inclusionDelayMin,
		inclusionDelayAvg:      inclusionDelayAvg,
		proposerEffectiveness:  proposerEffectiveness,
		attesterEffectiveness:  attesterEffectiveness,
		validatorEffectiveness: validatorEffectiveness,
	}
}

func (m *Metrics) ResetValidatorDuty() {
	// Intentionally empty: gauge values are overwritten per epoch and counters are cumulative.
}

type NodeLabels struct {
	Bucket   string
	Provider string
}

func ValidatorDataToNodeLabels(validatorData key.ValidatorData) NodeLabels {
	return NodeLabels{
		Bucket:   validatorData.NodeID,
		Provider: validatorData.Provider,
	}
}

func (nl NodeLabels) toLabels(network string) []string {
	return []string{network, nl.Bucket, nl.Provider}
}
