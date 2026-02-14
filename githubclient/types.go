package githubclient

type ValidatorConfig struct {
	Keys []struct {
		PubKey string `yaml:"pubkey"`
	} `yaml:"keys"`
}

type Config struct {
	Global struct {
		NodeReleaseName      string `yaml:"nodeReleaseName"`
		ExtraNodeReleaseName string `yaml:"extraNodeReleaseName"`
		Main                 struct {
			Project        string `yaml:"project"`
			Network        string `yaml:"network"`
			EngineEndpoint string `yaml:"engineEndpoint"`
			RPCEndpoint    string `yaml:"rpcEndpoint"`
			BeaconEndpoint string `yaml:"beaconEndpoint"`
		} `yaml:"main"`
	} `yaml:"global"`
	Clients map[string]interface{} `yaml:",inline"`
}
