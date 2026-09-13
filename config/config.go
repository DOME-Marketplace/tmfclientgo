package config

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type IdentityConfig struct {
	Name                  string `yaml:"name,omitempty"`
	Didkey                string `yaml:"didkey,omitempty"`
	PrivateKeyFile        string `yaml:"privateKeyFile,omitempty"`
	MachineCredentialFile string `yaml:"machineCredentialFile,omitempty"`
}

type Config struct {
	Identities []IdentityConfig `yaml:"identities,omitempty"`

	// The verifier URL.
	VerifierURL string `yaml:"verifierURL,omitempty"`

	// The issuer credential issuance URL.
	CredentialIssuancePath string `yaml:"credentialIssuancePath,omitempty"`

	// The TMForum base URL.
	TMForumBaseURL string `yaml:"tmforumBaseUrl,omitempty"`
}

func LoadConfig(path string) (*Config, error) {

	// Read config from YAML file
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Unmarshal the YAML file
	var config Config
	err = yaml.Unmarshal(b, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil

}
