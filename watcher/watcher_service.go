package watcher

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/a41-official/ethereum-watcher/chainwatcher"
	"github.com/a41-official/ethereum-watcher/key"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

const watchTimeout = 8 * time.Minute
const retryCount = 3

type Watcher struct {
	keyService              *key.Service
	chainWatcher            *chainwatcher.ChainWatcher
	logger                  *log.Logger
	metrics                 *Metrics
	network                 string
	ourValidators           key.ValidatorIndexMap
	missedPercentage        float64
	lastValidatorUpdateTime time.Time
}

func NewWatcher(keyService *key.Service, chainWatcher *chainwatcher.ChainWatcher, reg prometheus.Registerer, logger *log.Logger, network string) *Watcher {
	return &Watcher{
		keyService:   keyService,
		chainWatcher: chainWatcher,
		metrics:      NewWatcherMetrics(reg),
		logger:       logger,
		network:      network,
	}
}

func (w *Watcher) Watch(ctx context.Context) error {
	if err := w.initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize: %w", err)
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil
		}

		if err := w.executeWatchCycle(ctx); err != nil {
			w.logger.WithError(err).Error("❌ Watch cycle failed")
		}

		if err := w.waitUntilEpochChanges(ctx); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			w.logger.WithError(err).Error("failed while waiting for epoch change")
		}
	}
}

func (w *Watcher) initialize(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, watchTimeout)
	defer cancel()

	if err := w.chainWatcher.Init(ctx); err != nil {
		return fmt.Errorf("failed to initialize chain watcher: %w", err)
	}

	validators, err := w.FetchValidators(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch validators: %w", err)
	}

	w.ourValidators = validators
	w.lastValidatorUpdateTime = time.Now()
	w.logger.WithFields(log.Fields{
		"validator_count": len(validators),
		"watch_epoch":     w.chainWatcher.WatchEpoch,
	}).Info("✅ Initialization complete")

	return nil
}

func (w *Watcher) executeWatchCycle(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, watchTimeout)
	defer cancel()

	w.logger.Infof("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	w.logger.Infof("🔍 WATCH CYCLE - Epoch %d", w.chainWatcher.WatchEpoch)
	w.logger.Infof("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if err := w.updateValidatorsIfNeeded(ctx); err != nil {
		w.logger.WithError(err).Warn("⚠️ Failed to update validators, continuing with existing keys")
	}

	for retries := 0; retries < retryCount; retries++ {
		if err := w.watchValidatorDuty(); err != nil {
			return fmt.Errorf("failed to watch validator duty: %w", err)
		}

		if w.missedPercentage > 50 {
			w.logger.Errorf("⚠️ Unusually high missed attestations: %.2f%% - retrying", w.missedPercentage)
			continue
		}

		return nil
	}

	return errors.New("maximum retry attempts exceeded")
}

func (w *Watcher) updateValidatorsIfNeeded(ctx context.Context) error {
	const validatorUpdateInterval = 24 * time.Hour

	now := time.Now()
	if !w.lastValidatorUpdateTime.IsZero() && now.Sub(w.lastValidatorUpdateTime) < validatorUpdateInterval {
		return nil
	}

	w.logger.Info("🔄 Updating validator keys (daily check)")
	validators, err := w.FetchValidators(ctx)
	if err != nil {
		return err
	}

	w.ourValidators = validators
	w.lastValidatorUpdateTime = now
	w.logger.WithField("count", len(validators)).Info("✅ Validator keys updated")

	return nil
}

func (w *Watcher) FetchValidators(ctx context.Context) (key.ValidatorIndexMap, error) {
	activeValidators, summary, err := w.keyService.InitKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get validator index map: %w", err)
	}
	w.updateKeyStatusMetrics(summary)
	return activeValidators, nil
}

func (w *Watcher) updateKeyStatusMetrics(summary key.SummaryMap) {
	for nodeID, s := range summary {
		labels := []string{nodeID, key.ExtractProvider(nodeID)}

		w.metrics.keyStatus.WithLabelValues(append(labels, "Total")...).Set(float64(s.Total))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ActiveOngoing")...).Set(float64(s.ActiveOngoing))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ActiveExited")...).Set(float64(s.ActiveExited))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ActiveSlashed")...).Set(float64(s.ActiveSlashed))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ActiveExiting")...).Set(float64(s.ActiveExiting))
		w.metrics.keyStatus.WithLabelValues(append(labels, "NotUsed")...).Set(float64(s.NotUsed))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ExitedUnslashed")...).Set(float64(s.ExitedUnslashed))
		w.metrics.keyStatus.WithLabelValues(append(labels, "ExitedSlashed")...).Set(float64(s.ExitedSlashed))
		w.metrics.keyStatus.WithLabelValues(append(labels, "PendingInitialized")...).Set(float64(s.PendingInitialized))
		w.metrics.keyStatus.WithLabelValues(append(labels, "PendingQueued")...).Set(float64(s.PendingQueued))
		w.metrics.keyStatus.WithLabelValues(append(labels, "WithdrawalPossible")...).Set(float64(s.WithdrawalPossible))
		w.metrics.keyStatus.WithLabelValues(append(labels, "WithdrawalDone")...).Set(float64(s.WithdrawalDone))
	}
}
