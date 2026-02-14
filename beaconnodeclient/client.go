package beaconnodeclient

import (
	"context"
	"fmt"

	bn "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
	hc "github.com/a41-official/ethereum-watcher/httpclient"
	"github.com/a41-official/ethereum-watcher/internal/apijson"
	log "github.com/sirupsen/logrus"
)

type BeaconNodeClient interface {
	GetSyncCommitteeReward(ctx context.Context, slot int, validatorIndices []string) (*bn.SyncCommitteeRewards, error)
	GetValidators(ctx context.Context, pubkeys []string) (*[]bn.Validator, error)
	GetJustifiedFinalityCheckpoints(ctx context.Context) (*bn.FinalityCheckpoints, error)
	GetCommittees(ctx context.Context, epoch int) (*bn.Committees, error)
	GetSyncCommittee(ctx context.Context, epoch int) (*bn.SyncCommittee, error)
	SetAuthorizationToken(authToken string)
}

type BeaconNodeBaseClient struct {
	client *hc.HTTPClient
	logger *log.Logger
}

func NewBeaconNodeBaseClient(baseURL string, logger *log.Logger) *BeaconNodeBaseClient {
	return &BeaconNodeBaseClient{
		client: hc.NewHTTPClient(baseURL, logger),
		logger: logger,
	}
}

func (c *BeaconNodeBaseClient) SetAuthorizationToken(authToken string) {
	c.client.SetAuthorizationToken(authToken)
}

func (c *BeaconNodeBaseClient) GetSyncCommitteeReward(ctx context.Context, slot int, validatorIndices []string) (*bn.SyncCommitteeRewards, error) {
	u := fmt.Sprintf("/eth/v1/beacon/rewards/sync_committee/%d", slot)

	resp, err := c.client.Post(ctx, u, validatorIndices)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync committee rewards for slot %d: %w", slot, err)
	}

	return apijson.DecodeJSONBytes[bn.SyncCommitteeRewards](resp)
}

func (c *BeaconNodeBaseClient) GetJustifiedFinalityCheckpoints(ctx context.Context) (*bn.FinalityCheckpoints, error) {
	u := "/eth/v1/beacon/states/justified/finality_checkpoints"
	resp, err := c.client.Get(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("failed to get justified finality checkpoints: %w", err)
	}

	return apijson.DecodeJSONBytes[bn.FinalityCheckpoints](resp)
}

func (c *BeaconNodeBaseClient) GetCommittees(ctx context.Context, epoch int) (*bn.Committees, error) {
	u := fmt.Sprintf("/eth/v1/beacon/states/justified/committees?epoch=%d", epoch)
	resp, err := c.client.Get(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("failed to get committees for epoch %d: %w", epoch, err)
	}

	return apijson.DecodeJSONBytes[bn.Committees](resp)
}

func (c *BeaconNodeBaseClient) GetSyncCommittee(ctx context.Context, epoch int) (*bn.SyncCommittee, error) {
	u := fmt.Sprintf("/eth/v1/beacon/states/justified/sync_committees?epoch=%d", epoch)
	resp, err := c.client.Get(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync committee for epoch %d: %w", epoch, err)
	}

	return apijson.DecodeJSONBytes[bn.SyncCommittee](resp)
}

func (c *BeaconNodeBaseClient) GetValidators(ctx context.Context, pubKeys []string) (*[]bn.Validator, error) {
	baseURL := "/eth/v1/beacon/states/justified/validators"
	data := map[string][]string{
		"ids": pubKeys,
	}

	resp, err := c.client.Post(ctx, baseURL, data)
	if err != nil {
		return nil, fmt.Errorf("failed to get validators: %w", err)
	}

	return apijson.DecodeJSONBytes[[]bn.Validator](resp)
}
