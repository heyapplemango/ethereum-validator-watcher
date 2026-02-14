package slot

import (
	"context"
	"fmt"
	"time"

	bc "github.com/a41-official/ethereum-watcher/beaconchainclient"
	bcv1 "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
	bn "github.com/a41-official/ethereum-watcher/beaconnodeclient"
	bnv1 "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
	log "github.com/sirupsen/logrus"
)

type Service struct {
	bc     bc.BeaconChainClient
	bn     bn.BeaconNodeClient
	logger *log.Logger
}

func NewSlotService(bc bc.BeaconChainClient, bn bn.BeaconNodeClient, logger *log.Logger) *Service {
	return &Service{bc: bc, bn: bn, logger: logger}
}

func (s *Service) GetJustifiedEpoch(ctx context.Context) (string, error) {
	justifiedEpoch, err := s.bn.GetJustifiedFinalityCheckpoints(ctx)
	if err != nil {
		s.logger.WithError(err).Error("unable to get justified epoch info")
		return "", err
	}
	return justifiedEpoch.CurrentJustified.Epoch, nil
}

func (s *Service) GetJustifiedFinalityCheckpoints(ctx context.Context) (*bnv1.FinalityCheckpoints, error) {
	checkpoints, err := s.bn.GetJustifiedFinalityCheckpoints(ctx)
	if err != nil {
		s.logger.WithError(err).Error("unable to get finality checkpoints")
		return nil, err
	}
	return checkpoints, nil
}

func (s *Service) GetCommittees(ctx context.Context, epoch int) (*[]bnv1.Committee, error) {
	committees, err := s.bn.GetCommittees(ctx, epoch)
	if err != nil {
		s.logger.WithError(err).Error("unable to get committees")
		return nil, err
	}
	return committees, nil
}

func (s *Service) GetSlots(ctx context.Context, epoch int) (*[]bcv1.Slot, error) {
	slots, err := s.bc.GetSlotInfo(ctx, epoch)
	if err != nil {
		s.logger.WithError(err).Error("unable to get slot info")
		return nil, err
	}
	return slots, nil
}

func (s *Service) GetEpochAttestations(ctx context.Context, slots *bcv1.SlotData) (*[]bcv1.Attestation, error) {
	var attestations []bcv1.Attestation

	for _, slot := range *slots {
		att, err := s.GetSlotAttestationsWithRetry(ctx, slot.Slot)
		if err != nil {
			s.logger.WithError(err).WithField("slot", slot.Slot).Error("❌ Failed to get attestations for slot after retries - abandoning entire epoch")
			return nil, fmt.Errorf("failed to get attestations for slot %d: %w", slot.Slot, err)
		}

		if att != nil {
			attestations = append(attestations, *att...)
		}
	}

	s.logger.WithFields(map[string]interface{}{
		"total_slots":        len(*slots),
		"total_attestations": len(attestations),
	}).Info("✅ Successfully collected all attestations for epoch")

	return &attestations, nil
}

func (s *Service) GetSlotAttestationsWithRetry(ctx context.Context, slot int) (*[]bcv1.Attestation, error) {
	const maxRetries = 3
	const retryInterval = 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		attestations, err := s.bc.GetSlotAttestations(ctx, slot)
		if err == nil {
			if attestations == nil || len(*attestations) == 0 {
				s.logger.WithField("slot", slot).Debug("📭 No attestations found for slot")
			} else {
				s.logger.WithFields(log.Fields{
					"slot":              slot,
					"attestation_count": len(*attestations),
					"attempt":           i + 1,
				}).Debug("✅ Successfully fetched slot attestations")
			}
			return attestations, nil
		}

		s.logger.WithError(err).WithFields(log.Fields{
			"slot":        slot,
			"attempt":     i + 1,
			"max_retries": maxRetries,
		}).Warn("⚠️ Failed to get attestations for slot, retrying...")

		if i < maxRetries-1 {
			time.Sleep(retryInterval)
		}
	}

	return nil, fmt.Errorf("failed to get attestations for slot %d after %d retries", slot, maxRetries)
}
