package teamsauthsetup

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

type keyCredential struct {
	DisplayName string    `json:"displayName"`
	Type        string    `json:"type"`
	Usage       string    `json:"usage"`
	Key         []byte    `json:"key"`
	Start       time.Time `json:"startDateTime"`
	End         time.Time `json:"endDateTime"`
}

type applicationKeys struct {
	Keys []keyCredential `json:"keyCredentials"`
}

// loadCertificate reads a registered certificate and its private key from an operator-selected file.
func loadCertificate(path string) (credentialFactory, error) {
	//nolint:gosec // The operator selects the input file with -pem.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read certificate file: %w", err)
	}
	certs, key, err := azidentity.ParseCertificates(data, nil)
	if err != nil {
		return nil, errors.New("read certificate and unencrypted private key from file")
	}
	return certificateCredential(certs, key), nil
}

// certificateCredential builds an Entra credential that signs client assertions with the private key.
func certificateCredential(certs []*x509.Certificate, key crypto.PrivateKey) credentialFactory {
	return func(tenant, clientID string) (tokenCredential, error) {
		return azidentity.NewClientCertificateCredential(tenant, clientID, certs, key, nil)
	}
}

// registerCertificate registers a one-hour public certificate on an app with an
// empty key list and returns the in-memory credential and its cleanup operation.
func registerCertificate(ctx context.Context, graph *graphClient, appID string) (credentialFactory, func(context.Context) error, error) {
	route := "applications/" + appID
	keys, err := readApplicationKeys(ctx, graph, route)
	if err != nil {
		return nil, nil, err
	}
	if len(keys.Keys) != 0 {
		return nil, nil, errors.New("application already has certificate credentials; use -pem with a registered certificate or choose a dedicated lab app")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate temporary private key: %w", err)
	}
	name := "Teams lab setup " + rand.Text()
	now := time.Now().UTC().Truncate(time.Second)
	template := &x509.Certificate{
		Subject:   pkix.Name{CommonName: name},
		NotBefore: now.Add(-5 * time.Minute),
		NotAfter:  now.Add(time.Hour),
		KeyUsage:  x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, nil, fmt.Errorf("generate temporary certificate: %w", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, fmt.Errorf("parse temporary certificate: %w", err)
	}
	remove := func(ctx context.Context) error {
		if err := removeCertificate(ctx, graph, route, name); err != nil {
			return fmt.Errorf("certificate %q (expires %s): %w", name, template.NotAfter.Format(time.RFC3339), err)
		}
		fmt.Println("Verified the temporary certificate was removed.")
		return nil
	}
	keys.Keys = []keyCredential{{
		DisplayName: name, Type: "AsymmetricX509Cert", Usage: "Verify", Key: der,
		Start: template.NotBefore, End: template.NotAfter,
	}}
	if err := graph.call(ctx, "PATCH", route, keys, nil); err != nil {
		return nil, remove, fmt.Errorf("register temporary certificate: %w", err)
	}
	return certificateCredential([]*x509.Certificate{cert}, key), remove, nil
}

// readApplicationKeys retrieves the application's certificate credential list.
func readApplicationKeys(ctx context.Context, graph *graphClient, route string) (applicationKeys, error) {
	var keys applicationKeys
	if err := graph.call(ctx, "GET", route+"?$select=keyCredentials", nil, &keys); err != nil {
		return keys, fmt.Errorf("read application certificate credentials: %w", err)
	}
	if keys.Keys == nil {
		return keys, errors.New("application certificate list missing from Graph response")
	}
	return keys, nil
}

// removeCertificate clears the temporary certificate when it is the sole key
// and confirms its absence. Graph updates keyCredentials as a whole collection.
func removeCertificate(ctx context.Context, graph *graphClient, route, name string) error {
	removed := false
	for {
		keys, err := readApplicationKeys(ctx, graph, route)
		if err != nil {
			return err
		}
		present := false
		for _, key := range keys.Keys {
			if key.DisplayName == name {
				present = true
				break
			}
		}
		if !present {
			return nil
		}
		if len(keys.Keys) != 1 {
			return errors.New("application certificate list changed during the run")
		}
		if !removed {
			if err := graph.call(ctx, "PATCH", route, applicationKeys{Keys: []keyCredential{}}, nil); err != nil {
				return err
			}
			removed = true
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(3 * time.Second):
		}
	}
}
