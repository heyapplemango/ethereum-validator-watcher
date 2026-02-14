package beaconchainclient

import (
	"context"
	"fmt"

	bc "github.com/a41-official/ethereum-watcher/beaconchainclient/v1"
	hc "github.com/a41-official/ethereum-watcher/httpclient"
	"github.com/a41-official/ethereum-watcher/internal/apijson"
	log "github.com/sirupsen/logrus"
)

type BeaconChainClient interface {
	GetSlotInfo(ctx context.Context, epoch int) (*bc.SlotData, error)
	GetSlotAttestations(ctx context.Context, slot int) (*[]bc.Attestation, error)
	SetAuthorizationToken(authToken string)
}

type BeaconChainBaseClient struct {
	client *hc.HTTPClient
	logger *log.Logger
}

func NewBeaconChainBaseClient(baseURL string, logger *log.Logger) *BeaconChainBaseClient {
	return &BeaconChainBaseClient{client: hc.NewHTTPClient(baseURL, logger), logger: logger}
}

func (c *BeaconChainBaseClient) SetAuthorizationToken(authToken string) {
	c.client.SetAuthorizationToken(authToken)
}

func (c *BeaconChainBaseClient) GetSlotInfo(ctx context.Context, epoch int) (*bc.SlotData, error) {
	endpointURL := fmt.Sprintf("/api/v1/epoch/%d/slots", epoch)
	resp, err := c.client.Get(ctx, endpointURL)
	if err != nil {
		return nil, err
	}

	return apijson.DecodeJSONBytes[bc.SlotData](resp)
}

func (c *BeaconChainBaseClient) GetSlotAttestations(ctx context.Context, slot int) (*[]bc.Attestation, error) {
	endpointURL := fmt.Sprintf("/api/v1/slot/%d/attestations", slot)

	resp, err := c.client.Get(ctx, endpointURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get attestations for slot %d: %w", slot, err)
	}

	attestations, err := apijson.DecodeJSONBytes[[]bc.Attestation](resp)
	if err != nil {
		return nil, fmt.Errorf("failed to decode attestations for slot %d: %w", slot, err)
	}

	return attestations, nil
}
