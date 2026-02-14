package core

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v2"
)

const (
	envBeaconChainAPIKey = "BEACONCHAIN_API_KEY"
	envGitHubAccessToken = "GITHUB_ACCESS_TOKEN"
	envEnvPath           = "ENV_PATH"
	envConfigPath        = "CONFIG_PATH"
	defaultEnvPath       = ".env"
	defaultConfigPath    = "config.yaml"
)

func LoadConfig() (Config, error) {
	cfgPath := os.Getenv(envConfigPath)
	if cfgPath == "" {
		cfgPath = defaultConfigPath
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return Config{}, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	envPath := os.Getenv(envEnvPath)
	if envPath == "" {
		envPath = defaultEnvPath
	}

	_ = godotenv.Load(envPath)

	if v := os.Getenv(envBeaconChainAPIKey); v != "" {
		cfg.BeaconChainAPIKey = v
	}
	if v := os.Getenv(envGitHubAccessToken); v != "" {
		cfg.GitHubAccessToken = v
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	var missing []string

	if c.ListenOn == "" {
		missing = append(missing, "listenOn")
	}
	if c.Network == "" {
		missing = append(missing, "network")
	}
	if c.BeaconChainEndpoint == "" {
		missing = append(missing, "beaconchainEndpoint")
	}
	if c.BeaconNodeEndpoint == "" {
		missing = append(missing, "beaconnodeEndpoint")
	}

	if c.GitHubKeyConfigs.Cluster.Owner == "" {
		missing = append(missing, "keys.cluster.owner")
	}
	if c.GitHubKeyConfigs.Cluster.Repo == "" {
		missing = append(missing, "keys.cluster.repo")
	}
	if len(c.GitHubKeyConfigs.Cluster.EffectivePaths()) == 0 {
		missing = append(missing, "keys.cluster.path or keys.cluster.paths")
	}

	if c.GitHubKeyConfigs.Keystore.Owner == "" {
		missing = append(missing, "keys.keystore.owner")
	}
	if c.GitHubKeyConfigs.Keystore.Repo == "" {
		missing = append(missing, "keys.keystore.repo")
	}
	if len(c.GitHubKeyConfigs.Keystore.EffectivePaths()) == 0 {
		missing = append(missing, "keys.keystore.path or keys.keystore.paths")
	}

	if len(missing) > 0 {
		return fmt.Errorf("invalid config: missing required fields: %s", strings.Join(missing, ", "))
	}
	return nil
}
