package chainwatcher

import (
	"context"
	"time"

	bcv1 "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
)

func (cw *ChainWatcher) GetSlot(slotNum int) *bcv1.Slot {
	for _, slots := range cw.Slots {
		if slots == nil {
			continue
		}
		for i, s := range *slots {
			if s.Slot == slotNum {
				return &(*slots)[i]
			}
		}
	}
	return nil
}

func (cw *ChainWatcher) GetNonEmptySlot(slotNum int) *bcv1.Slot {
	minSlot := 0
	if cw.Epochs[OldestEpochIndex] > 0 {
		minSlot = cw.Epochs[OldestEpochIndex] * 32
	}

	for slotNum >= minSlot {
		s := cw.GetSlot(slotNum)
		if !cw.IsSlotEmpty(s) {
			return s
		}
		slotNum--
	}

	return nil
}

func (cw *ChainWatcher) IsSlotEmpty(slot *bcv1.Slot) bool {
	if slot == nil {
		return true
	}

	if slot.Status == "0" || slot.Status == "2" || slot.Status == "3" {
		cw.Logger.WithFields(map[string]interface{}{
			"slot":   slot.Slot,
			"status": slot.Status,
			"root":   slot.BlockRoot,
		}).Debug("🚫 Skipping orphaned/missed slot")
		return true
	}

	return slot.BlockRoot == "0x00" || slot.ExecBlockHash == ""
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
