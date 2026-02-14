package githubclient

import (
	"fmt"

	"gopkg.in/yaml.v2"
)

func unmarshalValidatorConfig(config *Config) (map[string]ValidatorConfig, error) {
	validatorConfigs := make(map[string]ValidatorConfig)

	for clientName, clientConfig := range config.Clients {
		clientMap, ok := clientConfig.(map[interface{}]interface{})
		if !ok {
			continue
		}

		if validatorConfig, ok := clientMap["validatorConfig"]; ok {
			data, err := yaml.Marshal(validatorConfig)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal validatorConfig for client %s: %w", clientName, err)
			}

			var vConfig ValidatorConfig
			if err := yaml.Unmarshal(data, &vConfig); err != nil {
				return nil, fmt.Errorf("failed to unmarshal validatorConfig for client %s: %w", clientName, err)
			}
			validatorConfigs[clientName] = vConfig
		}
	}

	return validatorConfigs, nil
}
