package core

type Config struct {
	ListenOn            string           `yaml:"listenOn"`
	BeaconChainEndpoint string           `yaml:"beaconchainEndpoint"`
	BeaconNodeEndpoint  string           `yaml:"beaconnodeEndpoint"`
	Network             string           `yaml:"network"`
	GitHubKeyConfigs    GitHubKeyConfigs `yaml:"keys"`
	BeaconChainAPIKey   string
	GitHubAccessToken   string
}

type GitHubKeyConfigs struct {
	Cluster  GitHub `yaml:"cluster"`
	Keystore GitHub `yaml:"keystore"`
}

type GitHub struct {
	Owner string   `yaml:"owner"`
	Repo  string   `yaml:"repo"`
	Path  string   `yaml:"path"`
	Paths []string `yaml:"paths"`
}

func (g GitHub) EffectivePaths() []string {
	if len(g.Paths) > 0 {
		return g.Paths
	}
	if g.Path != "" {
		return []string{g.Path}
	}
	return nil
}
