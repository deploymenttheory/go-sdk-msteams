// Command setup_access_token_auth prepares and verifies app-only Teams lab access.
package main

import "github.com/deploymenttheory/go-sdk-msteams/scripts/internal/teamsauthsetup"

// main runs the Teams lab setup command with client-secret authentication.
func main() { teamsauthsetup.Main() }
