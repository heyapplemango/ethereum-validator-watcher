package githubclient

import (
	"context"
	"fmt"

	"github.com/a41-official/ethereum-watcher/core"
	"github.com/a41-official/ethereum-watcher/httpclient"
	"github.com/google/go-github/github"
	log "github.com/sirupsen/logrus"
	"golang.org/x/oauth2"
)

const (
	validatorFilePrefix = "validator-"
	validatorFileSuffix = ".yaml"
)

type GitHubClient interface {
	FetchValidatorKeys() (map[string][]string, error)
}

type GitHubBaseClient struct {
	client           *github.Client
	githubKeyConfigs core.GitHubKeyConfigs
	httpClient       *httpclient.HTTPClient
	logger           *log.Logger
}

func NewGitHubClient(accessToken string, githubKeys core.GitHubKeyConfigs, logger *log.Logger) GitHubClient {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	tc := oauth2.NewClient(ctx, ts)

	return &GitHubBaseClient{
		client:           github.NewClient(tc),
		githubKeyConfigs: githubKeys,
		httpClient:       httpclient.NewHTTPClient("", logger),
		logger:           logger,
	}
}

func (gh *GitHubBaseClient) FetchValidatorKeys() (map[string][]string, error) {
	keystoreKeys, err := gh.fetchKeystoreKeys(&gh.githubKeyConfigs.Keystore)
	if err != nil {
		return nil, fmt.Errorf("error fetching keystore keys: %w", err)
	}

	clusterKeys, err := gh.fetchClusterKeys(&gh.githubKeyConfigs.Cluster)
	if err != nil {
		return nil, fmt.Errorf("error fetching cluster keys: %w", err)
	}

	for node, keys := range keystoreKeys {
		clusterKeys[node] = append(clusterKeys[node], keys...)
	}

	return clusterKeys, nil
}
