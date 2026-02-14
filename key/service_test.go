package key

import (
	"context"
	"testing"

	v1 "github.com/a41-official/ethereum-watcher/beaconnodeclient/v1"
	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockBeaconNodeClient struct {
	mock.Mock
}

func (m *mockBeaconNodeClient) GetSyncCommitteeReward(ctx context.Context, slot int, validatorIndices []string) (*v1.SyncCommitteeRewards, error) {
	args := m.Called(ctx, slot, validatorIndices)
	if v := args.Get(0); v != nil {
		return v.(*v1.SyncCommitteeRewards), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockBeaconNodeClient) GetValidators(ctx context.Context, pubKeys []string) (*[]v1.Validator, error) {
	args := m.Called(ctx, pubKeys)
	if v := args.Get(0); v != nil {
		return v.(*[]v1.Validator), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockBeaconNodeClient) GetJustifiedFinalityCheckpoints(ctx context.Context) (*v1.FinalityCheckpoints, error) {
	args := m.Called(ctx)
	if v := args.Get(0); v != nil {
		return v.(*v1.FinalityCheckpoints), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockBeaconNodeClient) GetCommittees(ctx context.Context, epoch int) (*v1.Committees, error) {
	args := m.Called(ctx, epoch)
	if v := args.Get(0); v != nil {
		return v.(*v1.Committees), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockBeaconNodeClient) GetSyncCommittee(ctx context.Context, epoch int) (*v1.SyncCommittee, error) {
	args := m.Called(ctx, epoch)
	if v := args.Get(0); v != nil {
		return v.(*v1.SyncCommittee), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockBeaconNodeClient) SetAuthorizationToken(authToken string) {
	m.Called(authToken)
}

type mockGitHubClient struct {
	mock.Mock
}

func (m *mockGitHubClient) FetchValidatorKeys() (map[string][]string, error) {
	args := m.Called()
	return args.Get(0).(map[string][]string), args.Error(1)
}

func createTestValidator(index, status, pubkey string) v1.Validator {
	return v1.Validator{
		Index:  index,
		Status: status,
		Validator: struct {
			Pubkey                     string `json:"pubkey"`
			WithdrawalCredentials      string `json:"withdrawal_credentials"`
			EffectiveBalance           string `json:"effective_balance"`
			Slashed                    bool   `json:"slashed"`
			ActivationEligibilityEpoch string `json:"activation_eligibility_epoch"`
			ActivationEpoch            string `json:"activation_epoch"`
			ExitEpoch                  string `json:"exit_epoch"`
			WithdrawableEpoch          string `json:"withdrawable_epoch"`
		}{
			Pubkey:                     pubkey,
			WithdrawalCredentials:      "",
			EffectiveBalance:           "0",
			Slashed:                    false,
			ActivationEligibilityEpoch: "0",
			ActivationEpoch:            "0",
			ExitEpoch:                  "0",
			WithdrawableEpoch:          "0",
		},
	}
}

func TestInitKeys(t *testing.T) {
	mockBN := new(mockBeaconNodeClient)
	mockGH := new(mockGitHubClient)
	logger := log.New()

	service := NewValidatorKeyService(logger, mockBN, mockGH)

	t.Run("successful initialization", func(t *testing.T) {
		mockGH.On("FetchValidatorKeys").Return(map[string][]string{"node1": {"key1", "key2"}}, nil).Once()
		mockBN.On("GetValidators", mock.Anything, mock.Anything).Return(&[]v1.Validator{
			createTestValidator("1", ActiveOngoing, "key1"),
			createTestValidator("2", ActiveOngoing, "key2"),
		}, nil).Once()

		keyMap, summary, err := service.InitKeys(context.Background())

		assert.NoError(t, err)
		assert.NotNil(t, keyMap)
		assert.NotNil(t, summary)
		assert.Equal(t, 2, summary["node1"].ActiveOngoing)
	})
}
