package watcher

import (
	"context"
	"strconv"
	"time"
)

func (w *Watcher) waitUntilEpochChanges(ctx context.Context) error {
	const pollInterval = 10 * time.Second
	const checkTimeout = 5 * time.Second

	currentEpoch := w.chainWatcher.WatchEpoch
	w.logger.Infof("⏳ Waiting for epoch change (current: %d)...", currentEpoch)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}

		checkCtx, cancel := context.WithTimeout(ctx, checkTimeout)
		justifiedEpochStr, err := w.chainWatcher.SlotService.GetJustifiedEpoch(checkCtx)
		cancel()

		if err != nil {
			continue
		}

		justifiedEpoch, err := strconv.Atoi(justifiedEpochStr)
		if err != nil {
			continue
		}

		targetEpoch := justifiedEpoch - 2

		if targetEpoch > currentEpoch {
			w.logger.Infof("🎯 Epoch changed: %d → %d", currentEpoch, targetEpoch)

			updateCtx, cancel := context.WithTimeout(ctx, watchTimeout)
			err := w.chainWatcher.UpdateChain(updateCtx)
			cancel()

			if err != nil {
				w.logger.WithError(err).Error("❌ Failed to update chain data, retrying...")
				continue
			}

			w.metrics.epoch.WithLabelValues(w.network).Set(float64(w.chainWatcher.WatchEpoch))
			return nil
		}
	}
}
