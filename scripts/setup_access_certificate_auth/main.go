// Command setup_access_certificate_auth verifies certificate-based Teams lab access.
package main

import "github.com/deploymenttheory/go-sdk-msteams/scripts/internal/teamsauthsetup"

// main runs the Teams lab setup command with certificate authentication.
func main() { teamsauthsetup.CertificateMain() }
