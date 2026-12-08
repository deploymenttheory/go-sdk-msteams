package msteams

import "github.com/deploymenttheory/go-sdk-msteams/msteams/config"

// LoadAuthConfigFromFile loads locally validated client-secret authentication
// from a JSON file. See config.LoadAuthConfigFromFile for supported keys.
func LoadAuthConfigFromFile(path string) (*AuthConfig, error) {
	return config.LoadAuthConfigFromFile(path)
}
