package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/auth"
)

// LoadAuthConfigFromFile reads client-secret authentication from a JSON file.
// Keys are auth_method (client-secret), tenant_id, client_id, client_secret and
// optional cloud. It performs local validation only; it never acquires a token.
func LoadAuthConfigFromFile(path string) (*auth.Config, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- The caller explicitly selects the local credential configuration file.
	if err != nil {
		return nil, fmt.Errorf("read auth config file: %w", err)
	}
	var file struct {
		Method       auth.Method `json:"auth_method"`
		TenantID     string      `json:"tenant_id"`
		ClientID     string      `json:"client_id"`
		ClientSecret string      `json:"client_secret"`
		Cloud        string      `json:"cloud"`
	}
	if json.Unmarshal(data, &file) != nil {
		return nil, errors.New("invalid auth config JSON (contents omitted)")
	}
	if file.Method != auth.ClientSecret {
		return nil, &auth.ConfigError{Field: "auth_method", Reason: "file loading supports client-secret authentication"}
	}
	cfg := &auth.Config{Method: file.Method, TenantID: file.TenantID,
		ClientID: file.ClientID, ClientSecret: file.ClientSecret, Cloud: file.Cloud}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
