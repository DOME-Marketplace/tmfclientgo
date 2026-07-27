package tmfclient

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {

	// The DID key of the issuer.
	MyDidkey string `yaml:"mydidkey,omitempty"`

	// The path to the private key file corresponding to the didKey, which must be placed in a secure place.
	PrivateKeyFile string `yaml:"privateKeyFile,omitempty"`

	// The path to the machine credential file, which must be placed in a secure place.
	MachineCredentialFile string `yaml:"machineCredentialFile,omitempty"`

	// The verifier URL.
	VerifierServer string `yaml:"verifierServer,omitempty"`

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
