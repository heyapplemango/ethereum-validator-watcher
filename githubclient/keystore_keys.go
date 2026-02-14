package githubclient

import (
	"context"
	"fmt"
	"strings"

	"github.com/a41-official/ethereum-watcher/core"
	"gopkg.in/yaml.v2"
)

func (gh *GitHubBaseClient) fetchKeystoreKeys(keyConfig *core.GitHub) (map[string][]string, error) {
	pubKeys := make(map[string][]string)

	for _, path := range keyConfig.EffectivePaths() {
		_, directoryContent, _, err := gh.client.Repositories.GetContents(context.Background(), keyConfig.Owner, keyConfig.Repo, path, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get directory contents for path %s: %w", path, err)
		}

		for _, content := range directoryContent {
			if content.GetType() != "file" || !strings.HasSuffix(content.GetName(), validatorFileSuffix) {
				continue
			}

			resp, err := gh.httpClient.Get(context.Background(), content.GetDownloadURL())
			if err != nil {
				return nil, fmt.Errorf("failed to download file: %w", err)
			}

			var config map[string][]string
			if err := yaml.Unmarshal(resp, &config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
			}

			for node, keys := range config {
				pubKeys[node] = append(pubKeys[node], keys...)
			}
		}
	}

	return pubKeys, nil
}
