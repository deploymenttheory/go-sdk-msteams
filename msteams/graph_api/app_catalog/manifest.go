package appcatalog

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/client"
	"github.com/deploymenttheory/go-sdk-msteams/msteams/internal/identifier"
)

type packageManifest struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

// readPackageManifest reads only the manifest and only when an empty receipt
// leaves the SDK to identify the uploaded package.
func readPackageManifest(pkg []byte) (packageManifest, error) {
	var manifest packageManifest
	archive, err := zip.NewReader(bytes.NewReader(pkg), int64(len(pkg)))
	if err != nil {
		return manifest, client.ErrDecode
	}
	file, err := archive.Open("manifest.json")
	if err != nil {
		return manifest, client.ErrDecode
	}
	defer func() { _ = file.Close() }()
	const maxManifestSize = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, maxManifestSize+1))
	if err != nil || len(data) > maxManifestSize || json.Unmarshal(data, &manifest) != nil || !identifier.UUID(manifest.ID) {
		return manifest, client.ErrDecode
	}
	return manifest, nil
}
