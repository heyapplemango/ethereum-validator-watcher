package githubclient

import (
	"context"
	"fmt"
	"strings"

	"github.com/a41-official/ethereum-watcher/core"
	"gopkg.in/yaml.v2"
)

func extractProjectAndNetwork(path string) (string, string, error) {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid path format: %s", path)
	}
	lastPart := parts[len(parts)-1]
	idx := strings.LastIndex(lastPart, "-")
	if idx <= 0 || idx == len(lastPart)-1 {
		return "", "", fmt.Errorf("invalid project-network format: %s", lastPart)
	}
	return lastPart[:idx], lastPart[idx+1:], nil
}

func (gh *GitHubBaseClient) fetchClusterKeys(keyConfig *core.GitHub) (map[string][]string, error) {
	pubKeys := make(map[string][]string)

	for _, path := range keyConfig.EffectivePaths() {
		project, _, err := extractProjectAndNetwork(path)
		if err != nil {
			return nil, err
		}

		_, directoryContent, _, err := gh.client.Repositories.GetContents(context.Background(), keyConfig.Owner, keyConfig.Repo, path, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to get directory contents for path %s: %w", path, err)
		}

		for _, content := range directoryContent {
			if content.GetType() != "file" || !strings.HasPrefix(content.GetName(), validatorFilePrefix) || !strings.HasSuffix(content.GetName(), validatorFileSuffix) {
				continue
			}

			fileContent, _, _, err := gh.client.Repositories.GetContents(context.Background(), keyConfig.Owner, keyConfig.Repo, content.GetPath(), nil)
			if err != nil {
				return nil, fmt.Errorf("failed to get file contents: %w", err)
			}

			decodedContent, err := fileContent.GetContent()
			if err != nil {
				return nil, fmt.Errorf("failed to decode content: %w", err)
			}

			var config Config
			if err := yaml.Unmarshal([]byte(decodedContent), &config); err != nil {
				return nil, fmt.Errorf("failed to unmarshal config: %w", err)
			}

			validatorConfigs, err := unmarshalValidatorConfig(&config)
			if err != nil {
				return nil, fmt.Errorf("failed to unmarshal validator config: %w", err)
			}

			bucketName := strings.TrimPrefix(strings.TrimSuffix(content.GetName(), validatorFileSuffix), validatorFilePrefix)
			nodeName := fmt.Sprintf("%s_%s", project, bucketName)

			for _, vConfig := range validatorConfigs {
				for _, key := range vConfig.Keys {
					pubKeys[nodeName] = append(pubKeys[nodeName], "0x"+key.PubKey)
				}
			}
		}
	}

	return pubKeys, nil
}
