package committee

import (
	"context"
	"fmt"

	bn "github.com/a41-official/ethereum-watcher/beaconnodeclient"
	bnv1 "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
	log "github.com/sirupsen/logrus"
)

type Service struct {
	bn     bn.BeaconNodeClient
	logger *log.Logger
}

func NewCommitteeService(bn bn.BeaconNodeClient, logger *log.Logger) *Service {
	return &Service{bn: bn, logger: logger}
}

func (s *Service) GetValidatorSlotSyncCommitteeRewards(ctx context.Context, slot int, validatorIndices []string) (*bnv1.SyncCommitteeRewards, error) {
	syncCommitteeRewards, err := s.bn.GetSyncCommitteeReward(ctx, slot, validatorIndices)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync committee rewards: %w", err)
	}
	return syncCommitteeRewards, nil
}

func (s *Service) GetSyncCommitteeValidators(ctx context.Context, epoch int) ([]string, error) {
	syncCommittee, err := s.bn.GetSyncCommittee(ctx, epoch)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync committee: %w", err)
	}

	return syncCommittee.Validators, nil
}
